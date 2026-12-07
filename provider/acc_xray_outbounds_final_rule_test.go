package provider

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// TestAccXrayOutboundsFreedomFinalRuleRenamedDelay: 3x-ui v3.12.0 rewrites
// freedom finalRules from blockDelay to delay for xray-core 26.11.9. The
// provider must read the migrated spelling without planning a change.
func TestAccXrayOutboundsFreedomFinalRuleRenamedDelay(t *testing.T) {
	requireMinVersion(t, "v3.12.0")

	const name = "threexui_xray_outbounds.final_rule"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccProviderConfig() + testAccXrayOutboundsFinalRuleConfig(),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(name, "outbound.0.freedom_settings.0.final_rule.#", "1"),
					resource.TestCheckResourceAttr(name, "outbound.0.freedom_settings.0.final_rule.0.block_delay", "2"),
				),
			},
			{
				PreConfig: func() { testAccRenameStoredFinalRuleDelay(t) },
				Config:    testAccProviderConfig() + testAccXrayOutboundsFinalRuleConfig(),
				PlanOnly:  true, ExpectNonEmptyPlan: false,
			},
		},
	})
}

func testAccXrayOutboundsFinalRuleConfig() string {
	return `
resource "threexui_xray_outbounds" "final_rule" {
  outbound {
    tag      = "direct"
    protocol = "freedom"

    freedom_settings {
      final_rule {
        action      = "block"
        ip          = ["10.0.0.0/8"]
        block_delay = "2"
      }
    }
  }

  outbound {
    tag      = "blocked"
    protocol = "blackhole"

    blackhole_settings {
      response_type = "none"
    }
  }
}
`
}

// testAccRenameStoredFinalRuleDelay rewrites the stored freedom final rules
// the way the panel's FreedomFinalRuleDelayFix seeder does at first start.
func testAccRenameStoredFinalRuleDelay(t *testing.T) {
	t.Helper()

	ctx := context.Background()
	client, err := testAccClientFromEnv()
	if err != nil {
		t.Fatalf("client init: %s", err)
	}
	template, err := client.GetXrayTemplate(ctx)
	if err != nil {
		t.Fatalf("read Xray template: %s", err)
	}

	renamed := 0
	outbounds, _ := template["outbounds"].([]any)
	for _, item := range outbounds {
		outbound, _ := item.(map[string]any)
		if outbound["protocol"] != "freedom" {
			continue
		}
		settings, _ := outbound["settings"].(map[string]any)
		rules, _ := settings["finalRules"].([]any)
		for _, entry := range rules {
			rule, _ := entry.(map[string]any)
			delay, ok := rule["blockDelay"]
			if !ok {
				continue
			}
			delete(rule, "blockDelay")
			rule["delay"] = delay
			renamed++
		}
	}
	if renamed == 0 {
		t.Fatal("no stored freedom final rule with blockDelay found")
	}

	if err := client.UpdateXrayTemplate(ctx, template); err != nil {
		t.Fatalf("update Xray template: %s", err)
	}
}
