package provider

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
)

func TestAccResourceEscalationLevel(t *testing.T) {
	epName := acctest.RandomWithPrefix("tf-ep")
	teamName := acctest.RandomWithPrefix("tf-team")

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccResourceEscalationLevelConfig(epName, teamName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("rootly_escalation_level.test", "position", "1"),
					resource.TestCheckResourceAttr("rootly_escalation_level.test", "delay", "0"),
					resource.TestCheckResourceAttr("rootly_escalation_level.test", "notification_target_params.#", "1"),
				),
			},
		},
	})
}

// Guards both halves of the delay contract end to end:
//
//   - step 2 changes only notification_target_params. delay is not in the diff, so the update
//     payload must omit it and the server must keep 15. Before Delay became a nullable *int
//     the zero value was serialized here and reset delay to 0.
//   - step 3 changes delay to 0 explicitly. That must actually be applied, not swallowed by
//     omitempty (TER-182, #351).
func TestAccResourceEscalationLevelDelayPartialUpdate(t *testing.T) {
	epName := acctest.RandomWithPrefix("tf-ep")
	teamName := acctest.RandomWithPrefix("tf-team")
	team2Name := acctest.RandomWithPrefix("tf-team")

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccResourceEscalationLevelDelayConfig(epName, teamName, team2Name, 15, false),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("rootly_escalation_level.test", "delay", "15"),
					resource.TestCheckResourceAttr("rootly_escalation_level.test", "notification_target_params.#", "1"),
				),
			},
			{
				Config: testAccResourceEscalationLevelDelayConfig(epName, teamName, team2Name, 15, true),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("rootly_escalation_level.test", "delay", "15"),
					resource.TestCheckResourceAttr("rootly_escalation_level.test", "notification_target_params.#", "2"),
				),
			},
			{
				Config: testAccResourceEscalationLevelDelayConfig(epName, teamName, team2Name, 0, true),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("rootly_escalation_level.test", "delay", "0"),
				),
			},
		},
	})
}

func testAccResourceEscalationLevelDelayConfig(epName, teamName, team2Name string, delay int, secondTarget bool) string {
	extraTarget := ""
	if secondTarget {
		extraTarget = `
	notification_target_params {
		id   = rootly_team.test2.id
		type = "team"
	}
`
	}

	return fmt.Sprintf(`
resource "rootly_team" "test" {
	name = "%s"
}

resource "rootly_team" "test2" {
	name = "%s"
}

resource "rootly_escalation_policy" "test" {
	name = "%s"
}

resource "rootly_escalation_level" "test" {
	escalation_policy_id = rootly_escalation_policy.test.id
	position             = 1
	delay                = %d

	notification_target_params {
		id   = rootly_team.test.id
		type = "team"
	}
%s
}
`, teamName, team2Name, epName, delay, extraTarget)
}

func testAccResourceEscalationLevelConfig(epName, teamName string) string {
	return fmt.Sprintf(`
resource "rootly_team" "test" {
	name = "%s"
}

resource "rootly_escalation_policy" "test" {
	name = "%s"
}

resource "rootly_escalation_level" "test" {
	escalation_policy_id = rootly_escalation_policy.test.id
	position             = 1
	delay                = 0

	notification_target_params {
		id   = rootly_team.test.id
		type = "team"
	}
}
`, teamName, epName)
}

func TestAccResourceEscalationLevelCycleRoundRobin(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-el")

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccResourceEscalationLevelCycleConfig(rName, "users", 3, "active_rotation"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("rootly_escalation_level.cycle",
						"paging_strategy_configuration_strategy", "cycle"),
					resource.TestCheckResourceAttr("rootly_escalation_level.cycle",
						"paging_strategy_configuration_schedule_strategy", "everyone"),
					resource.TestCheckResourceAttr("rootly_escalation_level.cycle",
						"paging_strategy_configuration_repeats_mode", "users"),
					resource.TestCheckResourceAttr("rootly_escalation_level.cycle",
						"paging_strategy_configuration_repeats", "3"),
					resource.TestCheckResourceAttr("rootly_escalation_level.cycle",
						"paging_strategy_configuration_rotation_scope", "active_rotation"),
				),
			},
			{
				Config: testAccResourceEscalationLevelCycleConfig(rName, "all", 1, "entire_schedule"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("rootly_escalation_level.cycle",
						"paging_strategy_configuration_repeats_mode", "all"),
					resource.TestCheckResourceAttr("rootly_escalation_level.cycle",
						"paging_strategy_configuration_repeats", "1"),
					resource.TestCheckResourceAttr("rootly_escalation_level.cycle",
						"paging_strategy_configuration_rotation_scope", "entire_schedule"),
				),
			},
		},
	})
}

func testAccResourceEscalationLevelCycleConfig(rName string, repeatsMode string, repeats int, rotationScope string) string {
	return fmt.Sprintf(`
resource "rootly_team" "cycle_test" {
	name = "%s-team"
}

resource "rootly_escalation_policy" "cycle_test" {
	name = "%s-ep"
}

resource "rootly_escalation_level" "cycle" {
	escalation_policy_id                            = rootly_escalation_policy.cycle_test.id
	position                                        = 1
	delay                                           = 0
	paging_strategy_configuration_strategy          = "cycle"
	paging_strategy_configuration_schedule_strategy = "everyone"
	paging_strategy_configuration_repeats_mode      = "%s"
	paging_strategy_configuration_repeats           = %d
	paging_strategy_configuration_rotation_scope    = "%s"

	notification_target_params {
		id   = rootly_team.cycle_test.id
		type = "team"
	}
}
`, rName, rName, repeatsMode, repeats, rotationScope)
}

func TestAccResourceEscalationLevelAiSreTarget(t *testing.T) {
	epName := acctest.RandomWithPrefix("tf-ep")
	teamName := acctest.RandomWithPrefix("tf-team")

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccResourceEscalationLevelAiSreConfig(epName, teamName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("rootly_escalation_level.test", "notification_target_params.#", "2"),
					resource.TestCheckResourceAttr("rootly_escalation_level.test", "notification_target_params.0.type", "ai_sre"),
					resource.TestCheckResourceAttr("rootly_escalation_level.test", "notification_target_params.0.id", "rootly"),
					resource.TestCheckResourceAttr("rootly_escalation_level.test", "notification_target_params.1.type", "team"),
				),
			},
		},
	})
}

func testAccResourceEscalationLevelAiSreConfig(epName, teamName string) string {
	return fmt.Sprintf(`
resource "rootly_team" "test" {
	name = "%s"
}

resource "rootly_escalation_policy" "test" {
	name = "%s"
}

resource "rootly_escalation_level" "test" {
	escalation_policy_id = rootly_escalation_policy.test.id
	position             = 1
	delay                = 0

	notification_target_params {
		id   = "rootly"
		type = "ai_sre"
	}

	notification_target_params {
		id   = rootly_team.test.id
		type = "team"
	}
}
`, teamName, epName)
}
