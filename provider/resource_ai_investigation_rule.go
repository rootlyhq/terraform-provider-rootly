package provider

import (
	"context"
	"errors"
	"fmt"

	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	"github.com/rootlyhq/terraform-provider-rootly/v5/client"
)

func resourceAiInvestigationRule() *schema.Resource {
	return &schema.Resource{
		Description:   "Manages an AI SRE investigation rule: which alerts or incidents AI SRE investigates, and how. Requires a personal or organization API key (team API keys get a 404) and AI SRE enabled for the team.",
		CreateContext: resourceAiInvestigationRuleCreate,
		ReadContext:   resourceAiInvestigationRuleRead,
		UpdateContext: resourceAiInvestigationRuleUpdate,
		DeleteContext: resourceAiInvestigationRuleDelete,
		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},
		Schema: map[string]*schema.Schema{
			"name": {
				Type:         schema.TypeString,
				Required:     true,
				ValidateFunc: validation.StringIsNotWhiteSpace,
				Description:  "The rule name.",
			},
			"resource_type": {
				Type:         schema.TypeString,
				Required:     true,
				ValidateFunc: validation.StringInSlice([]string{"alert", "incident"}, false),
				Description:  "What the rule matches. Value must be one of `alert`, `incident`.",
			},
			"status": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validation.StringInSlice([]string{"manual", "auto_run", "paused"}, false),
				Description:  "Value must be one of `manual`, `auto_run`, `paused`. Defaults to `manual`.",
			},
			"instruction": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Extra instruction AI SRE follows when this rule matches.",
			},
			"cooldown_seconds": {
				Type:         schema.TypeInt,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validation.IntAtLeast(0),
				Description:  "Minimum seconds between auto-run investigations for this rule. Defaults to 0.",
			},
			"position": {
				Type:         schema.TypeInt,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validation.IntAtLeast(1),
				Description:  "Evaluation order; the first matching rule wins. Creating or deleting other rules can shift it, so leave it unset unless order matters.",
			},
			"conditions": {
				Type:        schema.TypeSet,
				Optional:    true,
				Description: "All conditions must match. Leave empty to match every alert or incident of `resource_type`.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"field": {
							Type:        schema.TypeString,
							Required:    true,
							Description: "Alert: `summary`, `description`, `urgency`, `source`, `status`, `group_status`, `payload` or `alert_field:<UUID>`. Incident: `severity`, `services`, `groups`, `incident_types`.",
						},
						"key": {
							Type:        schema.TypeString,
							Optional:    true,
							Description: "JSON path into the payload, when `field` is `payload`.",
						},
						"operator": {
							Type:         schema.TypeString,
							Required:     true,
							ValidateFunc: validation.StringInSlice([]string{"is_one_of", "contains_one_of", "is_not_one_of"}, false),
							Description:  "Value must be one of `is_one_of`, `contains_one_of`, `is_not_one_of`.",
						},
						"values": {
							Type:        schema.TypeList,
							Required:    true,
							Elem:        &schema.Schema{Type: schema.TypeString},
							Description: "Values to compare against.",
						},
					},
				},
			},
		},
	}
}

func aiInvestigationRuleFromResourceData(d *schema.ResourceData) *client.AiInvestigationRule {
	rule := &client.AiInvestigationRule{
		Name:         d.Get("name").(string),
		ResourceType: d.Get("resource_type").(string),
		Status:       d.Get("status").(string),
		Conditions:   []client.AiInvestigationRuleCondition{},
	}
	if value := d.Get("instruction").(string); value != "" {
		rule.Instruction = &value
	}
	cooldown := d.Get("cooldown_seconds").(int)
	rule.CooldownSeconds = &cooldown
	if position := d.Get("position").(int); position > 0 && d.HasChange("position") {
		rule.Position = &position
	}
	for _, raw := range d.Get("conditions").(*schema.Set).List() {
		row := raw.(map[string]interface{})
		condition := client.AiInvestigationRuleCondition{
			Field:    row["field"].(string),
			Operator: row["operator"].(string),
			Values:   []string{},
		}
		if key := row["key"].(string); key != "" {
			condition.Key = &key
		}
		for _, value := range row["values"].([]interface{}) {
			condition.Values = append(condition.Values, value.(string))
		}
		rule.Conditions = append(rule.Conditions, condition)
	}
	return rule
}

func resourceAiInvestigationRuleCreate(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	c := meta.(*client.Client)
	tflog.Trace(ctx, "Creating AiInvestigationRule")

	rule, err := c.CreateAiInvestigationRule(aiInvestigationRuleFromResourceData(d))
	if err != nil {
		return diag.Errorf("Error creating ai_investigation_rule: %s", err.Error())
	}

	d.SetId(rule.ID)
	return resourceAiInvestigationRuleRead(ctx, d, meta)
}

func resourceAiInvestigationRuleRead(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	c := meta.(*client.Client)
	tflog.Trace(ctx, fmt.Sprintf("Reading AiInvestigationRule: %s", d.Id()))

	rule, err := c.GetAiInvestigationRule(d.Id())
	if err != nil {
		if errors.Is(err, client.NewNotFoundError("")) && !d.IsNewResource() {
			tflog.Warn(ctx, fmt.Sprintf("AiInvestigationRule (%s) not found, removing from state", d.Id()))
			d.SetId("")
			return nil
		}
		return diag.Errorf("Error reading ai_investigation_rule %s: %s", d.Id(), err.Error())
	}

	conditions := make([]interface{}, 0, len(rule.Conditions))
	for _, condition := range rule.Conditions {
		key := ""
		if condition.Key != nil {
			key = *condition.Key
		}
		values := make([]interface{}, 0, len(condition.Values))
		for _, value := range condition.Values {
			values = append(values, value)
		}
		conditions = append(conditions, map[string]interface{}{
			"field":    condition.Field,
			"key":      key,
			"operator": condition.Operator,
			"values":   values,
		})
	}

	instruction := ""
	if rule.Instruction != nil {
		instruction = *rule.Instruction
	}
	cooldown := 0
	if rule.CooldownSeconds != nil {
		cooldown = *rule.CooldownSeconds
	}
	position := 0
	if rule.Position != nil {
		position = *rule.Position
	}

	d.Set("name", rule.Name)
	d.Set("resource_type", rule.ResourceType)
	d.Set("status", rule.Status)
	d.Set("instruction", instruction)
	d.Set("cooldown_seconds", cooldown)
	d.Set("position", position)
	if err := d.Set("conditions", conditions); err != nil {
		return diag.Errorf("Error setting conditions: %s", err.Error())
	}
	return nil
}

func resourceAiInvestigationRuleUpdate(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	c := meta.(*client.Client)
	tflog.Trace(ctx, fmt.Sprintf("Updating AiInvestigationRule: %s", d.Id()))

	if _, err := c.UpdateAiInvestigationRule(d.Id(), aiInvestigationRuleFromResourceData(d)); err != nil {
		return diag.Errorf("Error updating ai_investigation_rule %s: %s", d.Id(), err.Error())
	}
	return resourceAiInvestigationRuleRead(ctx, d, meta)
}

func resourceAiInvestigationRuleDelete(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	c := meta.(*client.Client)
	tflog.Trace(ctx, fmt.Sprintf("Deleting AiInvestigationRule: %s", d.Id()))

	if err := c.DeleteAiInvestigationRule(d.Id()); err != nil && !errors.Is(err, client.NewNotFoundError("")) {
		return diag.Errorf("Error deleting ai_investigation_rule %s: %s", d.Id(), err.Error())
	}
	d.SetId("")
	return nil
}
