package provider

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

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

// applyReverse runs Create ("create") or Update ("update") of
// threexui_xray_reverse against a fake panel whose server status reports
// xrayVersion, returning the diagnostics and the number of xray template
// update POSTs the panel received.
func applyReverse(t *testing.T, op, xrayVersion string) (diag.Diagnostics, int32) {
	t.Helper()

	var updates atomic.Int32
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
			w.Write(okResponse(map[string]any{
				"xray": map[string]any{"version": xrayVersion},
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
		return resp.Diagnostics, updates.Load()
	}
	resp := &resource.UpdateResponse{State: nullState}
	r.Update(ctx, resource.UpdateRequest{Plan: plan}, resp)
	return resp.Diagnostics, updates.Load()
}

func TestXrayReverse_RefusedOnCoreV26_11_9(t *testing.T) {
	for _, op := range []string{"create", "update"} {
		t.Run(op, func(t *testing.T) {
			diags, updates := applyReverse(t, op, "26.11.9")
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
			diags, updates := applyReverse(t, op, "26.10.21")
			if diags.HasError() {
				t.Fatalf("unexpected error: %v", diags)
			}
			if updates != 1 {
				t.Fatalf("expected exactly one xray template update POST, got %d", updates)
			}
		})
	}
}

func TestXrayReverse_RefusedWhenCoreVersionUnknown(t *testing.T) {
	for _, op := range []string{"create", "update"} {
		t.Run(op, func(t *testing.T) {
			diags, updates := applyReverse(t, op, "Unknown")
			if updates != 0 {
				t.Fatalf("%s must not write the xray template, got %d update POST(s)", op, updates)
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
