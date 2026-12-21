package provider

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func TestAccResourceWorkflowTaskPageRootlyOnCallResponders(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-wf-task")
	var taskID, otherTeamID, otherTeamName string

	resource.ParallelTest(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
		},
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccResourceWorkflowTaskPageRootlyOnCallRespondersConfig(rName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair("rootly_workflow_task_page_rootly_on_call_responders.foo", "task_params.0.group_target.id", "rootly_team.a", "id"),
					func(s *terraform.State) error {
						taskID = s.RootModule().Resources["rootly_workflow_task_page_rootly_on_call_responders.foo"].Primary.ID
						otherTeam := s.RootModule().Resources["rootly_team.b"].Primary
						otherTeamID, otherTeamName = otherTeam.ID, otherTeam.Attributes["name"]
						return nil
					},
				),
			},
			{
				// Page a different team outside Terraform, as the UI would.
				PreConfig: func() {
					c := testAccLegacyClient
					task, err := c.GetWorkflowTask(taskID)
					if err != nil {
						t.Fatal(err)
					}
					task.TaskParams["group_target"] = map[string]interface{}{"id": otherTeamID, "name": otherTeamName}
					if _, err := c.UpdateWorkflowTask(taskID, task); err != nil {
						t.Fatal(err)
					}
				},
				Config:             testAccResourceWorkflowTaskPageRootlyOnCallRespondersConfig(rName),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
		},
	})
}

func testAccResourceWorkflowTaskPageRootlyOnCallRespondersConfig(name string) string {
	return fmt.Sprintf(`
resource "rootly_team" "a" {
	name = "%[1]s-a"
}

resource "rootly_team" "b" {
	name = "%[1]s-b"
}

resource "rootly_alert_urgency" "foo" {
	name        = "%[1]s"
	description = "tf"
}

resource "rootly_workflow_incident" "foo" {
	name = "%[1]s"
	trigger_params {
		triggers = ["incident_created"]
	}
}

resource "rootly_workflow_task_page_rootly_on_call_responders" "foo" {
	workflow_id = rootly_workflow_incident.foo.id
	task_params {
		alert_urgency_id = rootly_alert_urgency.foo.id
		summary          = "test"
		group_target = {
			id   = rootly_team.a.id
			name = rootly_team.a.name
		}
	}
}
`, name)
}
