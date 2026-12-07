package provider

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// reversePlanRaw builds the threexui_xray_reverse plan object with one
// `bridge` block and no `portal` blocks.
func reversePlanRaw(t *testing.T, schemaResp resource.SchemaResponse) tftypes.Value {
	t.Helper()
	ctx := context.Background()
	objType := schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)
	entryListType := objType.AttributeTypes["bridge"].(tftypes.List)
	entryType := entryListType.ElementType.(tftypes.Object)

	vals := make(map[string]tftypes.Value, len(objType.AttributeTypes))
	for name, attrType := range objType.AttributeTypes {
		vals[name] = tftypes.NewValue(attrType, nil)
	}
	vals["portal"] = tftypes.NewValue(entryListType, []tftypes.Value{})
	vals["bridge"] = tftypes.NewValue(entryListType, []tftypes.Value{
		tftypes.NewValue(entryType, map[string]tftypes.Value{
			"tag":    tftypes.NewValue(tftypes.String, "bridge"),
			"domain": tftypes.NewValue(tftypes.String, "test.example.com"),
		}),
	})
	return tftypes.NewValue(objType, vals)
}

// setReverseVersionWait overrides the reverse guard's version-polling budget
// for the test and restores it on cleanup.
func setReverseVersionWait(t *testing.T, attempts int, delay time.Duration) {
	t.Helper()
	prevAttempts, prevDelay := xrayReverseVersionAttempts, xrayReverseVersionDelay
	xrayReverseVersionAttempts, xrayReverseVersionDelay = attempts, delay
	t.Cleanup(func() {
		xrayReverseVersionAttempts, xrayReverseVersionDelay = prevAttempts, prevDelay
	})
}

// applyReverse runs Create ("create") or Update ("update") of
// threexui_xray_reverse against a fake panel whose server status answers the
// i-th call with xrayVersions[i], repeating the last entry forever. It returns
// the diagnostics, the number of xray template update POSTs and the number of
// server status calls the panel received.
func applyReverse(t *testing.T, op string, xrayVersions ...string) (diag.Diagnostics, int32, int32) {
	t.Helper()

	var updates, statusCalls atomic.Int32
	var template atomic.Value
	template.Store(map[string]any{"log": map[string]any{"loglevel": "warning"}})

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/csrf-token":
			// Optional fetch during login: 404 → no CSRF token.
			w.WriteHeader(http.StatusNotFound)
		case "/login":
			http.SetCookie(w, &http.Cookie{Name: "3x-ui", Value: "sess"})
			w.Write(okResponse(nil))
		case "/panel/api/server/status":
			i := min(int(statusCalls.Add(1))-1, len(xrayVersions)-1)
			w.Write(okResponse(map[string]any{
				"xray": map[string]any{"version": xrayVersions[i]},
			}))
		case "/panel/api/setting/all":
			// Probe from useSettingsAPI: return 404 → legacy /panel/xray/* paths.
			w.WriteHeader(http.StatusNotFound)
		case "/panel/xray":
			raw, _ := json.Marshal(map[string]any{
				"xraySetting":     template.Load(),
				"outboundTestUrl": "",
			})
			w.Write(okResponse(string(raw)))
		case "/panel/xray/update":
			updates.Add(1)
			r.ParseForm()
			var parsed map[string]any
			json.Unmarshal([]byte(r.FormValue("xraySetting")), &parsed)
			template.Store(parsed)
			w.Write(okResponse(nil))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	r := &XrayReverseResource{client: newTestClient(t, srv.URL)}
	ctx := context.Background()
	var schemaResp resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &schemaResp)
	plan := tfsdk.Plan{Schema: schemaResp.Schema, Raw: reversePlanRaw(t, schemaResp)}
	nullState := tfsdk.State{
		Schema: schemaResp.Schema,
		Raw:    tftypes.NewValue(schemaResp.Schema.Type().TerraformType(ctx), nil),
	}

	if op == "create" {
		resp := &resource.CreateResponse{State: nullState}
		r.Create(ctx, resource.CreateRequest{Plan: plan}, resp)
		return resp.Diagnostics, updates.Load(), statusCalls.Load()
	}
	resp := &resource.UpdateResponse{State: nullState}
	r.Update(ctx, resource.UpdateRequest{Plan: plan}, resp)
	return resp.Diagnostics, updates.Load(), statusCalls.Load()
}

func TestXrayReverse_RefusedOnCoreV26_11_9(t *testing.T) {
	for _, op := range []string{"create", "update"} {
		t.Run(op, func(t *testing.T) {
			diags, updates, _ := applyReverse(t, op, "26.11.9")
			if updates != 0 {
				t.Fatalf("%s must not write the xray template, got %d update POST(s)", op, updates)
			}
			if len(diags.Errors()) != 1 {
				t.Fatalf("expected exactly one error diagnostic, got %v", diags)
			}
			diagnostic := diags.Errors()[0]
			if got := diagnostic.Summary(); got != "Legacy reverse is removed in Xray-core v26.11.9" {
				t.Fatalf("unexpected summary: %q", got)
			}
			for _, want := range []string{
				"v26.11.9", "reverse_tag",
				"threexui_inbound_client", "threexui_xray_outbounds.vless_settings",
				"nothing was written",
			} {
				if !strings.Contains(diagnostic.Detail(), want) {
					t.Fatalf("detail must mention %q, got %q", want, diagnostic.Detail())
				}
			}
		})
	}
}

func TestXrayReverse_AllowedOnCoreV26_10_21(t *testing.T) {
	for _, op := range []string{"create", "update"} {
		t.Run(op, func(t *testing.T) {
			diags, updates, _ := applyReverse(t, op, "26.10.21")
			if diags.HasError() {
				t.Fatalf("unexpected error: %v", diags)
			}
			if updates != 1 {
				t.Fatalf("expected exactly one xray template update POST, got %d", updates)
			}
		})
	}
}

// TestXrayReverse_RefusedOnSuffixedCoreVersion: a pre-release or custom build
// of a release that removed legacy reverse must not slip past the guard as a
// semver pre-release that sorts below the plain release.
func TestXrayReverse_RefusedOnSuffixedCoreVersion(t *testing.T) {
	for _, version := range []string{"26.11.9-rc1", "26.11.9-custom", "26.12.0-rc1"} {
		t.Run(version, func(t *testing.T) {
			diags, updates, _ := applyReverse(t, "create", version)
			if updates != 0 {
				t.Fatalf("must not write the xray template, got %d update POST(s)", updates)
			}
			if len(diags.Errors()) != 1 {
				t.Fatalf("expected exactly one error diagnostic, got %v", diags)
			}
			if got := diags.Errors()[0].Summary(); got != "Legacy reverse is removed in Xray-core v26.11.9" {
				t.Fatalf("unexpected summary: %q", got)
			}
		})
	}
}

// TestXrayReverse_RefusedOnUnparseableCoreVersion: a version the guard cannot
// compare fails closed, without polling (the version is known, just unknown to us).
func TestXrayReverse_RefusedOnUnparseableCoreVersion(t *testing.T) {
	for _, op := range []string{"create", "update"} {
		t.Run(op, func(t *testing.T) {
			setReverseVersionWait(t, 3, time.Millisecond)
			diags, updates, statusCalls := applyReverse(t, op, "26.11.9.1")
			if updates != 0 {
				t.Fatalf("%s must not write the xray template, got %d update POST(s)", op, updates)
			}
			if statusCalls != 1 {
				t.Fatalf("expected no polling on a known version, got %d status calls", statusCalls)
			}
			if len(diags.Errors()) != 1 {
				t.Fatalf("expected exactly one error diagnostic, got %v", diags)
			}
			diagnostic := diags.Errors()[0]
			if got := diagnostic.Summary(); got != "Cannot determine the Xray-core version" {
				t.Fatalf("unexpected summary: %q", got)
			}
			for _, want := range []string{"26.11.9.1", "nothing was written"} {
				if !strings.Contains(diagnostic.Detail(), want) {
					t.Fatalf("detail must mention %q, got %q", want, diagnostic.Detail())
				}
			}
		})
	}
}

// TestXrayReverse_WaitsOutRestartingCore covers the panel answering "Unknown"
// while the core restarts, e.g. after another threexui_xray_* resource in the
// same apply rewrote the template. The guard must poll instead of failing
// closed, and stop at the first known version.
func TestXrayReverse_WaitsOutRestartingCore(t *testing.T) {
	for _, op := range []string{"create", "update"} {
		t.Run(op, func(t *testing.T) {
			// Default attempts, short delay: the shipped budget must cover the stall.
			setReverseVersionWait(t, xrayReverseVersionAttempts, time.Millisecond)
			diags, updates, statusCalls := applyReverse(t, op, "Unknown", "Unknown", "26.10.21")
			if diags.HasError() {
				t.Fatalf("unexpected error: %v", diags)
			}
			if updates != 1 {
				t.Fatalf("expected exactly one xray template update POST, got %d", updates)
			}
			if statusCalls != 3 {
				t.Fatalf("expected polling to stop at the first known version (3 status calls), got %d", statusCalls)
			}
		})
	}
}

// TestXrayReverse_RefusedWhenCoreVersionUnknown: "Unknown" past the polling
// budget is still a fail-closed refusal, and nothing is written.
func TestXrayReverse_RefusedWhenCoreVersionUnknown(t *testing.T) {
	for _, op := range []string{"create", "update"} {
		t.Run(op, func(t *testing.T) {
			setReverseVersionWait(t, 3, time.Millisecond)
			diags, updates, statusCalls := applyReverse(t, op, "Unknown")
			if updates != 0 {
				t.Fatalf("%s must not write the xray template, got %d update POST(s)", op, updates)
			}
			if statusCalls != 3 {
				t.Fatalf("expected the budget of 3 status calls to be exhausted, got %d", statusCalls)
			}
			if len(diags.Errors()) != 1 {
				t.Fatalf("expected exactly one error diagnostic, got %v", diags)
			}
			diagnostic := diags.Errors()[0]
			if got := diagnostic.Summary(); got != "Cannot determine the Xray-core version" {
				t.Fatalf("unexpected summary: %q", got)
			}
			if !strings.Contains(diagnostic.Detail(), "nothing was written") {
				t.Fatalf("detail must state that nothing was written, got %q", diagnostic.Detail())
			}
		})
	}
}

// TestXrayReverse_RefusedWhenCancelledWhileWaitingForCoreVersion: cancelling
// the context ends the wait early; the guard still fails closed.
func TestXrayReverse_RefusedWhenCancelledWhileWaitingForCoreVersion(t *testing.T) {
	var statusCalls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/panel/api/server/status" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		statusCalls.Add(1)
		w.Write(okResponse(map[string]any{
			"xray": map[string]any{"version": "Unknown"},
		}))
	}))
	defer srv.Close()

	// Only cancellation can end the wait within the lifetime of the test.
	setReverseVersionWait(t, 3, time.Hour)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	timer := time.AfterFunc(50*time.Millisecond, cancel)
	defer timer.Stop()

	var diags diag.Diagnostics
	r := &XrayReverseResource{client: newTestClient(t, srv.URL)}
	if !r.reverseWriteRefused(ctx, &diags) {
		t.Fatal("a cancelled wait must fail closed")
	}
	if statusCalls.Load() != 1 {
		t.Fatalf("expected no polling after cancellation, got %d status calls", statusCalls.Load())
	}
	if len(diags.Errors()) != 1 {
		t.Fatalf("expected exactly one error diagnostic, got %v", diags)
	}
	diagnostic := diags.Errors()[0]
	if got := diagnostic.Summary(); got != "Cannot determine the Xray-core version" {
		t.Fatalf("unexpected summary: %q", got)
	}
	if !strings.Contains(diagnostic.Detail(), "context canceled") {
		t.Fatalf("detail must carry the cancellation cause, got %q", diagnostic.Detail())
	}
}

// TestXrayReverse_RefusedWhenStatusUnavailable: an error other than "Unknown"
// from the status call fails closed at once instead of polling.
func TestXrayReverse_RefusedWhenStatusUnavailable(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/panel/api/server/status" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	setReverseVersionWait(t, 3, time.Hour) // polling would hang the test
	var diags diag.Diagnostics
	r := &XrayReverseResource{client: newTestClient(t, srv.URL)}
	if !r.reverseWriteRefused(context.Background(), &diags) {
		t.Fatal("a failed status call must fail closed")
	}
	if len(diags.Errors()) != 1 {
		t.Fatalf("expected exactly one error diagnostic, got %v", diags)
	}
	if got := diags.Errors()[0].Summary(); got != "Cannot determine the Xray-core version" {
		t.Fatalf("unexpected summary: %q", got)
	}
}
