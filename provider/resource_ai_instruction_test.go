package provider

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
)

func TestEqualIgnoringSurroundingWhitespace(t *testing.T) {
	cases := []struct {
		oldValue, newValue string
		want               bool
	}{
		{"Check deploys first.", "Check deploys first.\n", true},
		{"Check deploys first.", "  Check deploys first.  \n\n", true},
		{"Check deploys first.", "Check deploys last.", false},
		{"line one\nline two", "line one\n\nline two", false},
	}
	for _, tc := range cases {
		if got := equalIgnoringSurroundingWhitespace("body", tc.oldValue, tc.newValue, nil); got != tc.want {
			t.Errorf("equalIgnoringSurroundingWhitespace(%q, %q) = %v, want %v", tc.oldValue, tc.newValue, got, tc.want)
		}
	}
}

func TestAccResourceAiInstruction(t *testing.T) {
	body := acctest.RandomWithPrefix("tf-test-ai-instruction")
	bodyUpdated := acctest.RandomWithPrefix("tf-test-ai-instruction-updated")

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
		},
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccResourceAiInstruction(body),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("rootly_ai_instruction.test", "id", "global"),
					resource.TestCheckResourceAttr("rootly_ai_instruction.test", "body", body),
					resource.TestCheckResourceAttr("rootly_ai_instruction.test", "source", "custom"),
				),
			},
			{
				Config: testAccResourceAiInstruction(bodyUpdated),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("rootly_ai_instruction.test", "body", bodyUpdated),
				),
			},
			{
				ResourceName:      "rootly_ai_instruction.test",
				ImportState:       true,
				ImportStateId:     "global",
				ImportStateVerify: true,
			},
		},
	})
}

func testAccResourceAiInstruction(body string) string {
	return fmt.Sprintf(`
resource "rootly_ai_instruction" "test" {
	surface = "global"
	body    = <<-EOT
	%s
	EOT
}
`, body)
}
