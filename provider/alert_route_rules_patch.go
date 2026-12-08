package provider

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

type alertRouteNewRule struct {
	rule        map[string]interface{}
	position    int
	hasPosition bool
}

func alertRouteRuleChanges(desired, live []interface{}, positions map[int]int) []interface{} {
	liveRules := alertRouteMaps(live)
	matched := map[int]bool{}
	changes := []interface{}{}
	var created []alertRouteNewRule

	for i, rule := range alertRouteMaps(desired) {
		j := alertRouteMatchingRule(rule, liveRules, matched)
		if j < 0 {
			position, hasPosition := positions[i]
			created = append(created, alertRouteNewRule{rule: rule, position: position, hasPosition: hasPosition && !alertRouteBool(rule["fallback_rule"])})
			continue
		}
		matched[j] = true
		if change := alertRouteRuleChange(rule, liveRules[j]); change != nil {
			changes = append(changes, change)
		}
	}

	destroyed := []interface{}{}
	for j, rule := range liveRules {
		if !matched[j] {
			destroyed = append(destroyed, alertRouteDestroy(rule))
		}
	}

	return append(append(destroyed, changes...), alertRouteCreatedRules(created)...)
}

func alertRouteMatchingRule(rule map[string]interface{}, liveRules []map[string]interface{}, matched map[int]bool) int {
	for j, liveRule := range liveRules {
		if !matched[j] && alertRouteRuleKey(liveRule) == alertRouteRuleKey(rule) {
			return j
		}
	}
	return -1
}

func alertRouteRuleKey(rule map[string]interface{}) string {
	if alertRouteBool(rule["fallback_rule"]) {
		return "fallback"
	}
	return "rule:" + alertRouteString(rule["name"])
}

func alertRouteCreatedRules(created []alertRouteNewRule) []interface{} {
	sort.SliceStable(created, func(a, b int) bool {
		if created[a].hasPosition != created[b].hasPosition {
			return !created[a].hasPosition
		}
		return created[a].position < created[b].position
	})
	rules := make([]interface{}, 0, len(created))
	for _, item := range created {
		rule := expandAlertRouteRule(item.rule)
		delete(rule, "position")
		if item.hasPosition {
			rule["position"] = item.position
		}
		rules = append(rules, rule)
	}
	return rules
}

func alertRouteRuleChange(desired, live map[string]interface{}) map[string]interface{} {
	change := map[string]interface{}{}
	if alertRouteBool(desired["non_paging"]) != alertRouteBool(live["non_paging"]) {
		change["non_paging"] = alertRouteBool(desired["non_paging"])
	}
	desiredSources := alertRouteSortedStrings(desired["alerts_source_ids"])
	if strings.Join(desiredSources, ",") != strings.Join(alertRouteSortedStrings(live["alerts_source_ids"]), ",") {
		change["alerts_source_ids"] = desiredSources
	}
	if destinations := alertRouteDestinationChanges(desired["destinations"], live["destinations"]); len(destinations) > 0 {
		change["destinations"] = destinations
	}
	if groups := alertRouteConditionGroupChanges(desired["condition_groups"], live["condition_groups"]); len(groups) > 0 {
		change["condition_groups"] = groups
	}
	if len(change) == 0 {
		return nil
	}
	change["id"] = live["id"]
	return change
}

func alertRouteDestinationChanges(desired, live interface{}) []interface{} {
	wanted := alertRouteMaps(desired)
	current := alertRouteMaps(live)
	pairs, added, removed := alertRoutePairByKey(wanted, current, alertRouteDestinationKey)

	changes := []interface{}{}
	for _, j := range removed {
		changes = append(changes, alertRouteDestroy(current[j]))
	}
	for _, pair := range pairs {
		if change := alertRouteFallbackChange(wanted[pair[0]], current[pair[1]]); change != nil {
			changes = append(changes, change)
		}
	}
	for _, i := range added {
		changes = append(changes, expandAlertRouteDestination(wanted[i]))
	}
	return changes
}

func alertRouteDestinationKey(destination map[string]interface{}) string {
	if destination["target_type"] != alertRouteDynamicTargetType {
		return fmt.Sprintf("%s:%s", alertRouteString(destination["target_type"]), alertRouteString(destination["target_id"]))
	}
	return alertRouteJSON(map[string]interface{}{
		"catalog_type": alertRouteString(destination["catalog_type"]),
		"catalog_id":   alertRouteString(destination["catalog_id"]),
		"match_keys":   flattenAlertRouteMatchKeys(destination["match_keys"]),
	})
}

func alertRouteFallbackChange(desired, live map[string]interface{}) map[string]interface{} {
	if desired["target_type"] != alertRouteDynamicTargetType {
		return nil
	}
	if alertRouteString(desired["fallback_target_type"]) == alertRouteString(live["fallback_target_type"]) &&
		alertRouteString(desired["fallback_target_id"]) == alertRouteString(live["fallback_target_id"]) {
		return nil
	}
	return map[string]interface{}{
		"id":                   live["id"],
		"fallback_target_type": alertRouteNilIfBlank(desired["fallback_target_type"]),
		"fallback_target_id":   alertRouteNilIfBlank(desired["fallback_target_id"]),
	}
}

func alertRouteConditionGroupChanges(desired, live interface{}) []interface{} {
	wanted := alertRouteMaps(desired)
	current := alertRouteMaps(live)
	pairs, added, removed := alertRoutePairByKey(wanted, current, alertRouteConditionGroupKey)
	pairs, added, removed = alertRoutePairInOrder(pairs, added, removed)

	changes := []interface{}{}
	for _, j := range removed {
		changes = append(changes, alertRouteDestroy(current[j]))
	}
	for _, pair := range pairs {
		if change := alertRouteConditionGroupChange(wanted[pair[0]], current[pair[1]]); change != nil {
			changes = append(changes, change)
		}
	}
	for _, i := range added {
		changes = append(changes, expandAlertRouteConditionGroup(wanted[i]))
	}
	return changes
}

func alertRouteConditionGroupChange(desired, live map[string]interface{}) map[string]interface{} {
	change := map[string]interface{}{}
	if position := alertRouteInt(desired["position"]); position != 0 && position != alertRouteInt(live["position"]) {
		change["position"] = position
	}
	if conditions := alertRouteConditionChanges(desired["conditions"], live["conditions"]); len(conditions) > 0 {
		change["conditions"] = conditions
	}
	if len(change) == 0 {
		return nil
	}
	change["id"] = live["id"]
	return change
}

func alertRouteConditionChanges(desired, live interface{}) []interface{} {
	wanted := alertRouteMaps(desired)
	current := alertRouteMaps(live)
	_, added, removed := alertRoutePairByKey(wanted, current, alertRouteConditionKey)
	replaced, added, removed := alertRoutePairInOrder(nil, added, removed)

	changes := []interface{}{}
	for _, j := range removed {
		changes = append(changes, alertRouteDestroy(current[j]))
	}
	for _, pair := range replaced {
		condition := expandAlertRouteCondition(wanted[pair[0]])
		condition["id"] = current[pair[1]]["id"]
		changes = append(changes, condition)
	}
	for _, i := range added {
		changes = append(changes, expandAlertRouteCondition(wanted[i]))
	}
	return changes
}

func alertRouteConditionGroupKey(group map[string]interface{}) string {
	keys := []string{}
	for _, condition := range alertRouteMaps(group["conditions"]) {
		keys = append(keys, alertRouteConditionKey(condition))
	}
	sort.Strings(keys)
	return strings.Join(keys, "\n")
}

func alertRouteConditionKey(condition map[string]interface{}) string {
	values := map[string]interface{}{}
	for _, field := range alertRouteConditionFields {
		values[field] = alertRouteString(condition[field])
	}
	values["property_field_values"] = alertRouteSortedStrings(condition["property_field_values"])
	values["alert_urgency_ids"] = alertRouteSortedStrings(condition["alert_urgency_ids"])
	return alertRouteJSON(values)
}

func alertRoutePairByKey(wanted, current []map[string]interface{}, key func(map[string]interface{}) string) ([][2]int, []int, []int) {
	used := map[int]bool{}
	var pairs [][2]int
	var added []int
	for i, item := range wanted {
		j := -1
		for k, candidate := range current {
			if !used[k] && key(candidate) == key(item) {
				j = k
				break
			}
		}
		if j < 0 {
			added = append(added, i)
			continue
		}
		used[j] = true
		pairs = append(pairs, [2]int{i, j})
	}
	var removed []int
	for j := range current {
		if !used[j] {
			removed = append(removed, j)
		}
	}
	return pairs, added, removed
}

func alertRoutePairInOrder(pairs [][2]int, added, removed []int) ([][2]int, []int, []int) {
	for len(added) > 0 && len(removed) > 0 {
		pairs = append(pairs, [2]int{added[0], removed[0]})
		added, removed = added[1:], removed[1:]
	}
	return pairs, added, removed
}

func alertRouteRulePositions(desired []interface{}, configured map[int]int) map[int]int {
	var explicit, unpositioned []int
	for i, rule := range alertRouteMaps(desired) {
		if alertRouteBool(rule["fallback_rule"]) {
			continue
		}
		if _, ok := configured[i]; ok {
			explicit = append(explicit, i)
		} else {
			unpositioned = append(unpositioned, i)
		}
	}
	sort.SliceStable(explicit, func(a, b int) bool { return configured[explicit[a]] < configured[explicit[b]] })
	positions := make(map[int]int, len(explicit)+len(unpositioned))
	for slot := 1; len(explicit)+len(unpositioned) > 0; slot++ {
		if len(explicit) > 0 && (configured[explicit[0]] <= slot || len(unpositioned) == 0) {
			positions[explicit[0]] = slot
			explicit = explicit[1:]
			continue
		}
		positions[unpositioned[0]] = slot
		unpositioned = unpositioned[1:]
	}
	return positions
}

func alertRouteRulePositionTargets(desired []interface{}, positions map[int]int) map[string]int {
	targets := map[string]int{}
	for i, rule := range alertRouteMaps(desired) {
		position, ok := positions[i]
		if ok && !alertRouteBool(rule["fallback_rule"]) {
			targets[alertRouteString(rule["name"])] = position
		}
	}
	return targets
}

func nextAlertRouteRuleMove(live []interface{}, targets map[string]int) map[string]interface{} {
	names := make([]string, 0, len(targets))
	for name := range targets {
		names = append(names, name)
	}
	sort.Slice(names, func(a, b int) bool {
		if targets[names[a]] != targets[names[b]] {
			return targets[names[a]] < targets[names[b]]
		}
		return names[a] < names[b]
	})

	liveRules := alertRouteMaps(live)
	for _, name := range names {
		for _, rule := range liveRules {
			if alertRouteRuleKey(rule) == "rule:"+name && alertRouteInt(rule["position"]) != targets[name] {
				return map[string]interface{}{"id": rule["id"], "position": targets[name]}
			}
		}
	}
	return nil
}

func alertRouteDestroy(item map[string]interface{}) map[string]interface{} {
	return map[string]interface{}{"id": item["id"], "_destroy": true}
}

func alertRouteMaps(value interface{}) []map[string]interface{} {
	items := alertRouteList(value)
	maps := make([]map[string]interface{}, 0, len(items))
	for _, item := range items {
		if m, ok := item.(map[string]interface{}); ok {
			maps = append(maps, m)
		}
	}
	return maps
}

func alertRouteList(value interface{}) []interface{} {
	switch items := value.(type) {
	case []interface{}:
		return items
	case []map[string]interface{}:
		list := make([]interface{}, 0, len(items))
		for _, item := range items {
			list = append(list, item)
		}
		return list
	default:
		return []interface{}{}
	}
}

func alertRouteSortedStrings(value interface{}) []string {
	values := []string{}
	for _, item := range alertRouteList(value) {
		values = append(values, alertRouteString(item))
	}
	sort.Strings(values)
	return values
}

func alertRouteString(value interface{}) string {
	if value == nil {
		return ""
	}
	if s, ok := value.(string); ok {
		return s
	}
	return fmt.Sprint(value)
}

func alertRouteNilIfBlank(value interface{}) interface{} {
	if alertRouteString(value) == "" {
		return nil
	}
	return value
}

func alertRouteBool(value interface{}) bool {
	b, _ := value.(bool)
	return b
}

func alertRouteInt(value interface{}) int {
	switch n := value.(type) {
	case int:
		return n
	case float64:
		return int(n)
	default:
		return 0
	}
}

func alertRouteJSON(value interface{}) string {
	encoded, _ := json.Marshal(value)
	return string(encoded)
}
