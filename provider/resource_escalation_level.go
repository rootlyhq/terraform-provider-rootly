// Hand-maintained: escalation_level is excluded from codegen (see tools/generate.js) because
// client.EscalationLevel.Delay and Position are nullable *int. Codegen emits plain ints for integer
// attributes, which cannot express "leave delay untouched on this update" separately from
// "set delay to 0".

package provider

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	"github.com/rootlyhq/terraform-provider-rootly/v5/client"
	rootlygo "github.com/rootlyhq/terraform-provider-rootly/v5/schema"
	"github.com/rootlyhq/terraform-provider-rootly/v5/tools"
)

func resourceEscalationLevel() *schema.Resource {
	return &schema.Resource{
		CreateContext: resourceEscalationLevelCreate,
		ReadContext:   resourceEscalationLevelRead,
		UpdateContext: resourceEscalationLevelUpdate,
		DeleteContext: resourceEscalationLevelDelete,
		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},
		Schema: map[string]*schema.Schema{

			"escalation_policy_id": &schema.Schema{
				Type:        schema.TypeString,
				Computed:    false,
				Required:    true,
				Optional:    false,
				Sensitive:   false,
				ForceNew:    true,
				WriteOnly:   false,
				Description: "The ID of the escalation policy",
			},

			"escalation_policy_path_id": &schema.Schema{
				Type:        schema.TypeString,
				Computed:    true,
				Required:    false,
				Optional:    true,
				Sensitive:   false,
				ForceNew:    false,
				WriteOnly:   false,
				Description: "The ID of the dynamic escalation policy path the level will belong to. If nothing is specified it will add the level to your default path.",
			},

			"paging_strategy_configuration_strategy": &schema.Schema{
				Type:         schema.TypeString,
				Default:      "default",
				Required:     false,
				Optional:     true,
				Sensitive:    false,
				ForceNew:     false,
				WriteOnly:    false,
				Description:  "Value must be one of `default`, `random`, `cycle`, `alert`.",
				ValidateFunc: validation.StringInSlice([]string{"default", "random", "cycle", "alert"}, false),
			},

			"paging_strategy_configuration_schedule_strategy": &schema.Schema{
				Type:         schema.TypeString,
				Default:      "on_call_only",
				Required:     false,
				Optional:     true,
				Sensitive:    false,
				ForceNew:     false,
				WriteOnly:    false,
				Description:  "Value must be one of `on_call_only`, `everyone`.",
				ValidateFunc: validation.StringInSlice([]string{"on_call_only", "everyone"}, false),
			},

			"paging_strategy_configuration_repeats": &schema.Schema{
				Type:        schema.TypeInt,
				Computed:    true,
				Required:    false,
				Optional:    true,
				Sensitive:   false,
				ForceNew:    false,
				WriteOnly:   false,
				Description: "Number of times to rotate through the roster (cycle-based round robin).",
			},

			"paging_strategy_configuration_repeats_mode": &schema.Schema{
				Type:         schema.TypeString,
				Computed:     true,
				Required:     false,
				Optional:     true,
				Sensitive:    false,
				ForceNew:     false,
				WriteOnly:    false,
				Description:  "Controls how repeats are interpreted: 'users' pages exactly N users, 'all' pages everyone once.. Value must be one of `users`, `all`.",
				ValidateFunc: validation.StringInSlice([]string{"users", "all"}, false),
			},

			"paging_strategy_configuration_rotation_scope": &schema.Schema{
				Type:         schema.TypeString,
				Computed:     true,
				Required:     false,
				Optional:     true,
				Sensitive:    false,
				ForceNew:     false,
				WriteOnly:    false,
				Description:  "Scope of rotation ordering: active rotation members only, or entire schedule.. Value must be one of `active_rotation`, `entire_schedule`.",
				ValidateFunc: validation.StringInSlice([]string{"active_rotation", "entire_schedule"}, false),
			},

			"paging_strategy_configuration_page_users_count": &schema.Schema{
				Type:        schema.TypeInt,
				Computed:    true,
				Required:    false,
				Optional:    true,
				Sensitive:   false,
				ForceNew:    false,
				WriteOnly:   false,
				Description: "Number of users to page at a time (cycle-based round robin).",
			},

			"delay": &schema.Schema{
				Type:        schema.TypeInt,
				Computed:    true,
				Required:    false,
				Optional:    true,
				Sensitive:   false,
				ForceNew:    false,
				WriteOnly:   false,
				Description: "Delay before notifying targets in the next Escalation Level.",
			},

			"position": &schema.Schema{
				Type:        schema.TypeInt,
				Computed:    true,
				Required:    false,
				Optional:    true,
				Sensitive:   false,
				ForceNew:    false,
				WriteOnly:   false,
				Description: "Position of the escalation policy level",
			},

			"notification_target_params": &schema.Schema{
				Type:             schema.TypeList,
				Computed:         false,
				Required:         true,
				Optional:         false,
				Sensitive:        false,
				ForceNew:         false,
				WriteOnly:        false,
				Description:      "Escalation level's notification targets",
				DiffSuppressFunc: tools.EqualIgnoringOrder,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{

						"id": &schema.Schema{
							Type:        schema.TypeString,
							Computed:    true,
							Required:    false,
							Optional:    true,
							Sensitive:   false,
							ForceNew:    false,
							WriteOnly:   false,
							Description: "The ID of notification target",
						},

						"type": &schema.Schema{
							Type:         schema.TypeString,
							Default:      "team",
							Required:     false,
							Optional:     true,
							Sensitive:    false,
							ForceNew:     false,
							WriteOnly:    false,
							Description:  "The type of the notification target. Value must be one of `team`, `user`, `schedule`, `slack_channel`, `microsoft_teams_channel`, `service`, `ai_sre`. For `ai_sre`, set `id` to the AI SRE provider (e.g. `rootly`) to start an AI SRE investigation when this level is reached; the level must also have at least one other target. AI SRE is only available to organizations that have the feature enabled; contact your Customer Success Manager if you are interested.",
							ValidateFunc: validation.StringInSlice([]string{"team", "user", "schedule", "slack_channel", "microsoft_teams_channel", "service", "ai_sre"}, false),
						},

						"team_members": &schema.Schema{
							Type:         schema.TypeString,
							Computed:     true,
							Required:     false,
							Optional:     true,
							Sensitive:    false,
							ForceNew:     false,
							WriteOnly:    false,
							Description:  "For targets with type=team, controls whether to notify admins, all team members, or escalate to team EP.. Value must be one of `all`, `admins`, `escalate`.",
							ValidateFunc: validation.StringInSlice([]string{"all", "admins", "escalate"}, false),
						},
					},
				},
			},
		},
	}
}

func resourceEscalationLevelCreate(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	c := meta.(*client.Client)

	tflog.Trace(ctx, fmt.Sprintf("Creating EscalationLevel"))

	s := &client.EscalationLevel{}

	if value, ok := d.GetOkExists("escalation_policy_id"); ok {
		s.EscalationPolicyId = value.(string)
	}
	if value, ok := d.GetOkExists("escalation_policy_path_id"); ok {
		s.EscalationPolicyPathId = value.(string)
	}
	if value, ok := d.GetOkExists("paging_strategy_configuration_strategy"); ok {
		s.PagingStrategyConfigurationStrategy = value.(string)
	}
	if value, ok := d.GetOkExists("paging_strategy_configuration_schedule_strategy"); ok {
		s.PagingStrategyConfigurationScheduleStrategy = value.(string)
	}
	if value, ok := d.GetOkExists("paging_strategy_configuration_repeats"); ok {
		s.PagingStrategyConfigurationRepeats = value.(int)
	}
	if value, ok := d.GetOkExists("paging_strategy_configuration_repeats_mode"); ok {
		s.PagingStrategyConfigurationRepeatsMode = value.(string)
	}
	if value, ok := d.GetOkExists("paging_strategy_configuration_rotation_scope"); ok {
		s.PagingStrategyConfigurationRotationScope = value.(string)
	}
	if value, ok := d.GetOkExists("paging_strategy_configuration_page_users_count"); ok {
		s.PagingStrategyConfigurationPageUsersCount = value.(int)
	}
	// delay is sent unconditionally on create. GetOkExists cannot tell an explicit
	// `delay = 0` apart from an omitted one, and prior to Delay becoming a *int the absent
	// omitempty tag meant create always serialized delay regardless — so sending it always
	// preserves existing create behaviour (see TER-182 / #351) while still allowing update
	// to omit the attribute when the caller never touched it.
	s.Delay = tools.Int(d.Get("delay").(int))
	if value, ok := d.GetOkExists("position"); ok {
		s.Position = tools.Int(value.(int))
	}
	if value, ok := d.GetOkExists("notification_target_params"); ok {
		s.NotificationTargetParams = value.([]interface{})
	}

	res, err := c.CreateEscalationLevel(s)
	if err != nil {
		return diag.Errorf("Error creating escalation_level: %s", err.Error())
	}

	d.SetId(res.ID)
	tflog.Trace(ctx, fmt.Sprintf("created a escalation_level resource: %s", d.Id()))

	return append(resourceEscalationLevelRead(ctx, d, meta), warnDuplicateEscalationLevelPosition(c, d)...)
}

// warnDuplicateEscalationLevelPosition returns a warning when another level on the same path
// has this level's position. The API accepts duplicates, but they fire in parallel.
// shortcut: SDKv2 CustomizeDiff cannot emit warnings, so this runs at apply time, not plan time.
func warnDuplicateEscalationLevelPosition(c *client.Client, d *schema.ResourceData) diag.Diagnostics {
	policyID, pathID, position := d.Get("escalation_policy_id").(string), d.Get("escalation_policy_path_id").(string), d.Get("position").(int)
	if d.Id() == "" || policyID == "" || pathID == "" {
		return nil
	}
	pageSize := 100
	items, err := c.ListEscalationLevels(policyID, &rootlygo.ListEscalationLevelsParams{PageSize: &pageSize})
	if err != nil {
		// Best-effort check; never fail the apply over it.
		return nil
	}
	var others []string
	for _, item := range items {
		l, ok := item.(*client.EscalationLevel)
		if ok && l.ID != d.Id() && l.EscalationPolicyPathId == pathID && l.Position != nil && *l.Position == position {
			others = append(others, l.ID)
		}
	}
	if len(others) == 0 {
		return nil
	}
	return diag.Diagnostics{{
		Severity: diag.Warning,
		Summary:  fmt.Sprintf("Multiple rootly_escalation_level resources at position %d on path %q", position, pathID),
		Detail: fmt.Sprintf("Level %s shares position %d with level(s) %s. Rootly's API accepts this today, but the levels all fire in parallel, which is usually not intended. To notify multiple targets at the same escalation step, use multiple notification_target_params blocks on a single level resource instead.",
			d.Id(), position, strings.Join(others, ", ")),
	}}
}

func resourceEscalationLevelRead(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	c := meta.(*client.Client)
	tflog.Trace(ctx, fmt.Sprintf("Reading EscalationLevel: %s", d.Id()))

	item, err := c.GetEscalationLevel(d.Id())
	if err != nil {
		// In the case of a NotFoundError, it means the resource may have been removed upstream
		// We just remove it from the state.
		if errors.Is(err, client.NewNotFoundError("")) && !d.IsNewResource() {
			tflog.Warn(ctx, fmt.Sprintf("EscalationLevel (%s) not found, removing from state", d.Id()))
			d.SetId("")
			return nil
		}

		return diag.Errorf("Error reading escalation_level: %s", d.Id())
	}

	d.Set("escalation_policy_id", item.EscalationPolicyId)
	d.Set("escalation_policy_path_id", item.EscalationPolicyPathId)
	d.Set("paging_strategy_configuration_strategy", item.PagingStrategyConfigurationStrategy)
	d.Set("paging_strategy_configuration_schedule_strategy", item.PagingStrategyConfigurationScheduleStrategy)
	d.Set("paging_strategy_configuration_repeats", item.PagingStrategyConfigurationRepeats)
	d.Set("paging_strategy_configuration_repeats_mode", item.PagingStrategyConfigurationRepeatsMode)
	d.Set("paging_strategy_configuration_rotation_scope", item.PagingStrategyConfigurationRotationScope)
	d.Set("paging_strategy_configuration_page_users_count", item.PagingStrategyConfigurationPageUsersCount)
	d.Set("delay", item.Delay)
	d.Set("position", item.Position)

	if item.NotificationTargetParams != nil {
		processed_items_notification_target_params := make([]map[string]interface{}, 0)

		for _, c := range item.NotificationTargetParams {
			if rawItem, ok := c.(map[string]interface{}); ok {
				// Create a new map with only the fields defined in the schema
				processed_item_notification_target_params := map[string]interface{}{
					"id":           rawItem["id"],
					"type":         rawItem["type"],
					"team_members": rawItem["team_members"],
				}
				processed_items_notification_target_params = append(processed_items_notification_target_params, processed_item_notification_target_params)
			}
		}

		d.Set("notification_target_params", processed_items_notification_target_params)
	} else {
		d.Set("notification_target_params", nil)
	}

	return nil
}

func resourceEscalationLevelUpdate(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	c := meta.(*client.Client)
	tflog.Trace(ctx, fmt.Sprintf("Updating EscalationLevel: %s", d.Id()))

	s := &client.EscalationLevel{}

	if d.HasChange("escalation_policy_id") {
		s.EscalationPolicyId = d.Get("escalation_policy_id").(string)
	}
	if d.HasChange("escalation_policy_path_id") {
		s.EscalationPolicyPathId = d.Get("escalation_policy_path_id").(string)
	}
	if d.HasChange("paging_strategy_configuration_strategy") {
		s.PagingStrategyConfigurationStrategy = d.Get("paging_strategy_configuration_strategy").(string)
	}
	if d.HasChange("paging_strategy_configuration_schedule_strategy") {
		s.PagingStrategyConfigurationScheduleStrategy = d.Get("paging_strategy_configuration_schedule_strategy").(string)
	}
	if d.HasChange("paging_strategy_configuration_repeats") {
		s.PagingStrategyConfigurationRepeats = d.Get("paging_strategy_configuration_repeats").(int)
	}
	if d.HasChange("paging_strategy_configuration_repeats_mode") {
		s.PagingStrategyConfigurationRepeatsMode = d.Get("paging_strategy_configuration_repeats_mode").(string)
	}
	if d.HasChange("paging_strategy_configuration_rotation_scope") {
		s.PagingStrategyConfigurationRotationScope = d.Get("paging_strategy_configuration_rotation_scope").(string)
	}
	if d.HasChange("paging_strategy_configuration_page_users_count") {
		s.PagingStrategyConfigurationPageUsersCount = d.Get("paging_strategy_configuration_page_users_count").(int)
	}
	// Only send delay when the caller actually changed it. Leaving s.Delay nil omits the
	// attribute, so an update that only touches other fields can no longer reset delay
	// server-side.
	if d.HasChange("delay") {
		s.Delay = tools.Int(d.Get("delay").(int))
	}
	if d.HasChange("position") {
		s.Position = tools.Int(d.Get("position").(int))
	}

	if d.HasChange("notification_target_params") {
		if value, ok := d.GetOk("notification_target_params"); value != nil && ok {
			s.NotificationTargetParams = value.([]interface{})
		} else {
			s.NotificationTargetParams = []interface{}{}
		}
	}

	_, err := c.UpdateEscalationLevel(d.Id(), s)
	if err != nil {
		return diag.Errorf("Error updating escalation_level: %s", err.Error())
	}

	return append(resourceEscalationLevelRead(ctx, d, meta), warnDuplicateEscalationLevelPosition(c, d)...)
}

func resourceEscalationLevelDelete(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	c := meta.(*client.Client)
	tflog.Trace(ctx, fmt.Sprintf("Deleting EscalationLevel: %s", d.Id()))

	err := c.DeleteEscalationLevel(d.Id())
	if err != nil {
		// In the case of a NotFoundError, it means the resource may have been removed upstream.
		// We just remove it from the state.
		if errors.Is(err, client.NewNotFoundError("")) && !d.IsNewResource() {
			tflog.Warn(ctx, fmt.Sprintf("EscalationLevel (%s) not found, removing from state", d.Id()))
			d.SetId("")
			return nil
		}
		return diag.Errorf("Error deleting escalation_level: %s", err.Error())
	}

	d.SetId("")

	return nil
}
