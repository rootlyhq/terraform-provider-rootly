package provider

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
)

func TestAccResourceEscalationPath(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-ep")

	resource.ParallelTest(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
		},
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccResourceEscalationPathConfig(rName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("rootly_escalation_path.test", "name", rName+"-path"),
					resource.TestCheckResourceAttr("rootly_escalation_path.test", "default", "false"),
					resource.TestCheckResourceAttr("rootly_escalation_path.test", "time_restriction_time_zone", "America/New_York"),
					resource.TestCheckResourceAttr("rootly_escalation_path.test", "time_restrictions.#", "2"),
					resource.TestCheckResourceAttr("rootly_escalation_path.test", "time_restrictions.0.start_day", "monday"),
					resource.TestCheckResourceAttr("rootly_escalation_path.test", "time_restrictions.0.start_time", "17:00"),
					resource.TestCheckResourceAttr("rootly_escalation_path.test", "time_restrictions.0.end_day", "tuesday"),
					resource.TestCheckResourceAttr("rootly_escalation_path.test", "time_restrictions.0.end_time", "07:00"),
					resource.TestCheckResourceAttr("rootly_escalation_path.test", "time_restrictions.1.start_day", "tuesday"),
					resource.TestCheckResourceAttr("rootly_escalation_path.test", "time_restrictions.1.start_time", "17:00"),
					resource.TestCheckResourceAttr("rootly_escalation_path.test", "time_restrictions.1.end_day", "wednesday"),
					resource.TestCheckResourceAttr("rootly_escalation_path.test", "time_restrictions.1.end_time", "07:00"),
					resource.TestCheckResourceAttr("rootly_escalation_path.test", "initial_delay", "5"),
					resource.TestCheckResourceAttr("rootly_escalation_path.test", "retrigger_timeout_minutes", "30"),
				),
			},
			{
				Config: testAccResourceEscalationPathUpdatedConfig(rName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("rootly_escalation_path.test", "name", rName+"-path-updated"),
					resource.TestCheckResourceAttr("rootly_escalation_path.test", "default", "false"),
					resource.TestCheckResourceAttr("rootly_escalation_path.test", "time_restriction_time_zone", "Pacific/Honolulu"),
					resource.TestCheckResourceAttr("rootly_escalation_path.test", "time_restrictions.#", "1"),
					resource.TestCheckResourceAttr("rootly_escalation_path.test", "time_restrictions.0.start_day", "friday"),
					resource.TestCheckResourceAttr("rootly_escalation_path.test", "time_restrictions.0.start_time", "18:00"),
					resource.TestCheckResourceAttr("rootly_escalation_path.test", "time_restrictions.0.end_day", "monday"),
					resource.TestCheckResourceAttr("rootly_escalation_path.test", "time_restrictions.0.end_time", "08:00"),
					resource.TestCheckResourceAttr("rootly_escalation_path.test", "initial_delay", "0"),
					resource.TestCheckResourceAttr("rootly_escalation_path.test", "retrigger_timeout_minutes", "-1"),
				),
			},
			{
				// Clearing the attribute must round-trip to null (inherit), not stay at the previous value.
				Config: testAccResourceEscalationPathClearedConfig(rName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("rootly_escalation_path.test", "retrigger_timeout_minutes", "0"),
				),
			},
		},
	})
}

func testAccResourceEscalationPathConfig(rName string) string {
	return fmt.Sprintf(`
resource "rootly_escalation_policy" "test" {
	name = "%s-ep"
}

resource "rootly_escalation_path" "test" {
	name = "%s-path"
	default = false
	escalation_policy_id = rootly_escalation_policy.test.id
	initial_delay = 5
	retrigger_timeout_minutes = 30
	time_restriction_time_zone = "America/New_York"
	time_restrictions {
		start_day = "monday"
		start_time = "17:00"
		end_day = "tuesday"
		end_time = "07:00"
	}
	time_restrictions {
		start_day = "tuesday"
		start_time = "17:00"
		end_day = "wednesday"
		end_time = "07:00"
	}
}
`, rName, rName)
}

func testAccResourceEscalationPathUpdatedConfig(rName string) string {
	return fmt.Sprintf(`
resource "rootly_escalation_policy" "test" {
	name = "%s-ep"
}

resource "rootly_escalation_path" "test" {
	name = "%s-path-updated"
	default = false
	escalation_policy_id = rootly_escalation_policy.test.id
	initial_delay = 0
	retrigger_timeout_minutes = -1
	time_restriction_time_zone = "Pacific/Honolulu"
	time_restrictions {
		start_day = "friday"
		start_time = "18:00"
		end_day = "monday"
		end_time = "08:00"
	}
}
`, rName, rName)
}

func TestAccResourceEscalationPathDeferral(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-test")

	resource.ParallelTest(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
		},
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccResourceEscalationPathDeferralConfig(rName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("rootly_escalation_path.deferral", "name", rName+"-deferral-path"),
					resource.TestCheckResourceAttr("rootly_escalation_path.deferral", "path_type", "deferral"),
					resource.TestCheckResourceAttr("rootly_escalation_path.deferral", "after_deferral_behavior", "re_evaluate"),
					resource.TestCheckResourceAttr("rootly_escalation_path.deferral", "rules.#", "1"),
				),
			},
			{
				Config: testAccResourceEscalationPathDeferralUpdatedConfig(rName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("rootly_escalation_path.deferral", "name", rName+"-deferral-path-updated"),
					resource.TestCheckResourceAttr("rootly_escalation_path.deferral", "path_type", "deferral"),
					resource.TestCheckResourceAttr("rootly_escalation_path.deferral", "after_deferral_behavior", "re_evaluate"),
					resource.TestCheckResourceAttr("rootly_escalation_path.deferral", "rules.#", "1"),
				),
			},
		},
	})
}

func testAccResourceEscalationPathDeferralConfig(rName string) string {
	return fmt.Sprintf(`
resource "rootly_escalation_policy" "deferral_test" {
	name = "%s-ep"
}

resource "rootly_escalation_path" "deferral" {
	name                   = "%s-deferral-path"
	default                = false
	escalation_policy_id   = rootly_escalation_policy.deferral_test.id
	path_type              = "deferral"
	after_deferral_behavior = "re_evaluate"

	rules {
		rule_type = "deferral_window"
		time_zone = "America/Los_Angeles"
		time_blocks {
			monday     = true
			tuesday    = true
			start_time = "17:00"
			end_time   = "07:00"
		}
	}
}
`, rName, rName)
}

func testAccResourceEscalationPathDeferralUpdatedConfig(rName string) string {
	return fmt.Sprintf(`
resource "rootly_escalation_policy" "deferral_test" {
	name = "%s-ep"
}

resource "rootly_escalation_path" "deferral" {
	name                   = "%s-deferral-path-updated"
	default                = false
	escalation_policy_id   = rootly_escalation_policy.deferral_test.id
	path_type              = "deferral"
	after_deferral_behavior = "re_evaluate"

	rules {
		rule_type = "deferral_window"
		time_zone = "America/New_York"
		time_blocks {
			monday     = true
			wednesday  = true
			friday     = true
			start_time = "18:00"
			end_time   = "08:00"
		}
		time_blocks {
			saturday   = true
			sunday     = true
			all_day    = true
		}
	}
}
`, rName, rName)
}

func TestAccResourceEscalationPathDeferralExecutePath(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-test")

	resource.ParallelTest(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
		},
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccResourceEscalationPathDeferralExecutePathConfig(rName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("rootly_escalation_path.deferral_exec", "name", rName+"-deferral-exec"),
					resource.TestCheckResourceAttr("rootly_escalation_path.deferral_exec", "path_type", "deferral"),
					resource.TestCheckResourceAttr("rootly_escalation_path.deferral_exec", "after_deferral_behavior", "execute_path"),
					resource.TestCheckResourceAttrSet("rootly_escalation_path.deferral_exec", "after_deferral_path_id"),
				),
			},
		},
	})
}

func testAccResourceEscalationPathDeferralExecutePathConfig(rName string) string {
	return fmt.Sprintf(`
resource "rootly_escalation_policy" "exec_test" {
	name = "%s-ep"
}

resource "rootly_escalation_path" "target" {
	name                 = "%s-target-path"
	default              = false
	escalation_policy_id = rootly_escalation_policy.exec_test.id
	path_type            = "escalation"

	rules {
		rule_type           = "working_hour"
		within_working_hour = true
	}
}

resource "rootly_escalation_path" "deferral_exec" {
	name                    = "%s-deferral-exec"
	default                 = false
	escalation_policy_id    = rootly_escalation_policy.exec_test.id
	path_type               = "deferral"
	after_deferral_behavior = "execute_path"
	after_deferral_path_id  = rootly_escalation_path.target.id

	rules {
		rule_type = "deferral_window"
		time_zone = "Etc/UTC"
		time_blocks {
			monday     = true
			tuesday    = true
			wednesday  = true
			thursday   = true
			friday     = true
			start_time = "22:00"
			end_time   = "06:00"
		}
	}
}
`, rName, rName, rName)
}

func TestAccResourceEscalationPathServiceRule(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-test")

	resource.ParallelTest(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
		},
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccResourceEscalationPathServiceRuleConfig(rName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("rootly_escalation_path.service_rule", "name", rName+"-service-path"),
					resource.TestCheckResourceAttr("rootly_escalation_path.service_rule", "rules.#", "1"),
				),
			},
		},
	})
}

func testAccResourceEscalationPathServiceRuleConfig(rName string) string {
	return fmt.Sprintf(`
resource "rootly_escalation_policy" "svc_test" {
	name = "%s-ep"
}

resource "rootly_service" "test" {
	name = "%s-svc"
}

resource "rootly_escalation_path" "service_rule" {
	name                 = "%s-service-path"
	default              = false
	escalation_policy_id = rootly_escalation_policy.svc_test.id
	match_mode           = "match-any-rule"

	rules {
		rule_type   = "service"
		service_ids = [rootly_service.test.id]
	}
}
`, rName, rName, rName)
}

func TestAccResourceEscalationPathWithAllRuleTypes(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-test")

	resource.ParallelTest(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
		},
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccResourceEscalationPathWithAllRuleTypesConfig(rName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("rootly_escalation_path.test_rules", "name", rName+"-path"),
					resource.TestCheckResourceAttr("rootly_escalation_path.test_rules", "match_mode", "match-any-rule"),
					resource.TestCheckResourceAttr("rootly_escalation_path.test_rules", "rules.#", "4"),
				),
			},
			{
				Config: testAccResourceEscalationPathWithAllRuleTypesUpdatedConfig(rName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("rootly_escalation_path.test_rules", "name", rName+"-path-updated"),
					resource.TestCheckResourceAttr("rootly_escalation_path.test_rules", "match_mode", "match-all-rules"),
					resource.TestCheckResourceAttr("rootly_escalation_path.test_rules", "rules.#", "2"),
				),
			},
		},
	})
}

func testAccResourceEscalationPathWithAllRuleTypesConfig(rName string) string {
	return fmt.Sprintf(`
resource "rootly_escalation_policy" "test_rules" {
	name       = "%s-ep"
	depends_on = [rootly_alert_urgency.test, rootly_alert_field.test]
}

resource "rootly_alert_urgency" "test" {
	name        = "%s-urgency"
	description = "Test urgency for escalation path rules"
}

resource "rootly_alert_field" "test" {
	name = "%s-alert-field"
}

resource "rootly_escalation_path" "test_rules" {
	name                 = "%s-path"
	default              = false
	escalation_policy_id = rootly_escalation_policy.test_rules.id
	match_mode           = "match-any-rule"
	depends_on           = [rootly_alert_field.test, rootly_alert_urgency.test]

	rules {
		rule_type   = "alert_urgency"
		urgency_ids = [rootly_alert_urgency.test.id]
	}

	rules {
		rule_type           = "working_hour"
		within_working_hour = true
	}

	rules {
		rule_type = "json_path"
		json_path = "$.severity"
		operator  = "is"
		value     = "critical"
	}

	rules {
		rule_type      = "field"
		fieldable_type = "AlertField"
		fieldable_id   = rootly_alert_field.test.id
		operator       = "is_one_of"
		values         = ["value1", "value2"]
	}
}
`, rName, rName, rName, rName)
}

func testAccResourceEscalationPathWithAllRuleTypesUpdatedConfig(rName string) string {
	return fmt.Sprintf(`
resource "rootly_escalation_policy" "test_rules" {
	name       = "%s-ep"
	depends_on = [rootly_alert_urgency.test, rootly_alert_field.test]
}

resource "rootly_alert_urgency" "test" {
	name        = "%s-urgency"
	description = "Test urgency for escalation path rules"
}

resource "rootly_alert_field" "test" {
	name = "%s-alert-field"
}

resource "rootly_escalation_path" "test_rules" {
	name                 = "%s-path-updated"
	default              = false
	escalation_policy_id = rootly_escalation_policy.test_rules.id
	match_mode           = "match-all-rules"
	depends_on           = [rootly_alert_field.test, rootly_alert_urgency.test]

	rules {
		rule_type      = "field"
		fieldable_type = "AlertField"
		fieldable_id   = rootly_alert_field.test.id
		operator       = "contains"
		values         = ["updated-value"]
	}

	rules {
		rule_type = "json_path"
		json_path = "$.priority"
		operator  = "is_not"
		value     = "low"
	}
}
`, rName, rName, rName, rName)
}

func TestAccResourceEscalationPathSourceAndRelatedIncidentsRules(t *testing.T) {
	// The `source` and `related_incidents` escalation path rule types are gated behind a
	// team-level feature that is not enabled on the CI test org, so the API rejects them
	// with 422 "Source rules are not enabled for this team". Skip until the feature is
	// enabled for the test account; the enum validation, example, and docs still cover the
	// provider-side change.
	t.Skip("Skipped: source/related_incidents escalation rules require a team feature not enabled on the CI test org")

	rName := acctest.RandomWithPrefix("tf-test")

	resource.ParallelTest(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
		},
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccResourceEscalationPathSourceAndRelatedIncidentsRulesConfig(rName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("rootly_escalation_path.source_related", "name", rName+"-source-related-path"),
					resource.TestCheckResourceAttr("rootly_escalation_path.source_related", "match_mode", "match-any-rule"),
					resource.TestCheckResourceAttr("rootly_escalation_path.source_related", "rules.#", "2"),
				),
			},
		},
	})
}

func testAccResourceEscalationPathSourceAndRelatedIncidentsRulesConfig(rName string) string {
	return fmt.Sprintf(`
resource "rootly_escalation_policy" "source_related" {
	name = "%s-ep"
}

resource "rootly_escalation_path" "source_related" {
	name                 = "%s-source-related-path"
	default              = false
	escalation_policy_id = rootly_escalation_policy.source_related.id
	match_mode           = "match-any-rule"

	rules {
		rule_type = "source"
		operator  = "is_one_of"
		values    = ["manual", "datadog"]
	}

	rules {
		rule_type = "related_incidents"
		operator  = "is_set"
	}
}
`, rName, rName)
}

func testAccResourceEscalationPathClearedConfig(rName string) string {
	return fmt.Sprintf(`
resource "rootly_escalation_policy" "test" {
	name = "%s-ep"
}

resource "rootly_escalation_path" "test" {
	name = "%s-path-updated"
	default = false
	escalation_policy_id = rootly_escalation_policy.test.id
	initial_delay = 0
	time_restriction_time_zone = "Pacific/Honolulu"
	time_restrictions {
		start_day = "friday"
		start_time = "18:00"
		end_day = "monday"
		end_time = "08:00"
	}
}
`, rName, rName)
}

func TestAccResourceEscalationPathNotificationTypeRules(t *testing.T) {
	// Audible/quiet notification type conditions are gated behind a team-level feature that
	// is not enabled on the CI test org, so the API rejects notification_type_rules with a
	// 422. Skip until the feature is enabled for the test account; the schema validation,
	// example, and docs still cover the provider-side change.
	t.Skip("Skipped: audible/quiet notification type conditions require a team feature not enabled on the CI test org")

	rName := acctest.RandomWithPrefix("tf-test")

	resource.ParallelTest(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
		},
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccResourceEscalationPathNotificationTypeRulesConfig(rName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("rootly_escalation_path.notification_type", "name", rName+"-notification-type-path"),
					resource.TestCheckResourceAttr("rootly_escalation_path.notification_type", "notification_type_fallback", "quiet"),
					resource.TestCheckResourceAttr("rootly_escalation_path.notification_type", "notification_type_rules.#", "2"),
					resource.TestCheckResourceAttr("rootly_escalation_path.notification_type", "notification_type_rules.0.notification_type", "audible"),
					resource.TestCheckResourceAttr("rootly_escalation_path.notification_type", "notification_type_rules.0.match_mode", "match-all-rules"),
					resource.TestCheckResourceAttr("rootly_escalation_path.notification_type", "notification_type_rules.0.conditions.#", "2"),
					resource.TestCheckResourceAttr("rootly_escalation_path.notification_type", "notification_type_rules.0.conditions.0.rule_type", "alert_urgency"),
					resource.TestCheckResourceAttr("rootly_escalation_path.notification_type", "notification_type_rules.0.conditions.1.rule_type", "deferral_window"),
					resource.TestCheckResourceAttr("rootly_escalation_path.notification_type", "notification_type_rules.1.notification_type", "quiet"),
					resource.TestCheckResourceAttr("rootly_escalation_path.notification_type", "notification_type_rules.1.conditions.#", "1"),
				),
			},
			{
				Config: testAccResourceEscalationPathNotificationTypeRulesUpdatedConfig(rName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("rootly_escalation_path.notification_type", "name", rName+"-notification-type-path-updated"),
					resource.TestCheckResourceAttr("rootly_escalation_path.notification_type", "notification_type_fallback", "audible"),
					resource.TestCheckResourceAttr("rootly_escalation_path.notification_type", "notification_type_rules.#", "1"),
					resource.TestCheckResourceAttr("rootly_escalation_path.notification_type", "notification_type_rules.0.notification_type", "quiet"),
					resource.TestCheckResourceAttr("rootly_escalation_path.notification_type", "notification_type_rules.0.match_mode", "match-any-rule"),
					resource.TestCheckResourceAttr("rootly_escalation_path.notification_type", "notification_type_rules.0.conditions.#", "1"),
					resource.TestCheckResourceAttr("rootly_escalation_path.notification_type", "notification_type_rules.0.conditions.0.rule_type", "working_hour"),
				),
			},
		},
	})
}

func testAccResourceEscalationPathNotificationTypeRulesConfig(rName string) string {
	return fmt.Sprintf(`
resource "rootly_escalation_policy" "notification_type" {
	name       = "%s-ep"
	depends_on = [rootly_alert_urgency.notification_type]
}

resource "rootly_alert_urgency" "notification_type" {
	name        = "%s-urgency"
	description = "Test urgency for notification type conditions"
}

resource "rootly_escalation_path" "notification_type" {
	name                       = "%s-notification-type-path"
	default                    = true
	escalation_policy_id       = rootly_escalation_policy.notification_type.id
	notification_type_fallback = "quiet"
	depends_on                 = [rootly_alert_urgency.notification_type]

	notification_type_rules {
		notification_type = "audible"
		match_mode        = "match-all-rules"

		conditions {
			rule_type   = "alert_urgency"
			urgency_ids = [rootly_alert_urgency.notification_type.id]
		}

		conditions {
			rule_type = "deferral_window"
			time_zone = "America/New_York"
			time_blocks {
				monday     = true
				tuesday    = true
				wednesday  = true
				thursday   = true
				friday     = true
				start_time = "09:00"
				end_time   = "17:00"
			}
		}
	}

	notification_type_rules {
		notification_type = "quiet"
		match_mode        = "match-all-rules"

		conditions {
			rule_type = "json_path"
			json_path = "$.severity"
			operator  = "is"
			value     = "info"
		}
	}
}
`, rName, rName, rName)
}

func testAccResourceEscalationPathNotificationTypeRulesUpdatedConfig(rName string) string {
	return fmt.Sprintf(`
resource "rootly_escalation_policy" "notification_type" {
	name = "%s-ep"
}

resource "rootly_escalation_path" "notification_type" {
	name                       = "%s-notification-type-path-updated"
	default                    = true
	escalation_policy_id       = rootly_escalation_policy.notification_type.id
	notification_type_fallback = "audible"

	notification_type_rules {
		notification_type = "quiet"
		match_mode        = "match-any-rule"

		conditions {
			rule_type           = "working_hour"
			within_working_hour = false
		}
	}
}
`, rName, rName)
}

// An update that doesn't touch initial_delay must not reset it to 0.
func TestAccResourceEscalationPathInitialDelayPreservedOnUpdate(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-ep")

	resource.ParallelTest(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
		},
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccResourceEscalationPathInitialDelayConfig(rName, "a"),
				Check:  resource.TestCheckResourceAttr("rootly_escalation_path.test", "initial_delay", "7"),
			},
			{
				Config: testAccResourceEscalationPathInitialDelayConfig(rName, "b"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("rootly_escalation_path.test", "name", rName+"-path-b"),
					resource.TestCheckResourceAttr("rootly_escalation_path.test", "initial_delay", "7"),
				),
			},
		},
	})
}

func testAccResourceEscalationPathInitialDelayConfig(rName, suffix string) string {
	return fmt.Sprintf(`
resource "rootly_escalation_policy" "test" {
	name = "%s-ep"
}

resource "rootly_escalation_path" "test" {
	name = "%s-path-%s"
	default = false
	escalation_policy_id = rootly_escalation_policy.test.id
	initial_delay = 7
	time_restriction_time_zone = "America/New_York"
	time_restrictions {
		start_day = "monday"
		start_time = "17:00"
		end_day = "tuesday"
		end_time = "07:00"
	}
}
`, rName, rName, suffix)
}
