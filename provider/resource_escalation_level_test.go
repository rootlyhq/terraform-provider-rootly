package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/rootlyhq/terraform-provider-rootly/v5/client"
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

// Position is a nullable *int so an explicit 0 reaches the wire while an untouched or unset
// position is omitted. A plain int with omitempty dropped 0, producing an empty update body
// that the API rejects with a 400.
func TestEscalationLevelPositionOnWire(t *testing.T) {
	var got map[string]interface{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/vnd.api+json")
		if r.Method != http.MethodGet {
			var body struct {
				Data struct {
					Attributes map[string]interface{} `json:"attributes"`
				} `json:"data"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Errorf("decoding %s request body: %v", r.Method, err)
				w.WriteHeader(400)
				return
			}
			got = body.Data.Attributes
		}
		json.NewEncoder(w).Encode(map[string]interface{}{
			"data": map[string]interface{}{
				"id": "1", "type": "escalation_levels", "attributes": map[string]interface{}{},
			},
		})
	}))
	t.Cleanup(server.Close)
	api, err := client.NewClient(server.URL, "test-token", "escalation-level-test")
	if err != nil {
		t.Fatal(err)
	}
	s := resourceEscalationLevel()
	ctx := context.Background()

	update := func(t *testing.T, diff map[string]*terraform.ResourceAttrDiff) {
		t.Helper()
		got = nil
		state := &terraform.InstanceState{ID: "1", Attributes: map[string]string{"id": "1", "position": "1", "notification_target_params.#": "0"}}
		data, err := schema.InternalMap(s.Schema).Data(state, &terraform.InstanceDiff{Attributes: diff})
		if err != nil {
			t.Fatal(err)
		}
		if diags := resourceEscalationLevelUpdate(ctx, data, api); diags.HasError() {
			t.Fatal(diags)
		}
	}

	t.Run("update position to zero is sent", func(t *testing.T) {
		update(t, map[string]*terraform.ResourceAttrDiff{"position": {Old: "1", New: "0"}})
		if v, ok := got["position"]; !ok || v != float64(0) {
			t.Fatalf("expected position 0 in request, got %#v", got)
		}
	})

	t.Run("unrelated update omits position", func(t *testing.T) {
		update(t, map[string]*terraform.ResourceAttrDiff{"delay": {Old: "5", New: "10"}})
		if _, ok := got["position"]; ok {
			t.Fatalf("expected position omitted, got %#v", got)
		}
	})

	t.Run("create without position omits it", func(t *testing.T) {
		got = nil
		data, err := schema.InternalMap(s.Schema).Data(nil, &terraform.InstanceDiff{Attributes: map[string]*terraform.ResourceAttrDiff{
			"escalation_policy_id": {New: "ep"},
		}})
		if err != nil {
			t.Fatal(err)
		}
		if diags := resourceEscalationLevelCreate(ctx, data, api); diags.HasError() {
			t.Fatal(diags)
		}
		if _, ok := got["position"]; ok {
			t.Fatalf("expected position omitted, got %#v", got)
		}
	})
}
