package provider

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/rootlyhq/terraform-provider-rootly/v5/internal/acctest"
)

func TestAccResourceScheduleRotation_Validation(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				PlanOnly: true,
				Config: `
					resource "rootly_schedule_rotation" "test" {
						schedule_id          = "123"
						name                 = "name"
						active_all_week      = true
						active_time_type     = "all_day"
						position             = 1
						start_time           = "2025-06-20T00:00:00Z"

						schedule_rotationable_type       = "ScheduleCustomRotation"
						schedule_rotationable_attributes = {
							shift_length      = 7
							shift_length_unit = "days"
							handoff_time      = "09:00"
						}

						schedule_rotation_members {
							position    = 1
							member_type = "User"
							member_id   = "1"
						}

						// Duplicate position should fail
						schedule_rotation_members {
							position    = 1
							member_type = "User"
							member_id   = "2"
						}
					}
				`,
				ExpectError: acctest.ExpectLiteralErrors(
					`• Conflicting Path 1: schedule_rotation_members[Value({"member_id":"1","member_type":"User","position":1})].position`,
					`• Conflicting Path 2: schedule_rotation_members[Value({"member_id":"2","member_type":"User","position":1})].position`,
					`Values for "position" must be unique across all elements in the set.`,
				),
			},
		},
	})
}

func TestAccResourceScheduleRotation_ScheduleRotationableAttributesValidation(t *testing.T) {
	config := func(attrs string) string {
		return fmt.Sprintf(`
			resource "rootly_schedule_rotation" "test" {
				schedule_id = "123"
				name        = "name"

				schedule_rotationable_type       = "ScheduleCustomRotation"
				schedule_rotationable_attributes = {
					%s
				}
			}
		`, attrs)
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				PlanOnly: true,
				Config: config(`
					shift_length      = 7
					shift_length_unit = "days"
				`),
				ExpectError: regexp.MustCompile(`Key "handoff_time" is required`),
			},
			{
				PlanOnly: true,
				Config: config(`
					handoff_time = "09:00"
					unknown_key  = "foo"
				`),
				ExpectError: regexp.MustCompile(`Invalid Attribute Value Match`),
			},
			{
				PlanOnly: true,
				Config: config(`
					handoff_time = "09:00"
					shift_length = "seven"
				`),
				ExpectError: regexp.MustCompile(`must be an\s+integer`),
			},
			{
				// shift_length may be given as a number or a numeric string
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
				Config: config(`
					handoff_time = "09:00"
					shift_length = 7
				`),
			},
			{
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
				Config: config(`
					handoff_time = "09:00"
					shift_length = "7"
				`),
			},
		},
	})
}

func TestAccResourceScheduleRotation_UpgradeFromVersion(t *testing.T) {
	addr := "rootly_schedule_rotation.test"
	name := acctest.RandomWithPrefix("tf-rotation")

	configStateChecks := []statecheck.StateCheck{
		statecheck.ExpectKnownValue(addr, tfjsonpath.New("id"), knownvalue.NotNull()),
		statecheck.ExpectKnownValue(addr, tfjsonpath.New("schedule_id"), knownvalue.NotNull()),
		statecheck.ExpectKnownValue(addr, tfjsonpath.New("name"), knownvalue.StringExact(name)),
		statecheck.ExpectKnownValue(addr, tfjsonpath.New("position"), knownvalue.Int64Exact(1)),
		statecheck.ExpectKnownValue(addr, tfjsonpath.New("schedule_rotationable_type"), knownvalue.StringExact("ScheduleCustomRotation")),
		statecheck.ExpectKnownValue(addr, tfjsonpath.New("active_all_week"), knownvalue.Bool(true)),
		statecheck.ExpectKnownValue(addr, tfjsonpath.New("active_time_type"), knownvalue.StringExact("all_day")),
		statecheck.ExpectKnownValue(addr, tfjsonpath.New("time_zone"), knownvalue.StringExact("UTC")),
		statecheck.ExpectKnownValue(addr, tfjsonpath.New("start_time"), knownvalue.StringExact("2025-06-20T00:00:00Z")),
		statecheck.ExpectKnownValue(addr, tfjsonpath.New("active_time_attributes"), knownvalue.SetSizeExact(0)),
		statecheck.ExpectKnownValue(addr, tfjsonpath.New("schedule_rotation_members"), knownvalue.SetExact([]knownvalue.Check{
			knownvalue.ObjectExact(map[string]knownvalue.Check{
				"member_id":   knownvalue.NotNull(),
				"member_type": knownvalue.StringExact("User"),
				"position":    knownvalue.Int64Exact(1),
			}),
		})),
	}

	resource.Test(t, resource.TestCase{
		PreCheck: func() { testAccPreCheck(t) },
		Steps: []resource.TestStep{
			{
				ExternalProviders: map[string]resource.ExternalProvider{
					"rootly": {
						Source:            "rootlyhq/rootly",
						VersionConstraint: "5.17.2",
					},
				},
				Config: testAccResourceScheduleRotationConfig(name, ""),
				ConfigStateChecks: append(
					configStateChecks,
					statecheck.ExpectKnownValue(addr, tfjsonpath.New("active_days"), knownvalue.SetSizeExact(0)),
					statecheck.ExpectKnownValue(addr, tfjsonpath.New("end_time"), knownvalue.StringExact("")),
					statecheck.ExpectKnownValue(addr, tfjsonpath.New("schedule_rotationable_attributes"), knownvalue.ObjectExact(map[string]knownvalue.Check{
						"handoff_time":      knownvalue.StringExact("09:00"),
						"shift_length":      knownvalue.StringExact("7"),
						"shift_length_unit": knownvalue.StringExact("days"),
					})),
				),
			},
			{
				// Last release where schedule_rotationable_attributes was a nested object
				ExternalProviders: map[string]resource.ExternalProvider{
					"rootly": {
						Source:            "rootlyhq/rootly",
						VersionConstraint: "5.23.3",
					},
				},
				Config: testAccResourceScheduleRotationConfig(name, ""),
				ConfigStateChecks: append(
					configStateChecks,
					statecheck.ExpectKnownValue(addr, tfjsonpath.New("active_days"), knownvalue.SetSizeExact(0)),
					statecheck.ExpectKnownValue(addr, tfjsonpath.New("end_time"), knownvalue.Null()),
					statecheck.ExpectKnownValue(addr, tfjsonpath.New("schedule_rotationable_attributes"), knownvalue.ObjectExact(map[string]knownvalue.Check{
						"handoff_time":      knownvalue.StringExact("09:00"),
						"handoff_day":       knownvalue.Null(),
						"shift_length":      knownvalue.Int64Exact(7),
						"shift_length_unit": knownvalue.StringExact("days"),
					})),
				),
			},
			{
				ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
				Config:                   testAccResourceScheduleRotationConfig(name, ""),
				ConfigStateChecks: append(
					configStateChecks,
					statecheck.ExpectKnownValue(addr, tfjsonpath.New("active_days"), knownvalue.SetSizeExact(0)),
					statecheck.ExpectKnownValue(addr, tfjsonpath.New("end_time"), knownvalue.Null()),
					statecheck.ExpectKnownValue(addr, tfjsonpath.New("schedule_rotationable_attributes"), knownvalue.MapExact(map[string]knownvalue.Check{
						"handoff_time":      knownvalue.StringExact("09:00"),
						"shift_length":      knownvalue.StringExact("7"),
						"shift_length_unit": knownvalue.StringExact("days"),
					})),
				),
			},
			{
				ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
				Config: testAccResourceScheduleRotationConfig(name, `
					active_days = ["M", "T", "W"]
				`),
				ConfigStateChecks: append(
					configStateChecks,
					statecheck.ExpectKnownValue(addr, tfjsonpath.New("active_days"), knownvalue.SetExact([]knownvalue.Check{
						knownvalue.StringExact("M"),
						knownvalue.StringExact("T"),
						knownvalue.StringExact("W"),
					})),
					statecheck.ExpectKnownValue(addr, tfjsonpath.New("end_time"), knownvalue.Null()),
					statecheck.ExpectKnownValue(addr, tfjsonpath.New("schedule_rotationable_attributes"), knownvalue.MapExact(map[string]knownvalue.Check{
						"handoff_time":      knownvalue.StringExact("09:00"),
						"shift_length":      knownvalue.StringExact("7"),
						"shift_length_unit": knownvalue.StringExact("days"),
					})),
				),
			},
		},
	})
}

func TestAccResourceScheduleRotation_Basic(t *testing.T) {
	addr := "rootly_schedule_rotation.test"
	name := acctest.RandomWithPrefix("tf-rotation")

	configStateChecks := []statecheck.StateCheck{
		statecheck.ExpectKnownValue(addr, tfjsonpath.New("id"), knownvalue.NotNull()),
		statecheck.ExpectKnownValue(addr, tfjsonpath.New("schedule_id"), knownvalue.NotNull()),
		statecheck.ExpectKnownValue(addr, tfjsonpath.New("position"), knownvalue.Int64Exact(1)),
		statecheck.ExpectKnownValue(addr, tfjsonpath.New("schedule_rotationable_type"), knownvalue.StringExact("ScheduleCustomRotation")),
		statecheck.ExpectKnownValue(addr, tfjsonpath.New("active_time_type"), knownvalue.StringExact("all_day")),
		statecheck.ExpectKnownValue(addr, tfjsonpath.New("time_zone"), knownvalue.StringExact("UTC")),
		statecheck.ExpectKnownValue(addr, tfjsonpath.New("start_time"), knownvalue.StringExact("2025-06-20T00:00:00Z")),
		statecheck.ExpectKnownValue(addr, tfjsonpath.New("schedule_rotationable_attributes"), knownvalue.MapExact(map[string]knownvalue.Check{
			"handoff_time":      knownvalue.StringExact("09:00"),
			"shift_length":      knownvalue.StringExact("7"),
			"shift_length_unit": knownvalue.StringExact("days"),
		})),
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccResourceScheduleRotationConfig(name, `
					active_all_week = true
					active_time_type = "all_day"
				`),
				ConfigStateChecks: append(
					configStateChecks,
					statecheck.ExpectKnownValue(addr, tfjsonpath.New("name"), knownvalue.StringExact(name)),
					statecheck.ExpectKnownValue(addr, tfjsonpath.New("active_all_week"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue(addr, tfjsonpath.New("active_days"), knownvalue.SetSizeExact(0)),
					statecheck.ExpectKnownValue(addr, tfjsonpath.New("active_time_attributes"), knownvalue.SetSizeExact(0)),
					statecheck.ExpectKnownValue(addr, tfjsonpath.New("end_time"), knownvalue.Null()),
					statecheck.ExpectKnownValue(addr, tfjsonpath.New("schedule_rotation_members"), knownvalue.SetExact([]knownvalue.Check{
						knownvalue.ObjectExact(map[string]knownvalue.Check{
							"member_id":   knownvalue.NotNull(),
							"member_type": knownvalue.StringExact("User"),
							"position":    knownvalue.Int64Exact(1),
						}),
					})),
				),
			},
			{
				Config: testAccResourceScheduleRotationConfig(name+"-updated", `
					active_all_week = false
					active_days = ["M", "T", "W"]
					end_time = "2025-06-21T00:00:00Z"

					active_time_attributes {
						start_time = "09:00"
						end_time = "12:00"
					}

					active_time_attributes {
						start_time = "18:00"
						end_time = "21:00"
					}

					schedule_rotation_members {
						position    = 2
						member_type = "User"
						member_id   = data.rootly_user.test.id
					}
				`),
				ConfigStateChecks: append(
					configStateChecks,
					statecheck.ExpectKnownValue(addr, tfjsonpath.New("name"), knownvalue.StringExact(name+"-updated")),
					statecheck.ExpectKnownValue(addr, tfjsonpath.New("active_all_week"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue(addr, tfjsonpath.New("active_days"), knownvalue.SetExact([]knownvalue.Check{
						knownvalue.StringExact("M"),
						knownvalue.StringExact("T"),
						knownvalue.StringExact("W"),
					})),
					statecheck.ExpectKnownValue(addr, tfjsonpath.New("active_time_attributes"), knownvalue.SetExact([]knownvalue.Check{
						knownvalue.ObjectExact(map[string]knownvalue.Check{
							"start_time": knownvalue.StringExact("09:00"),
							"end_time":   knownvalue.StringExact("12:00"),
						}),
						knownvalue.ObjectExact(map[string]knownvalue.Check{
							"start_time": knownvalue.StringExact("18:00"),
							"end_time":   knownvalue.StringExact("21:00"),
						}),
					})),
					statecheck.ExpectKnownValue(addr, tfjsonpath.New("end_time"), knownvalue.StringExact("2025-06-21T00:00:00Z")),
					statecheck.ExpectKnownValue(addr, tfjsonpath.New("schedule_rotation_members"), knownvalue.SetExact([]knownvalue.Check{
						knownvalue.ObjectExact(map[string]knownvalue.Check{
							"member_id":   knownvalue.NotNull(),
							"member_type": knownvalue.StringExact("User"),
							"position":    knownvalue.Int64Exact(1),
						}),
						knownvalue.ObjectExact(map[string]knownvalue.Check{
							"member_id":   knownvalue.NotNull(),
							"member_type": knownvalue.StringExact("User"),
							"position":    knownvalue.Int64Exact(2),
						}),
					})),
				),
			},
			{
				Config: testAccResourceScheduleRotationConfig(name+"-updated-2", `
					active_all_week = true
					active_time_attributes {
						start_time = "13:00"
						end_time = "14:00"
					}
				`),
				ConfigStateChecks: append(
					configStateChecks,
					statecheck.ExpectKnownValue(addr, tfjsonpath.New("name"), knownvalue.StringExact(name+"-updated-2")),
					statecheck.ExpectKnownValue(addr, tfjsonpath.New("active_all_week"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue(addr, tfjsonpath.New("active_days"), knownvalue.SetSizeExact(0)),
					statecheck.ExpectKnownValue(addr, tfjsonpath.New("active_time_attributes"), knownvalue.SetExact([]knownvalue.Check{
						knownvalue.ObjectExact(map[string]knownvalue.Check{
							"start_time": knownvalue.StringExact("13:00"),
							"end_time":   knownvalue.StringExact("14:00"),
						}),
					})),
					statecheck.ExpectKnownValue(addr, tfjsonpath.New("end_time"), knownvalue.Null()),
					statecheck.ExpectKnownValue(addr, tfjsonpath.New("schedule_rotation_members"), knownvalue.SetExact([]knownvalue.Check{
						knownvalue.ObjectExact(map[string]knownvalue.Check{
							"member_id":   knownvalue.NotNull(),
							"member_type": knownvalue.StringExact("User"),
							"position":    knownvalue.Int64Exact(1),
						}),
					})),
				),
			},
		},
	})
}

func testAccResourceScheduleRotationConfig(name string, extras string) string {
	return fmt.Sprintf(`
data "rootly_user" "test" {
	email = "bot+tftests@rootly.com"
}

resource "rootly_schedule" "test" {
	name          = "%[1]s"
	owner_user_id = data.rootly_user.test.id
}

resource "rootly_schedule_rotation" "test" {
	schedule_id = rootly_schedule.test.id
	name        = "%[1]s"
	position    = 1
	start_time  = "2025-06-20T00:00:00Z"

	schedule_rotationable_type       = "ScheduleCustomRotation"
	schedule_rotationable_attributes = {
		shift_length      = 7
		shift_length_unit = "days"
		handoff_time      = "09:00"
	}

	%[2]s

	time_zone = "UTC"

	schedule_rotation_members {
		position    = 1
		member_type = "User"
		member_id   = data.rootly_user.test.id
	}
}
`, name, extras)
}

// For orgs with one timezone per schedule, the API ignores the rotation's
// time_zone and always echoes the schedule's. An unset time_zone must not make
// apply fail with "inconsistent result".
func TestResourceScheduleRotation_TimeZoneOwnedBySchedule(t *testing.T) {
	const scheduleTimeZone = "Europe/London"

	var attrs map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/vnd.api+json")
		if r.Method == http.MethodDelete {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		if r.Method == http.MethodPost || r.Method == http.MethodPut {
			var body struct {
				Data struct {
					Attributes map[string]any `json:"attributes"`
				} `json:"data"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			attrs = body.Data.Attributes
		}
		if attrs == nil || !strings.Contains(r.URL.Path, "schedule_rotations") {
			http.NotFound(w, r)
			return
		}
		attrs["time_zone"] = scheduleTimeZone
		attrs["position"] = 1
		attrs["schedule_id"] = "sched-1"
		delete(attrs, "schedule_rotation_members")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": map[string]any{"id": "rot-1", "type": "schedule_rotations", "attributes": attrs},
		})
	}))
	defer srv.Close()

	t.Setenv("ROOTLY_API_URL", srv.URL)
	t.Setenv("ROOTLY_API_TOKEN", "test")

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: `
resource "rootly_schedule_rotation" "test" {
	schedule_id = "sched-1"
	name        = "tf-rotation"
	position    = 1

	schedule_rotationable_type       = "ScheduleCustomRotation"
	schedule_rotationable_attributes = {
		shift_length      = 7
		shift_length_unit = "days"
		handoff_time      = "09:00"
	}
}`,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("rootly_schedule_rotation.test", tfjsonpath.New("time_zone"), knownvalue.StringExact(scheduleTimeZone)),
				},
			},
		},
	})
}
