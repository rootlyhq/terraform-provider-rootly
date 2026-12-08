package provider

import (
	"encoding/json"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

const alertRouteTestLiveRules = `[
	{
		"id": "rule-infra", "name": "Infra", "position": 1, "fallback_rule": false, "non_paging": false,
		"alerts_source_ids": ["source-1"], "created_at": "2026-12-01T00:00:00Z",
		"destinations": [{
			"id": "target-dynamic", "target_type": "dynamic", "catalog_type": "Service", "catalog_id": null,
			"match_keys": [{"property_ref": "builtin:name", "source_kind": "payload", "source_ref": "$.service", "normalizers": {"ignore_case": true, "ignore_whitespace": true, "strip_prefix": "svc-"}}],
			"fallback_target_type": "EscalationPolicy", "fallback_target_id": "ep-fallback"
		}],
		"condition_groups": [{"id": "group-infra", "position": 1, "conditions": [
			{"id": "condition-infra", "property_field_condition_type": "is_one_of", "property_field_name": "$.team", "property_field_type": "payload", "property_field_value": null, "property_field_values": ["infra"], "alert_urgency_ids": [], "conditionable_type": null, "conditionable_id": null}
		]}]
	},
	{
		"id": "rule-payments", "name": "Payments", "position": 2, "fallback_rule": false, "non_paging": false, "alerts_source_ids": [],
		"destinations": [{"id": "target-ep", "target_type": "EscalationPolicy", "target_id": "ep-payments"}],
		"condition_groups": [{"id": "group-payments", "position": 1, "conditions": [
			{"id": "condition-payments", "property_field_condition_type": "is_one_of", "property_field_name": "$.team", "property_field_type": "payload", "property_field_value": null, "property_field_values": ["payments"], "alert_urgency_ids": [], "conditionable_type": null, "conditionable_id": null}
		]}]
	},
	{
		"id": "rule-fallback", "name": "Fallback", "position": 3, "fallback_rule": true, "non_paging": false, "alerts_source_ids": [],
		"destinations": [{"id": "target-group", "target_type": "Group", "target_id": "group-oncall"}],
		"condition_groups": []
	}
]`

func alertRouteTestConfig() []map[string]interface{} {
	return []map[string]interface{}{
		{
			"name":              "Infra",
			"alerts_source_ids": []interface{}{"source-1"},
			"destinations": []interface{}{map[string]interface{}{
				"target_type":          "dynamic",
				"catalog_type":         "Service",
				"match_keys":           []interface{}{map[string]interface{}{"property_ref": "builtin:name", "source_kind": "payload", "source_ref": "$.service", "strip_prefix": "svc-"}},
				"fallback_target_type": "EscalationPolicy",
				"fallback_target_id":   "ep-fallback",
			}},
			"condition_groups": []interface{}{alertRouteTestGroup("infra")},
		},
		{
			"name":             "Payments",
			"destinations":     []interface{}{map[string]interface{}{"target_type": "EscalationPolicy", "target_id": "ep-payments"}},
			"condition_groups": []interface{}{alertRouteTestGroup("payments")},
		},
		{
			"fallback_rule": true,
			"destinations":  []interface{}{map[string]interface{}{"target_type": "Group", "target_id": "group-oncall"}},
		},
	}
}

func alertRouteTestGroup(team string) map[string]interface{} {
	return map[string]interface{}{
		"position": 1,
		"conditions": []interface{}{map[string]interface{}{
			"property_field_type":   "payload",
			"property_field_name":   "$.team",
			"property_field_values": []interface{}{team},
		}},
	}
}

func alertRouteTestDesired(t *testing.T, rules []map[string]interface{}) []interface{} {
	t.Helper()
	list := make([]interface{}, 0, len(rules))
	for _, rule := range rules {
		list = append(list, rule)
	}
	d := schema.TestResourceDataRaw(t, resourceAlertRoute().Schema, map[string]interface{}{
		"name":              "Route",
		"alerts_source_ids": []interface{}{"source-1"},
		"rules":             list,
	})
	return d.Get("rules").([]interface{})
}

func alertRouteTestLive(t *testing.T) []interface{} {
	t.Helper()
	var rules []interface{}
	if err := json.Unmarshal([]byte(alertRouteTestLiveRules), &rules); err != nil {
		t.Fatal(err)
	}
	return rules
}

func assertAlertRouteJSON(t *testing.T, got interface{}, want string) {
	t.Helper()
	encoded, err := json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	var gotValue, wantValue interface{}
	if err := json.Unmarshal(encoded, &gotValue); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(want), &wantValue); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(gotValue, wantValue) {
		t.Errorf("got  %s\nwant %s", encoded, want)
	}
}

func TestAlertRouteRuleChanges(t *testing.T) {
	cases := []struct {
		name      string
		edit      func(rules []map[string]interface{}) []map[string]interface{}
		positions map[int]int
		want      string
	}{
		{
			name: "unchanged route sends no rules",
			edit: func(rules []map[string]interface{}) []map[string]interface{} { return rules },
			want: `[]`,
		},
		{
			name: "a condition change on one rule leaves the others alone",
			edit: func(rules []map[string]interface{}) []map[string]interface{} {
				rules[1]["condition_groups"] = []interface{}{alertRouteTestGroup("billing")}
				return rules
			},
			want: `[{"id": "rule-payments", "condition_groups": [{"id": "group-payments", "conditions": [{
				"id": "condition-payments", "property_field_condition_type": "is_one_of", "property_field_name": "$.team", "property_field_type": "payload",
				"property_field_value": null, "property_field_values": ["billing"], "alert_urgency_ids": [], "conditionable_type": null, "conditionable_id": null
			}]}]}]`,
		},
		{
			name: "a renamed rule is deleted and created again",
			edit: func(rules []map[string]interface{}) []map[string]interface{} {
				rules[1]["name"] = "Billing"
				return rules
			},
			want: `[
				{"id": "rule-payments", "_destroy": true},
				{"name": "Billing", "fallback_rule": false, "non_paging": false,
				 "destinations": [{"target_type": "EscalationPolicy", "target_id": "ep-payments"}],
				 "condition_groups": [{"position": 1, "conditions": [{"property_field_condition_type": "is_one_of", "property_field_name": "$.team", "property_field_type": "payload", "property_field_value": null, "property_field_values": ["payments"], "alert_urgency_ids": [], "conditionable_type": null, "conditionable_id": null}]}]}
			]`,
		},
		{
			name: "removed rules are deleted before new ones are created at their configured position",
			edit: func(rules []map[string]interface{}) []map[string]interface{} {
				search := map[string]interface{}{
					"name":             "Search",
					"destinations":     []interface{}{map[string]interface{}{"target_type": "Service", "target_id": "service-search"}},
					"condition_groups": []interface{}{alertRouteTestGroup("search")},
				}
				return []map[string]interface{}{search, rules[0], rules[2]}
			},
			positions: map[int]int{0: 1},
			want: `[
				{"id": "rule-payments", "_destroy": true},
				{"name": "Search", "position": 1, "fallback_rule": false, "non_paging": false,
				 "destinations": [{"target_type": "Service", "target_id": "service-search"}],
				 "condition_groups": [{"position": 1, "conditions": [{"property_field_condition_type": "is_one_of", "property_field_name": "$.team", "property_field_type": "payload", "property_field_value": null, "property_field_values": ["search"], "alert_urgency_ids": [], "conditionable_type": null, "conditionable_id": null}]}]}
			]`,
		},
		{
			name: "a changed fallback is updated in place",
			edit: func(rules []map[string]interface{}) []map[string]interface{} {
				destination := rules[0]["destinations"].([]interface{})[0].(map[string]interface{})
				destination["fallback_target_type"] = "Group"
				destination["fallback_target_id"] = "group-oncall"
				return rules
			},
			want: `[{"id": "rule-infra", "destinations": [{"id": "target-dynamic", "fallback_target_type": "Group", "fallback_target_id": "group-oncall"}]}]`,
		},
		{
			name: "a removed fallback is cleared in place",
			edit: func(rules []map[string]interface{}) []map[string]interface{} {
				destination := rules[0]["destinations"].([]interface{})[0].(map[string]interface{})
				delete(destination, "fallback_target_type")
				delete(destination, "fallback_target_id")
				return rules
			},
			want: `[{"id": "rule-infra", "destinations": [{"id": "target-dynamic", "fallback_target_type": null, "fallback_target_id": null}]}]`,
		},
		{
			name: "a normalizer change replaces the dynamic destination",
			edit: func(rules []map[string]interface{}) []map[string]interface{} {
				destination := rules[0]["destinations"].([]interface{})[0].(map[string]interface{})
				matchKey := destination["match_keys"].([]interface{})[0].(map[string]interface{})
				matchKey["ignore_case"] = false
				return rules
			},
			want: `[{"id": "rule-infra", "destinations": [
				{"id": "target-dynamic", "_destroy": true},
				{"target_type": "dynamic", "catalog_type": "Service", "catalog_id": null,
				 "match_keys": [{"property_ref": "builtin:name", "source_kind": "payload", "source_ref": "$.service", "normalizers": {"ignore_case": false, "ignore_whitespace": true, "strip_prefix": "svc-"}}],
				 "fallback_target_type": "EscalationPolicy", "fallback_target_id": "ep-fallback"}
			]}]`,
		},
		{
			name: "a second match key replaces the dynamic destination",
			edit: func(rules []map[string]interface{}) []map[string]interface{} {
				destination := rules[0]["destinations"].([]interface{})[0].(map[string]interface{})
				destination["match_keys"] = append(destination["match_keys"].([]interface{}), map[string]interface{}{"property_ref": "builtin:external_id", "source_kind": "payload", "source_ref": "$.region"})
				return rules
			},
			want: `[{"id": "rule-infra", "destinations": [
				{"id": "target-dynamic", "_destroy": true},
				{"target_type": "dynamic", "catalog_type": "Service", "catalog_id": null,
				 "match_keys": [
					{"property_ref": "builtin:name", "source_kind": "payload", "source_ref": "$.service", "normalizers": {"ignore_case": true, "ignore_whitespace": true, "strip_prefix": "svc-"}},
					{"property_ref": "builtin:external_id", "source_kind": "payload", "source_ref": "$.region", "normalizers": {"ignore_case": true, "ignore_whitespace": true}}
				 ],
				 "fallback_target_type": "EscalationPolicy", "fallback_target_id": "ep-fallback"}
			]}]`,
		},
		{
			name: "removing rule sources sets the rule back to every source",
			edit: func(rules []map[string]interface{}) []map[string]interface{} {
				delete(rules[0], "alerts_source_ids")
				return rules
			},
			want: `[{"id": "rule-infra", "alerts_source_ids": []}]`,
		},
		{
			name: "a rule switched to non-paging drops its destinations",
			edit: func(rules []map[string]interface{}) []map[string]interface{} {
				rules[1]["non_paging"] = true
				delete(rules[1], "destinations")
				return rules
			},
			want: `[{"id": "rule-payments", "non_paging": true, "destinations": [{"id": "target-ep", "_destroy": true}]}]`,
		},
		{
			name: "a swapped static destination is deleted and added",
			edit: func(rules []map[string]interface{}) []map[string]interface{} {
				rules[2]["destinations"] = []interface{}{map[string]interface{}{"target_type": "Group", "target_id": "group-platform"}}
				return rules
			},
			want: `[{"id": "rule-fallback", "destinations": [{"id": "target-group", "_destroy": true}, {"target_type": "Group", "target_id": "group-platform"}]}]`,
		},
		{
			name: "an added destination is sent alone, whatever its order in config",
			edit: func(rules []map[string]interface{}) []map[string]interface{} {
				rules[1]["destinations"] = []interface{}{
					map[string]interface{}{"target_type": "Service", "target_id": "service-payments"},
					map[string]interface{}{"target_type": "EscalationPolicy", "target_id": "ep-payments"},
				}
				return rules
			},
			want: `[{"id": "rule-payments", "destinations": [{"target_type": "Service", "target_id": "service-payments"}]}]`,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			desired := alertRouteTestDesired(t, tc.edit(alertRouteTestConfig()))
			assertAlertRouteJSON(t, alertRouteRuleChanges(desired, alertRouteTestLive(t), tc.positions), tc.want)
		})
	}
}

func TestAlertRouteRuleChangesCreatesRulesWithoutEmptySources(t *testing.T) {
	desired := alertRouteTestDesired(t, alertRouteTestConfig())
	changes := alertRouteRuleChanges(desired, []interface{}{}, map[int]int{1: 2, 2: 3})

	assertAlertRouteJSON(t, alertRouteTestNames(changes), `[
		{"name": "Infra", "position": null, "sources": true},
		{"name": "", "position": null, "sources": false},
		{"name": "Payments", "position": 2, "sources": false}
	]`)
}

func alertRouteTestNames(changes []interface{}) []interface{} {
	summary := []interface{}{}
	for _, change := range alertRouteMaps(changes) {
		_, sources := change["alerts_source_ids"]
		summary = append(summary, map[string]interface{}{"name": change["name"], "position": change["position"], "sources": sources})
	}
	return summary
}

func TestNextAlertRouteRuleMove(t *testing.T) {
	live := alertRouteTestLive(t)

	assertAlertRouteJSON(t, nextAlertRouteRuleMove(live, map[string]int{"Payments": 1, "Infra": 2}), `{"id": "rule-payments", "position": 1}`)
	assertAlertRouteJSON(t, nextAlertRouteRuleMove(live, map[string]int{"Infra": 1, "Payments": 2}), `null`)
	assertAlertRouteJSON(t, nextAlertRouteRuleMove(live, map[string]int{"Fallback": 1}), `null`)
}

func TestAlertRouteRulePositions(t *testing.T) {
	twoRules := alertRouteTestDesired(t, alertRouteTestConfig())
	threeRules := alertRouteTestDesired(t, []map[string]interface{}{{"name": "Alpha"}, {"name": "Beta"}, {"name": "Gamma"}})

	cases := []struct {
		name       string
		desired    []interface{}
		configured map[int]int
		want       string
	}{
		{name: "without positions the rules keep their config order", desired: twoRules, configured: map[int]int{}, want: `{"0": 1, "1": 2}`},
		{name: "configured positions decide the order", desired: twoRules, configured: map[int]int{0: 2, 1: 1}, want: `{"0": 2, "1": 1}`},
		{name: "gaps between configured positions close up", desired: twoRules, configured: map[int]int{0: 4, 1: 2}, want: `{"0": 2, "1": 1}`},
		{name: "a configured position wins a tie with config order", desired: twoRules, configured: map[int]int{1: 1}, want: `{"0": 2, "1": 1}`},
		{name: "a configured last position is kept ahead of rules without one", desired: threeRules, configured: map[int]int{0: 3}, want: `{"0": 3, "1": 1, "2": 2}`},
		{name: "a configured middle position is kept between rules without one", desired: threeRules, configured: map[int]int{0: 2}, want: `{"0": 2, "1": 1, "2": 3}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assertAlertRouteJSON(t, alertRouteRulePositions(tc.desired, tc.configured), tc.want)
		})
	}
}

func TestNextAlertRouteRuleMoveReachesTheTargetOrder(t *testing.T) {
	cases := []struct {
		name    string
		live    string
		targets map[string]int
		want    []string
	}{
		{name: "a rule created at the top moves back to the end", live: "New Alpha Beta *", targets: map[string]int{"Alpha": 1, "Beta": 2, "New": 3}, want: []string{"Alpha", "Beta", "New", "*"}},
		{name: "moving one rule down does not undo an earlier move", live: "Beta Other Alpha *", targets: map[string]int{"Other": 1, "Alpha": 2, "Beta": 3}, want: []string{"Other", "Alpha", "Beta", "*"}},
		{name: "a fallback rule left in the middle ends up last", live: "Alpha * Gamma Delta", targets: map[string]int{"Alpha": 1, "Gamma": 2, "Delta": 3}, want: []string{"Alpha", "Gamma", "Delta", "*"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			live := alertRouteTestOrderedRules(tc.live)
			for moves := 0; ; moves++ {
				if moves > 2*len(tc.targets) {
					t.Fatalf("no settled order after %d moves", moves)
				}
				move := nextAlertRouteRuleMove(alertRouteList(live), tc.targets)
				if move == nil {
					break
				}
				alertRouteTestMoveTo(live, move["id"], move["position"].(int))
			}
			assertAlertRouteJSON(t, alertRouteTestRuleOrder(live), alertRouteJSON(tc.want))
		})
	}
}

func alertRouteTestOrderedRules(names string) []map[string]interface{} {
	rules := []map[string]interface{}{}
	for i, name := range strings.Fields(names) {
		rules = append(rules, map[string]interface{}{"id": name, "name": name, "position": i + 1, "fallback_rule": name == "*"})
	}
	return rules
}

func alertRouteTestMoveTo(rules []map[string]interface{}, id interface{}, position int) {
	from := 0
	for _, rule := range rules {
		if rule["id"] == id {
			from = alertRouteInt(rule["position"])
		}
	}
	for _, rule := range rules {
		current := alertRouteInt(rule["position"])
		switch {
		case rule["id"] == id:
			rule["position"] = position
		case position < from && current >= position && current < from:
			rule["position"] = current + 1
		case position > from && current > from && current <= position:
			rule["position"] = current - 1
		}
	}
}

func alertRouteTestRuleOrder(rules []map[string]interface{}) []string {
	sorted := append([]map[string]interface{}{}, rules...)
	sort.Slice(sorted, func(a, b int) bool {
		return alertRouteInt(sorted[a]["position"]) < alertRouteInt(sorted[b]["position"])
	})
	names := []string{}
	for _, rule := range sorted {
		names = append(names, alertRouteString(rule["name"]))
	}
	return names
}

func TestAlertRouteRulePositionTargetsSkipTheFallbackRule(t *testing.T) {
	desired := alertRouteTestDesired(t, alertRouteTestConfig())

	assertAlertRouteJSON(t, alertRouteRulePositionTargets(desired, map[int]int{0: 2, 2: 3}), `{"Infra": 2}`)
}

func TestFlattenAlertRouteMatchKeysDefaultsNormalizers(t *testing.T) {
	matchKeys := []interface{}{map[string]interface{}{"property_ref": "builtin:name", "source_kind": "payload", "source_ref": "$.service"}}

	assertAlertRouteJSON(t, flattenAlertRouteMatchKeys(matchKeys), `[{
		"property_ref": "builtin:name", "source_kind": "payload", "source_ref": "$.service",
		"ignore_case": true, "ignore_whitespace": true, "strip_prefix": "", "strip_suffix": ""
	}]`)
}
