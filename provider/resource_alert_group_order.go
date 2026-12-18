package provider

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/google/uuid"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/id"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	"github.com/rootlyhq/terraform-provider-rootly/v5/client"
)

func resourceAlertGroupOrder() *schema.Resource {
	return &schema.Resource{
		Description: "Sets the order in which alert groups are evaluated. Rootly puts the listed alert groups in the given order while moving as few alert groups as possible: the largest set of listed alert groups already in that order stays where it is, and each other one moves to just after the alert group before it in the list. If several sets are equally large, the one nearest the top stays. If the first listed alert group moves, it goes just before the earliest listed alert group that stays where it is. " +
			"Alert groups that are not listed, such as ones made in the UI, keep their place relative to the ones that stay. " +
			"Alert grouping rule ordering must be enabled for the organization. Removing this resource leaves the current order unchanged. " +
			"A reorder of the listed alert groups made in the Rootly UI shows as a change on the next plan, and the next apply puts them back in the configured order by the same rule, so alert groups that are not listed may end up somewhere else. Moving a listed alert group without changing the order of the listed ones shows no change. " +
			"List each alert group in only one `rootly_alert_group_order`; two resources that list the same alert group undo each other's order on every apply.",
		CreateContext: resourceAlertGroupOrderCreate,
		ReadContext:   resourceAlertGroupOrderRead,
		UpdateContext: resourceAlertGroupOrderUpdate,
		DeleteContext: resourceAlertGroupOrderDelete,
		CustomizeDiff: alertGroupOrderRejectDuplicateIds,
		Importer: &schema.ResourceImporter{
			StateContext: resourceAlertGroupOrderImport,
		},
		Schema: map[string]*schema.Schema{
			"alert_group_ids": &schema.Schema{
				Type:     schema.TypeList,
				Required: true,
				MinItems: 1,
				Elem: &schema.Schema{
					Type:             schema.TypeString,
					ValidateDiagFunc: validation.ToDiagFunc(validation.IsUUID),
				},
				Description: "IDs of the alert groups to order, in the order they should be evaluated. Each ID can be listed once.",
			},
		},
	}
}

func resourceAlertGroupOrderCreate(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	if err := applyAlertGroupOrder(d, meta); err != nil {
		return diag.FromErr(err)
	}

	d.SetId(id.UniqueId())
	tflog.Trace(ctx, fmt.Sprintf("created an alert_group_order resource: %s", d.Id()))

	return resourceAlertGroupOrderRead(ctx, d, meta)
}

func resourceAlertGroupOrderRead(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	c := meta.(*client.Client)
	tflog.Trace(ctx, fmt.Sprintf("Reading AlertGroupOrder: %s", d.Id()))

	alertGroupIds := alertGroupOrderIds(d)
	positions, missing, err := alertGroupPositions(c, alertGroupIds)
	if err != nil {
		return diag.FromErr(err)
	}
	for _, alertGroupId := range missing {
		tflog.Warn(ctx, fmt.Sprintf("AlertGroup (%s) not found, removing it from the order", alertGroupId))
	}

	if len(positions) == 0 && !d.IsNewResource() {
		tflog.Warn(ctx, fmt.Sprintf("None of the alert groups in AlertGroupOrder (%s) exist, removing from state", d.Id()))
		d.SetId("")
		return nil
	}

	existing := make([]string, 0, len(positions))
	for _, alertGroupId := range alertGroupIds {
		if _, ok := positions[alertGroupId]; ok {
			existing = append(existing, alertGroupId)
		}
	}

	if err := d.Set("alert_group_ids", alertGroupIdsInEvaluationOrder(existing, positions)); err != nil {
		return diag.FromErr(err)
	}

	return nil
}

func resourceAlertGroupOrderUpdate(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	tflog.Trace(ctx, fmt.Sprintf("Updating AlertGroupOrder: %s", d.Id()))

	if d.HasChange("alert_group_ids") {
		if err := applyAlertGroupOrder(d, meta); err != nil {
			// Without partial mode, SDKv2 saves the planned list to state when Update fails, so the next plan
			// would not show the order that was never applied. Partial mode keeps the prior state instead.
			d.Partial(true)
			return diag.FromErr(err)
		}
	}

	return resourceAlertGroupOrderRead(ctx, d, meta)
}

func resourceAlertGroupOrderDelete(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	tflog.Trace(ctx, fmt.Sprintf("Removing AlertGroupOrder from state, leaving the current order unchanged: %s", d.Id()))
	d.SetId("")

	return nil
}

func resourceAlertGroupOrderImport(ctx context.Context, d *schema.ResourceData, meta interface{}) ([]*schema.ResourceData, error) {
	alertGroupIds, err := parseAlertGroupOrderImportId(d.Id())
	if err != nil {
		return nil, err
	}

	c := meta.(*client.Client)
	_, missing, err := alertGroupPositions(c, alertGroupIds)
	if err != nil {
		return nil, err
	}
	if len(missing) > 0 {
		return nil, fmt.Errorf("Import ID lists alert groups that were not found in the organization: %s", strings.Join(missing, ", "))
	}

	if err := d.Set("alert_group_ids", alertGroupIds); err != nil {
		return nil, err
	}
	d.SetId(id.UniqueId())

	return []*schema.ResourceData{d}, nil
}

func parseAlertGroupOrderImportId(importId string) ([]string, error) {
	entries := strings.Split(importId, ",")
	alertGroupIds := make([]string, 0, len(entries))
	for _, entry := range entries {
		if trimmed := strings.TrimSpace(entry); trimmed != "" {
			alertGroupIds = append(alertGroupIds, trimmed)
		}
	}
	if len(alertGroupIds) == 0 {
		return nil, fmt.Errorf("Import ID must be a comma-separated list of alert group IDs, got %q", importId)
	}

	seen := make(map[string]int, len(entries))
	for i, entry := range entries {
		trimmed := strings.TrimSpace(entry)
		if trimmed == "" {
			return nil, fmt.Errorf("Import ID has an empty entry at position %d, got %q. Remove it, so alert group IDs are separated by single commas.", i+1, importId)
		}
		if _, err := uuid.Parse(trimmed); err != nil || len(trimmed) != 36 {
			return nil, fmt.Errorf("Import ID entry at position %d is not an alert group ID: %q. Alert group IDs are UUIDs.", i+1, trimmed)
		}
		key := strings.ToLower(trimmed)
		if first, ok := seen[key]; ok {
			return nil, fmt.Errorf("Import ID lists alert group %q more than once, at positions %d and %d. List each alert group once.", trimmed, first, i+1)
		}
		seen[key] = i + 1
	}

	return alertGroupIds, nil
}

// alertGroupOrderRejectDuplicateIds fails the plan when an ID is listed more than once. The API compares IDs
// case-insensitively. IDs that are unknown until apply, such as those of alert groups being created, are skipped.
func alertGroupOrderRejectDuplicateIds(ctx context.Context, d *schema.ResourceDiff, meta interface{}) error {
	config := d.GetRawConfig()
	if config.IsNull() || !config.IsKnown() {
		return nil
	}

	alertGroupIds := config.GetAttr("alert_group_ids")
	if alertGroupIds.IsNull() || !alertGroupIds.IsKnown() {
		return nil
	}

	seen := make(map[string]int)
	index := 0
	for it := alertGroupIds.ElementIterator(); it.Next(); index++ {
		_, value := it.Element()
		if value.IsNull() || !value.IsKnown() || !value.Type().Equals(cty.String) {
			continue
		}

		alertGroupId := strings.ToLower(value.AsString())
		if first, ok := seen[alertGroupId]; ok {
			return fmt.Errorf("alert_group_ids lists %s more than once, at index %d and %d. Each alert group can be listed once.", value.AsString(), first, index)
		}
		seen[alertGroupId] = index
	}

	return nil
}

func applyAlertGroupOrder(d *schema.ResourceData, meta interface{}) error {
	c := meta.(*client.Client)
	alertGroupIds := alertGroupOrderIds(d)

	err := c.UpdateAlertGroupOrder(alertGroupIds)
	if err == nil {
		return nil
	}
	if !errors.Is(err, client.NewNotFoundError("")) {
		return fmt.Errorf("Error setting alert group order: %w", err)
	}

	// The API answers 404 without saying which ID it could not find, so look them up.
	_, missing, lookupErr := alertGroupPositions(c, alertGroupIds)
	switch {
	case lookupErr != nil:
		return fmt.Errorf("Error setting alert group order: %w. Could not check which alert groups exist: %s", err, lookupErr)
	case len(missing) > 0:
		return fmt.Errorf("Error setting alert group order: these alert groups in alert_group_ids were not found in the organization: %s: %w", strings.Join(missing, ", "), err)
	default:
		return fmt.Errorf("Error setting alert group order: %w. Every listed alert group exists, so check that the API token is allowed to update alert groups.", err)
	}
}

// alertGroupPositions returns the position of each listed alert group that exists, keyed by the ID as listed,
// and the IDs of those that don't. Positions come from the alert group list. An ID the list did not include
// is checked with a GET, so an alert group missed while paging is not taken for deleted. Only a 404 marks
// an alert group as missing.
func alertGroupPositions(c *client.Client, alertGroupIds []string) (map[string]int, []string, error) {
	listed, err := c.ListAlertGroupPositions(alertGroupIds)
	if err != nil {
		return nil, nil, fmt.Errorf("Error reading alert group positions: %w", err)
	}

	positions := make(map[string]int, len(alertGroupIds))
	missing := make([]string, 0)
	for _, alertGroupId := range alertGroupIds {
		if position, ok := listed[strings.ToLower(alertGroupId)]; ok {
			positions[alertGroupId] = position
			continue
		}

		item, err := c.GetAlertGroup(alertGroupId)
		if err != nil {
			if errors.Is(err, client.NewNotFoundError("")) {
				missing = append(missing, alertGroupId)
				continue
			}

			return nil, nil, fmt.Errorf("Error reading alert_group %s: %w", alertGroupId, err)
		}
		positions[alertGroupId] = item.Position
	}

	return positions, missing, nil
}

func alertGroupOrderIds(d *schema.ResourceData) []string {
	raw := d.Get("alert_group_ids").([]interface{})
	alertGroupIds := make([]string, 0, len(raw))
	for _, value := range raw {
		alertGroupIds = append(alertGroupIds, value.(string))
	}

	return alertGroupIds
}

// alertGroupIdsInEvaluationOrder sorts the IDs by position. Alert groups without a position (0) go last and
// keep their relative order, as the API evaluates them after those with a position.
func alertGroupIdsInEvaluationOrder(alertGroupIds []string, positions map[string]int) []string {
	ordered := append([]string(nil), alertGroupIds...)
	sort.SliceStable(ordered, func(i, j int) bool {
		left, right := positions[ordered[i]], positions[ordered[j]]
		if left == 0 || right == 0 {
			return left != 0 && right == 0
		}
		return left < right
	})

	return ordered
}
