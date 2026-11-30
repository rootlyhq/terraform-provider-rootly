package provider

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/id"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/rootlyhq/terraform-provider-rootly/v5/client"
)

func resourceAlertGroupOrder() *schema.Resource {
	return &schema.Resource{
		Description: "Sets the order in which alert groups are evaluated. The listed alert groups are rearranged among the positions they already hold, so alert groups that are not listed, such as ones made in the UI, keep their place. " +
			"Alert grouping rule ordering must be enabled for the organization. Removing this resource leaves the current order unchanged.",
		CreateContext: resourceAlertGroupOrderCreate,
		ReadContext:   resourceAlertGroupOrderRead,
		UpdateContext: resourceAlertGroupOrderUpdate,
		DeleteContext: resourceAlertGroupOrderDelete,
		Importer: &schema.ResourceImporter{
			StateContext: resourceAlertGroupOrderImport,
		},
		Schema: map[string]*schema.Schema{
			"alert_group_ids": &schema.Schema{
				Type:     schema.TypeList,
				Required: true,
				MinItems: 1,
				Elem: &schema.Schema{
					Type: schema.TypeString,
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
	positions := make(map[string]int, len(alertGroupIds))
	existing := make([]string, 0, len(alertGroupIds))
	for _, alertGroupId := range alertGroupIds {
		item, err := c.GetAlertGroup(alertGroupId)
		if err != nil {
			if errors.Is(err, client.NewNotFoundError("")) {
				tflog.Warn(ctx, fmt.Sprintf("AlertGroup (%s) not found, removing it from the order", alertGroupId))
				continue
			}

			return diag.Errorf("Error reading alert_group %s: %s", alertGroupId, err.Error())
		}

		positions[alertGroupId] = item.Position
		existing = append(existing, alertGroupId)
	}

	if len(existing) == 0 && !d.IsNewResource() {
		tflog.Warn(ctx, fmt.Sprintf("None of the alert groups in AlertGroupOrder (%s) exist, removing from state", d.Id()))
		d.SetId("")
		return nil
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
	alertGroupIds := make([]string, 0)
	for _, alertGroupId := range strings.Split(d.Id(), ",") {
		if trimmed := strings.TrimSpace(alertGroupId); trimmed != "" {
			alertGroupIds = append(alertGroupIds, trimmed)
		}
	}
	if len(alertGroupIds) == 0 {
		return nil, fmt.Errorf("Import ID must be a comma-separated list of alert group IDs, got %q", d.Id())
	}

	if err := d.Set("alert_group_ids", alertGroupIds); err != nil {
		return nil, err
	}
	d.SetId(id.UniqueId())

	return []*schema.ResourceData{d}, nil
}

func applyAlertGroupOrder(d *schema.ResourceData, meta interface{}) error {
	c := meta.(*client.Client)

	if err := c.UpdateAlertGroupOrder(alertGroupOrderIds(d)); err != nil {
		return fmt.Errorf("Error setting alert group order: %w", err)
	}

	return nil
}

func alertGroupOrderIds(d *schema.ResourceData) []string {
	raw := d.Get("alert_group_ids").([]interface{})
	alertGroupIds := make([]string, 0, len(raw))
	for _, value := range raw {
		alertGroupIds = append(alertGroupIds, value.(string))
	}

	return alertGroupIds
}

// alertGroupIdsInEvaluationOrder sorts the IDs by position. Alert groups without a position (0) go last
// and keep their relative order, which only happens while rule ordering is off for the organization.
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
