package provider

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
)

func TestAccResourceAiInvestigationRule(t *testing.T) {
	name := acctest.RandomWithPrefix("tf-test-ai-investigation-rule")
	nameUpdated := acctest.RandomWithPrefix("tf-test-ai-investigation-rule-updated")

	resource.ParallelTest(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
		},
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccResourceAiInvestigationRule(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("rootly_ai_investigation_rule.test", "id"),
					resource.TestCheckResourceAttr("rootly_ai_investigation_rule.test", "name", name),
					resource.TestCheckResourceAttr("rootly_ai_investigation_rule.test", "status", "manual"),
					resource.TestCheckResourceAttr("rootly_ai_investigation_rule.test", "cooldown_seconds", "600"),
					resource.TestCheckResourceAttr("rootly_ai_investigation_rule.test", "conditions.#", "2"),
				),
			},
			{
				Config: testAccResourceAiInvestigationRuleUpdate(nameUpdated),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("rootly_ai_investigation_rule.test", "name", nameUpdated),
					resource.TestCheckResourceAttr("rootly_ai_investigation_rule.test", "status", "paused"),
					resource.TestCheckResourceAttr("rootly_ai_investigation_rule.test", "cooldown_seconds", "0"),
					resource.TestCheckResourceAttr("rootly_ai_investigation_rule.test", "instruction", ""),
					resource.TestCheckResourceAttr("rootly_ai_investigation_rule.test", "conditions.#", "1"),
				),
			},
			{
				ResourceName:      "rootly_ai_investigation_rule.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func testAccResourceAiInvestigationRule(name string) string {
	return fmt.Sprintf(`
resource "rootly_ai_investigation_rule" "test" {
	name             = "%s"
	resource_type    = "alert"
	cooldown_seconds = 600
	instruction      = "Check recent deploys first."

	conditions {
		field    = "summary"
		operator = "contains_one_of"
		values   = ["checkout", "payment"]
	}

	conditions {
		field    = "payload"
		key      = "service"
		operator = "is_one_of"
		values   = ["checkout"]
	}
}
`, name)
}

func testAccResourceAiInvestigationRuleUpdate(name string) string {
	return fmt.Sprintf(`
resource "rootly_ai_investigation_rule" "test" {
	name             = "%s"
	resource_type    = "alert"
	status           = "paused"
	cooldown_seconds = 0

	conditions {
		field    = "summary"
		operator = "contains_one_of"
		values   = ["checkout"]
	}
}
`, name)
}
