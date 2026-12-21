package provider

import (
	"context"
	"strings"
	"testing"

	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/stretchr/testify/require"
)

func TestAlertsSourceSourceTypeSchema(t *testing.T) {
	t.Parallel()

	sourceTypeSchemas := map[string]*schema.Schema{
		"resource":    resourceAlertsSource().Schema["source_type"],
		"data source": dataSourceAlertsSource().Schema["source_type"],
	}

	for name, sourceType := range sourceTypeSchemas {
		for _, valid := range []string{"cloudflare", "kibana", "crowdstrike"} {
			_, errs := sourceType.ValidateFunc(valid, "source_type")
			require.Empty(t, errs, "%s should accept source_type %q", name, valid)
		}
	}
}

func TestAlertsSourceSeededUrgencyRulesDiff(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name             string
		sourceType       string
		configSourceType cty.Value
		configuredRules  []cty.Value
		expectRulesDiff  bool
	}{
		{name: "kibana without configured rules keeps seeded rules", sourceType: "kibana", expectRulesDiff: false},
		{name: "kibana with configured rules applies them", sourceType: "kibana", configuredRules: []cty.Value{urgencyRuleConfig("Low")}, expectRulesDiff: true},
		{name: "kibana with seeded rules in config has no diff", sourceType: "kibana", configuredRules: []cty.Value{urgencyRuleConfig("High")}, expectRulesDiff: false},
		{name: "generic_webhook without configured rules removes them", sourceType: "generic_webhook", expectRulesDiff: true},
		{name: "kibana with source_type unknown at plan keeps seeded rules", sourceType: "kibana", configSourceType: cty.UnknownVal(cty.String), expectRulesDiff: false},
		{name: "crowdstrike without configured rules keeps seeded rules", sourceType: "crowdstrike", expectRulesDiff: false},
		{name: "crowdstrike with configured rules applies them", sourceType: "crowdstrike", configuredRules: []cty.Value{urgencyRuleConfig("Low")}, expectRulesDiff: true},
		{name: "crowdstrike with seeded rules in config has no diff", sourceType: "crowdstrike", configuredRules: []cty.Value{urgencyRuleConfig("High")}, expectRulesDiff: false},
		{name: "crowdstrike with source_type unknown at plan keeps seeded rules", sourceType: "crowdstrike", configSourceType: cty.UnknownVal(cty.String), expectRulesDiff: false},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			resource := resourceAlertsSource()
			block := resource.CoreConfigSchema()
			configSourceType := testCase.configSourceType
			if configSourceType == cty.NilVal {
				configSourceType = cty.StringVal(testCase.sourceType)
			}
			config := alertsSourceConfig(t, block, configSourceType, testCase.configuredRules)

			state := alertsSourceStateWithSeededUrgencyRule(testCase.sourceType)
			state.RawConfig = config

			diff, err := resource.Diff(context.Background(), state, terraform.NewResourceConfigShimmed(config, block), nil)
			require.NoError(t, err)

			require.Equal(t, testCase.expectRulesDiff, hasUrgencyRulesDiff(diff))
		})
	}
}

func TestAlertsSourceSeededResolutionRuleDiff(t *testing.T) {
	t.Parallel()

	resource := resourceAlertsSource()
	block := resource.CoreConfigSchema()
	config := alertsSourceConfig(t, block, cty.StringVal("crowdstrike"), nil)

	state := alertsSourceStateWithSeededUrgencyRule("crowdstrike")
	for key, value := range map[string]string{
		"resolution_rule_attributes.#":                                  "1",
		"resolution_rule_attributes.0.enabled":                          "true",
		"resolution_rule_attributes.0.condition_type":                   "all",
		"resolution_rule_attributes.0.identifier_reference_kind":        "payload",
		"resolution_rule_attributes.0.identifier_json_path":             "$.data['trigger.detection.detection_id']",
		"resolution_rule_attributes.0.conditions_attributes.#":          "1",
		"resolution_rule_attributes.0.conditions_attributes.0.field":    "$.data['trigger.detection.status']",
		"resolution_rule_attributes.0.conditions_attributes.0.operator": "is",
		"resolution_rule_attributes.0.conditions_attributes.0.value":    "Closed",
	} {
		state.Attributes[key] = value
	}
	state.RawConfig = config

	diff, err := resource.Diff(context.Background(), state, terraform.NewResourceConfigShimmed(config, block), nil)
	require.NoError(t, err)

	require.False(t, hasDiffWithPrefix(diff, "resolution_rule_attributes"), "minimal crowdstrike config should keep the seeded resolution rule")
}

func alertsSourceConfig(t *testing.T, block interface {
	CoerceValue(cty.Value) (cty.Value, error)
}, sourceType cty.Value, rules []cty.Value) cty.Value {
	t.Helper()

	attributes := map[string]cty.Value{
		"name":        cty.StringVal("tf-alerts-source"),
		"source_type": sourceType,
	}
	if rules != nil {
		attributes["alert_source_urgency_rules_attributes"] = cty.ListVal(rules)
	}

	config, err := block.CoerceValue(cty.ObjectVal(attributes))
	require.NoError(t, err)

	return config
}

func urgencyRuleConfig(value string) cty.Value {
	return cty.ObjectVal(map[string]cty.Value{
		"kind":             cty.StringVal("payload"),
		"json_path":        cty.StringVal("$.urgency"),
		"operator":         cty.StringVal("is"),
		"value":            cty.StringVal(value),
		"alert_urgency_id": cty.StringVal("urgency-id"),
	})
}

func alertsSourceStateWithSeededUrgencyRule(sourceType string) *terraform.InstanceState {
	return &terraform.InstanceState{
		ID: "alerts-source-id",
		Attributes: map[string]string{
			"id":                     "alerts-source-id",
			"name":                   "tf-alerts-source",
			"source_type":            sourceType,
			"deduplication_key_kind": "payload",
			"alert_source_urgency_rules_attributes.#":                  "1",
			"alert_source_urgency_rules_attributes.0.kind":             "payload",
			"alert_source_urgency_rules_attributes.0.json_path":        "$.urgency",
			"alert_source_urgency_rules_attributes.0.operator":         "is",
			"alert_source_urgency_rules_attributes.0.value":            "High",
			"alert_source_urgency_rules_attributes.0.alert_urgency_id": "urgency-id",
		},
	}
}

func hasUrgencyRulesDiff(diff *terraform.InstanceDiff) bool {
	return hasDiffWithPrefix(diff, "alert_source_urgency_rules_attributes")
}

func hasDiffWithPrefix(diff *terraform.InstanceDiff, prefix string) bool {
	if diff == nil {
		return false
	}

	for key := range diff.Attributes {
		if strings.HasPrefix(key, prefix) {
			return true
		}
	}

	return false
}
