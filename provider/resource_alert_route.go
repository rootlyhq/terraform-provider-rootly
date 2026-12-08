package provider

import (
	"context"
	"errors"
	"fmt"

	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	"github.com/rootlyhq/terraform-provider-rootly/v5/client"
	"github.com/rootlyhq/terraform-provider-rootly/v5/internal/polling"
	"github.com/rootlyhq/terraform-provider-rootly/v5/tools"
)

func resourceAlertRoute() *schema.Resource {
	return &schema.Resource{
		CreateContext: resourceAlertRouteCreate,
		ReadContext:   resourceAlertRouteRead,
		UpdateContext: resourceAlertRouteUpdate,
		DeleteContext: resourceAlertRouteDelete,
		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},
		ValidateRawResourceConfigFuncs: []schema.ValidateRawResourceConfigFunc{
			func(ctx context.Context, req schema.ValidateResourceConfigFuncRequest, resp *schema.ValidateResourceConfigFuncResponse) {
				rawRules := req.RawConfig.GetAttr("rules")
				if !rawRules.IsKnown() || rawRules.IsNull() {
					return
				}

				rulesCty := rawRules.AsValueSlice()
				for i, ruleCty := range rulesCty {
					fallbackRuleCty := ruleCty.GetAttr("fallback_rule")
					conditionGroupsCty := ruleCty.GetAttr("condition_groups")
					if !fallbackRuleCty.IsKnown() || !conditionGroupsCty.IsKnown() {
						return
					}
					isFallbackRule := !fallbackRuleCty.IsNull() && fallbackRuleCty.True()
					hasConditionGroups := !conditionGroupsCty.IsNull() && conditionGroupsCty.LengthInt() > 0
					if !isFallbackRule && !hasConditionGroups {
						resp.Diagnostics = append(resp.Diagnostics, diag.Diagnostic{
							Severity: diag.Error,
							Summary:  "Invalid alert routing rule",
							Detail:   "Either `fallback_rule` or `condition_groups` must be specified",
							AttributePath: cty.Path{
								cty.GetAttrStep{Name: "name"},
								cty.IndexStep{Key: cty.NumberIntVal(int64(i))},
							},
						})
					} else if isFallbackRule && hasConditionGroups {
						resp.Diagnostics = append(resp.Diagnostics, diag.Diagnostic{
							Severity: diag.Error,
							Summary:  "Invalid alert routing rule",
							Detail:   "`fallback_rule` and `condition_groups` cannot be specified at the same time",
							AttributePath: cty.Path{
								cty.GetAttrStep{Name: "name"},
								cty.IndexStep{Key: cty.NumberIntVal(int64(i))},
							},
						})
					}
				}
			},
			validateAlertRouteDestinationFields,
		},
		Schema: map[string]*schema.Schema{

			"name": &schema.Schema{
				Type:        schema.TypeString,
				Computed:    false,
				Required:    true,
				Optional:    false,
				Sensitive:   false,
				ForceNew:    false,
				WriteOnly:   false,
				Description: "The name of the alert route",
			},

			"enabled": &schema.Schema{
				Type:      schema.TypeBool,
				Default:   true,
				Optional:  true,
				Sensitive: false,
				ForceNew:  false,
				WriteOnly: false,
			},

			"alerts_source_ids": &schema.Schema{
				Type: schema.TypeList,
				Elem: &schema.Schema{
					Type: schema.TypeString,
				},
				DiffSuppressFunc: tools.EqualIgnoringOrder,
				Computed:         false,
				Required:         true,
				Optional:         false,
				Sensitive:        false,
				ForceNew:         false,
				WriteOnly:        false,
				Description:      "",
			},

			"owning_team_ids": &schema.Schema{
				Type: schema.TypeList,
				Elem: &schema.Schema{
					Type: schema.TypeString,
				},
				DiffSuppressFunc: tools.EqualIgnoringOrder,
				Computed:         false,
				Required:         false,
				Optional:         true,
				Sensitive:        false,
				ForceNew:         false,
				WriteOnly:        false,
				Description:      "",
			},

			"rules": &schema.Schema{
				Type:             schema.TypeList,
				Computed:         false,
				Required:         false,
				Optional:         true,
				Sensitive:        false,
				ForceNew:         false,
				WriteOnly:        false,
				Description:      "",
				DiffSuppressFunc: tools.EqualIgnoringOrder,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{

						"name": &schema.Schema{
							Type:        schema.TypeString,
							Computed:    true,
							Required:    false,
							Optional:    true,
							Sensitive:   false,
							ForceNew:    false,
							WriteOnly:   false,
							Description: "The name of the alert routing rule",
						},

						"position": &schema.Schema{
							Type:        schema.TypeInt,
							Computed:    true,
							Required:    false,
							Optional:    true,
							Sensitive:   false,
							ForceNew:    false,
							WriteOnly:   false,
							Description: "The position of the alert routing rule for ordering evaluation",
						},

						"fallback_rule": &schema.Schema{
							Type:        schema.TypeBool,
							Computed:    false,
							Required:    false,
							Optional:    true,
							Default:     false,
							Sensitive:   false,
							ForceNew:    false,
							WriteOnly:   false,
							Description: "Whether this is a fallback rule. Must be `true` if `condition_groups` is not specified.",
						},

						"non_paging": &schema.Schema{
							Type:        schema.TypeBool,
							Optional:    true,
							Default:     false,
							Description: "Whether alerts matching this rule are left unpaged. A non-paging rule takes no destinations. Only available when dynamic alert routing is enabled for the organization.",
						},

						"alerts_source_ids": &schema.Schema{
							Type: schema.TypeList,
							Elem: &schema.Schema{
								Type: schema.TypeString,
							},
							Optional:         true,
							DiffSuppressFunc: tools.EqualIgnoringOrder,
							Description:      "The alert sources this rule applies to. Each must be one of the route's `alerts_source_ids`. Leave empty to apply the rule to every source on the route. Can't be set on the fallback rule. Only available when dynamic alert routing is enabled for the organization.",
						},

						"destinations": &schema.Schema{
							Type:             schema.TypeList,
							Computed:         false,
							Required:         false,
							Optional:         true,
							Sensitive:        false,
							ForceNew:         false,
							WriteOnly:        false,
							Description:      "",
							DiffSuppressFunc: tools.EqualIgnoringOrderOfList("destinations"),
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{

									"target_type": &schema.Schema{
										Type:         schema.TypeString,
										Default:      "Service",
										Required:     false,
										Optional:     true,
										Sensitive:    false,
										ForceNew:     false,
										WriteOnly:    false,
										Description:  "The type of the target. `CatalogEntity` pages the escalation policy of a custom catalog entity. `dynamic` pages the escalation policy of the catalog entity matched from the alert and takes `catalog_type`, `catalog_id` and `match_keys` instead of `target_id`. `CatalogEntity` and `dynamic` are only available when dynamic alert routing is enabled for the organization. Value must be one of `Service`, `Group`, `Functionality`, `EscalationPolicy`, `CatalogEntity`, `dynamic`.",
										ValidateFunc: validation.StringInSlice([]string{"Service", "Group", "Functionality", "EscalationPolicy", "CatalogEntity", alertRouteDynamicTargetType}, false),
									},

									"target_id": &schema.Schema{
										Type:        schema.TypeString,
										Computed:    false,
										Required:    false,
										Optional:    true,
										Sensitive:   false,
										ForceNew:    false,
										WriteOnly:   false,
										Description: "The ID of the target. Required for every `target_type` except `dynamic`.",
									},

									"catalog_type": &schema.Schema{
										Type:         schema.TypeString,
										Optional:     true,
										Description:  "Dynamic destinations only. The catalog the matched entity belongs to: `CatalogEntity` for a custom catalog. Value must be one of `Service`, `Group`, `Functionality`, `CatalogEntity`.",
										ValidateFunc: validation.StringInSlice([]string{"Service", "Group", "Functionality", "CatalogEntity"}, false),
									},

									"catalog_id": &schema.Schema{
										Type:        schema.TypeString,
										Optional:    true,
										Description: "Dynamic destinations only. The custom catalog's ID when `catalog_type` is `CatalogEntity`.",
									},

									"match_keys": &schema.Schema{
										Type:        schema.TypeList,
										Optional:    true,
										MaxItems:    2,
										Description: "Dynamic destinations only. How an alert value is matched to a catalog entity property. A second match key narrows the match to entities that match both. A second match key is only available when dynamic alert routing is enabled for the organization.",
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"property_ref": &schema.Schema{
													Type:        schema.TypeString,
													Required:    true,
													Description: "The catalog property to match: `builtin:<name>` (for example `builtin:name` or `builtin:external_id`) or the ID of a text catalog field.",
												},

												"source_kind": &schema.Schema{
													Type:         schema.TypeString,
													Required:     true,
													Description:  "Where the alert value comes from. Value must be one of `payload`, `attribute`, `alert_field`.",
													ValidateFunc: validation.StringInSlice([]string{"payload", "attribute", "alert_field"}, false),
												},

												"source_ref": &schema.Schema{
													Type:        schema.TypeString,
													Required:    true,
													Description: "A JSONPath into the payload for `payload`, an alert attribute name for `attribute`, or an alert field ID for `alert_field`.",
												},

												"ignore_case": &schema.Schema{
													Type:        schema.TypeBool,
													Optional:    true,
													Default:     true,
													Description: "Whether letter case is ignored when matching. Turning it off is only available when dynamic alert routing is enabled for the organization.",
												},

												"ignore_whitespace": &schema.Schema{
													Type:        schema.TypeBool,
													Optional:    true,
													Default:     true,
													Description: "Whether surrounding whitespace is ignored when matching. Turning it off is only available when dynamic alert routing is enabled for the organization.",
												},

												"strip_prefix": &schema.Schema{
													Type:        schema.TypeString,
													Optional:    true,
													Description: "Text removed from the start of the alert value before matching. Only available when dynamic alert routing is enabled for the organization.",
												},

												"strip_suffix": &schema.Schema{
													Type:        schema.TypeString,
													Optional:    true,
													Description: "Text removed from the end of the alert value before matching. Only available when dynamic alert routing is enabled for the organization.",
												},
											},
										},
									},

									"fallback_target_type": &schema.Schema{
										Type:         schema.TypeString,
										Optional:     true,
										Description:  "Dynamic destinations only. The type of the destination paged when no catalog entity matches, more than one matches, or the lookup fails. Set together with `fallback_target_id`. Only available when dynamic alert routing is enabled for the organization. Value must be one of `Service`, `Group`, `Functionality`, `EscalationPolicy`, `CatalogEntity`.",
										ValidateFunc: validation.StringInSlice(alertRouteFallbackTargetTypes, false),
									},

									"fallback_target_id": &schema.Schema{
										Type:        schema.TypeString,
										Optional:    true,
										Description: "Dynamic destinations only. The ID of the fallback destination. Set together with `fallback_target_type`.",
									},
								},
							},
						},

						"condition_groups": &schema.Schema{
							Type:             schema.TypeList,
							Computed:         false,
							Required:         false,
							Optional:         true,
							Sensitive:        false,
							ForceNew:         false,
							WriteOnly:        false,
							Description:      "Must be specified if `fallback_rule` is `false`.",
							DiffSuppressFunc: tools.EqualIgnoringOrder,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{

									"position": &schema.Schema{
										Type:        schema.TypeInt,
										Computed:    true,
										Required:    false,
										Optional:    true,
										Sensitive:   false,
										ForceNew:    false,
										WriteOnly:   false,
										Description: "The position of the condition group",
									},

									"conditions": &schema.Schema{
										Type:             schema.TypeList,
										Computed:         false,
										Required:         false,
										Optional:         true,
										Sensitive:        false,
										ForceNew:         false,
										WriteOnly:        false,
										Description:      "",
										DiffSuppressFunc: tools.EqualIgnoringOrder,
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{

												"property_field_condition_type": &schema.Schema{
													Type:         schema.TypeString,
													Default:      "is_one_of",
													Required:     false,
													Optional:     true,
													Sensitive:    false,
													ForceNew:     false,
													WriteOnly:    false,
													Description:  "Value must be one of `is_one_of`, `is_not_one_of`, `contains`, `does_not_contain`, `starts_with`, `ends_with`, `matches_regex`, `is_empty`.",
													ValidateFunc: validation.StringInSlice([]string{"is_one_of", "is_not_one_of", "contains", "does_not_contain", "starts_with", "ends_with", "matches_regex", "is_empty"}, false),
												},

												"property_field_name": &schema.Schema{
													Type:        schema.TypeString,
													Computed:    false,
													Required:    false,
													Optional:    true,
													Sensitive:   false,
													ForceNew:    false,
													WriteOnly:   false,
													Description: "The name of the property field",
												},

												"property_field_type": &schema.Schema{
													Type:         schema.TypeString,
													Default:      "attribute",
													Required:     false,
													Optional:     true,
													Sensitive:    false,
													ForceNew:     false,
													WriteOnly:    false,
													Description:  "Value must be one of `attribute`, `payload`, `alert_field`.",
													ValidateFunc: validation.StringInSlice([]string{"attribute", "payload", "alert_field"}, false),
												},

												"property_field_value": &schema.Schema{
													Type:        schema.TypeString,
													Computed:    false,
													Required:    false,
													Optional:    true,
													Sensitive:   false,
													ForceNew:    false,
													WriteOnly:   false,
													Description: "The value of the property field",
												},

												"property_field_values": &schema.Schema{
													Type: schema.TypeList,
													Elem: &schema.Schema{
														Type: schema.TypeString,
													},
													DiffSuppressFunc: tools.EqualIgnoringOrder,
													Computed:         false,
													Required:         false,
													Optional:         true,
													Sensitive:        false,
													ForceNew:         false,
													WriteOnly:        false,
													Description:      "",
												},

												"alert_urgency_ids": &schema.Schema{
													Type: schema.TypeList,
													Elem: &schema.Schema{
														Type: schema.TypeString,
													},
													DiffSuppressFunc: tools.EqualIgnoringOrder,
													Computed:         false,
													Required:         false,
													Optional:         true,
													Sensitive:        false,
													ForceNew:         false,
													WriteOnly:        false,
													Description:      "The Alert Urgency IDs to check in the condition",
												},

												"conditionable_type": &schema.Schema{
													Type:         schema.TypeString,
													Computed:     false,
													Required:     false,
													Optional:     true,
													Sensitive:    false,
													ForceNew:     false,
													WriteOnly:    false,
													Description:  "The type of the conditionable. Value must be one of `AlertField`.",
													ValidateFunc: validation.StringInSlice([]string{"AlertField"}, false),
												},

												"conditionable_id": &schema.Schema{
													Type:        schema.TypeString,
													Computed:    false,
													Required:    false,
													Optional:    true,
													Sensitive:   false,
													ForceNew:    false,
													WriteOnly:   false,
													Description: "The ID of the conditionable",
												},
											},
										},
									},
								},
							},
						},
					},
				},
			},
		},
	}
}

func resourceAlertRouteCreate(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	c := meta.(*client.Client)

	tflog.Trace(ctx, fmt.Sprintf("Creating AlertRoute"))

	s := &client.AlertRoute{}

	if value, ok := d.GetOkExists("name"); ok {
		s.Name = value.(string)
	}
	if value, ok := d.GetOkExists("enabled"); ok {
		s.Enabled = tools.Bool(value.(bool))
	}
	if value, ok := d.GetOkExists("alerts_source_ids"); ok {
		s.AlertsSourceIds = value.([]interface{})
	}
	if value, ok := d.GetOkExists("owning_team_ids"); ok {
		s.OwningTeamIds = value.([]interface{})
	}
	if value, ok := d.GetOkExists("rules"); ok {
		s.Rules = expandAlertRouteRules(value.([]interface{}))
	}

	if rules := d.Get("rules").([]interface{}); len(rules) > 0 {
		s.RequestId = polling.GenerateRequestId()
	}

	res, err := c.CreateAlertRoute(s)
	if err != nil {
		return diag.Errorf("Error creating alert_route: %s", err.Error())
	}

	d.SetId(res.ID)
	tflog.Trace(ctx, fmt.Sprintf("created a alert_route resource: %s", d.Id()))

	if err := waitForAlertRouteRules(ctx, c, d.Id(), s.RequestId); err != nil {
		return diag.Errorf("Error waiting for alert route rules to be created: %s", err.Error())
	}

	return resourceAlertRouteRead(ctx, d, meta)
}

func resourceAlertRouteRead(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	c := meta.(*client.Client)
	tflog.Trace(ctx, fmt.Sprintf("Reading AlertRoute: %s", d.Id()))

	item, err := c.GetAlertRoute(d.Id())
	if err != nil {
		// In the case of a NotFoundError, it means the resource may have been removed upstream
		// We just remove it from the state.
		if errors.Is(err, client.NewNotFoundError("")) && !d.IsNewResource() {
			tflog.Warn(ctx, fmt.Sprintf("AlertRoute (%s) not found, removing from state", d.Id()))
			d.SetId("")
			return nil
		}

		return diag.Errorf("Error reading alert_route: %s", d.Id())
	}

	d.Set("name", item.Name)
	d.Set("enabled", item.Enabled)
	d.Set("alerts_source_ids", item.AlertsSourceIds)
	d.Set("owning_team_ids", item.OwningTeamIds)

	if item.Rules != nil {
		d.Set("rules", flattenAlertRouteRules(item.Rules))
	} else {
		d.Set("rules", nil)
	}

	return nil
}

func resourceAlertRouteUpdate(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	c := meta.(*client.Client)
	tflog.Trace(ctx, fmt.Sprintf("Updating AlertRoute: %s", d.Id()))

	s := &client.AlertRoute{}

	if d.HasChange("name") {
		s.Name = d.Get("name").(string)
	}
	if d.HasChange("enabled") {
		s.Enabled = tools.Bool(d.Get("enabled").(bool))
	}

	if d.HasChange("alerts_source_ids") {
		if value, ok := d.GetOk("alerts_source_ids"); value != nil && ok {
			s.AlertsSourceIds = value.([]interface{})
		} else {
			s.AlertsSourceIds = []interface{}{}
		}
	}

	if d.HasChange("owning_team_ids") {
		if value, ok := d.GetOk("owning_team_ids"); value != nil && ok {
			s.OwningTeamIds = value.([]interface{})
		} else {
			s.OwningTeamIds = []interface{}{}
		}
	}

	positions := alertRouteRulePositions(d.Get("rules").([]interface{}), alertRouteConfiguredRulePositions(d))
	if d.HasChange("rules") {
		live, err := c.GetAlertRouteWithNestedIds(d.Id())
		if err != nil {
			return diag.Errorf("Error reading alert_route rules: %s", err.Error())
		}
		s.Rules = alertRouteRuleChanges(d.Get("rules").([]interface{}), live.Rules, positions)
		if len(s.Rules) > 0 {
			s.RequestId = polling.GenerateRequestId()
			tflog.Debug(ctx, fmt.Sprintf("Including request_id %s for asynchronous rule update", s.RequestId))
		}
	}

	if err := patchAlertRoute(ctx, c, d.Id(), s); err != nil {
		return diag.Errorf("Error updating alert_route: %s", err.Error())
	}

	if d.HasChange("rules") {
		targets := alertRouteRulePositionTargets(d.Get("rules").([]interface{}), positions)
		if err := alignAlertRouteRulePositions(ctx, c, d.Id(), targets); err != nil {
			return diag.Errorf("Error ordering alert route rules: %s", err.Error())
		}
	}

	return resourceAlertRouteRead(ctx, d, meta)
}

func resourceAlertRouteDelete(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	c := meta.(*client.Client)
	tflog.Trace(ctx, fmt.Sprintf("Deleting AlertRoute: %s", d.Id()))

	err := c.DeleteAlertRoute(d.Id())
	if err != nil {
		// In the case of a NotFoundError, it means the resource may have been removed upstream.
		// We just remove it from the state.
		if errors.Is(err, client.NewNotFoundError("")) && !d.IsNewResource() {
			tflog.Warn(ctx, fmt.Sprintf("AlertRoute (%s) not found, removing from state", d.Id()))
			d.SetId("")
			return nil
		}
		return diag.Errorf("Error deleting alert_route: %s", err.Error())
	}

	d.SetId("")

	return nil
}

func patchAlertRoute(ctx context.Context, c *client.Client, id string, s *client.AlertRoute) error {
	if _, err := c.PatchAlertRoute(id, s); err != nil {
		return err
	}
	return waitForAlertRouteRules(ctx, c, id, s.RequestId)
}

func waitForAlertRouteRules(ctx context.Context, c *client.Client, id, requestID string) error {
	if requestID == "" {
		return nil
	}

	tflog.Debug(ctx, fmt.Sprintf("Waiting for asynchronous rule changes on alert route %s with request_id %s", id, requestID))

	checkStatusFunc := func(alertRouteID, requestID string) (*polling.AsyncRuleCreationStatus, error) {
		clientStatus, err := c.GetAsyncRuleCreationStatus(alertRouteID, requestID)
		if err != nil {
			return nil, err
		}
		return &polling.AsyncRuleCreationStatus{
			Status: clientStatus.Status,
			Error:  clientStatus.Error,
		}, nil
	}

	return polling.WaitForAsyncRuleCreation(ctx, id, requestID, checkStatusFunc)
}

func alignAlertRouteRulePositions(ctx context.Context, c *client.Client, id string, targets map[string]int) error {
	for moves := 0; ; moves++ {
		route, err := c.GetAlertRoute(id)
		if err != nil {
			return err
		}
		move := nextAlertRouteRuleMove(route.Rules, targets)
		if move == nil {
			return nil
		}
		if moves > 2*len(targets) {
			return fmt.Errorf("rules did not reach their configured order after %d moves", moves)
		}
		s := &client.AlertRoute{Rules: []interface{}{move}, RequestId: polling.GenerateRequestId()}
		if err := patchAlertRoute(ctx, c, id, s); err != nil {
			return err
		}
	}
}

func alertRouteConfiguredRulePositions(d *schema.ResourceData) map[int]int {
	positions := map[int]int{}
	rules := d.GetRawConfig().GetAttr("rules")
	if !rules.IsKnown() || rules.IsNull() {
		return positions
	}
	for i, rule := range rules.AsValueSlice() {
		position := rule.GetAttr("position")
		if !position.IsKnown() || position.IsNull() {
			continue
		}
		value, _ := position.AsBigFloat().Int64()
		positions[i] = int(value)
	}
	return positions
}

const alertRouteDynamicTargetType = "dynamic"

var alertRouteFallbackTargetTypes = []string{"Service", "Group", "Functionality", "EscalationPolicy", "CatalogEntity"}

func validateAlertRouteDestinationFields(ctx context.Context, req schema.ValidateResourceConfigFuncRequest, resp *schema.ValidateResourceConfigFuncResponse) {
	rawRules := req.RawConfig.GetAttr("rules")
	if !rawRules.IsKnown() || rawRules.IsNull() {
		return
	}

	for i, ruleCty := range rawRules.AsValueSlice() {
		destinationsCty := ruleCty.GetAttr("destinations")
		if !destinationsCty.IsKnown() || destinationsCty.IsNull() {
			continue
		}
		for j, destinationCty := range destinationsCty.AsValueSlice() {
			detail := alertRouteDestinationFieldsError(destinationCty)
			if detail == "" {
				continue
			}
			resp.Diagnostics = append(resp.Diagnostics, diag.Diagnostic{
				Severity: diag.Error,
				Summary:  "Invalid alert routing rule destination",
				Detail:   detail,
				AttributePath: cty.Path{
					cty.GetAttrStep{Name: "rules"},
					cty.IndexStep{Key: cty.NumberIntVal(int64(i))},
					cty.GetAttrStep{Name: "destinations"},
					cty.IndexStep{Key: cty.NumberIntVal(int64(j))},
				},
			})
		}
	}
}

func alertRouteDestinationFieldsError(destinationCty cty.Value) string {
	targetTypeCty := destinationCty.GetAttr("target_type")
	if !targetTypeCty.IsKnown() {
		return ""
	}

	fallbackTypeSet := alertRouteDestinationFieldIsSet(destinationCty.GetAttr("fallback_target_type"))
	fallbackIDSet := alertRouteDestinationFieldIsSet(destinationCty.GetAttr("fallback_target_id"))

	if !targetTypeCty.IsNull() && targetTypeCty.AsString() == alertRouteDynamicTargetType {
		if alertRouteDestinationFieldIsSet(destinationCty.GetAttr("target_id")) {
			return "`target_id` can't be set on a `dynamic` destination"
		}
		if fallbackTypeSet != fallbackIDSet {
			return "`fallback_target_type` and `fallback_target_id` must be set together"
		}
		return ""
	}

	for _, field := range []string{"catalog_type", "catalog_id", "match_keys"} {
		if alertRouteDestinationFieldIsSet(destinationCty.GetAttr(field)) {
			return "`catalog_type`, `catalog_id` and `match_keys` can only be set on a `dynamic` destination"
		}
	}
	if fallbackTypeSet || fallbackIDSet {
		return "`fallback_target_type` and `fallback_target_id` can only be set on a `dynamic` destination"
	}
	return ""
}

func alertRouteDestinationFieldIsSet(value cty.Value) bool {
	switch {
	case value.IsNull():
		return false
	case !value.IsKnown():
		return value.Type().IsPrimitiveType()
	case value.Type().IsListType():
		return value.LengthInt() > 0
	default:
		return true
	}
}

// alertRouteConditionNullableFields are optional condition attributes that are
// sent as null when blank, so removing them from config clears them server-side.
var alertRouteConditionNullableFields = []string{
	"property_field_name",
	"property_field_value",
	"conditionable_type",
	"conditionable_id",
}

var alertRouteConditionFields = []string{
	"property_field_condition_type",
	"property_field_name",
	"property_field_type",
	"property_field_value",
	"property_field_values",
	"alert_urgency_ids",
	"conditionable_type",
	"conditionable_id",
}

func expandAlertRouteRules(rules []interface{}) []interface{} {
	expanded := make([]interface{}, 0, len(rules))
	for _, rule := range alertRouteMaps(rules) {
		expanded = append(expanded, expandAlertRouteRule(rule))
	}
	return expanded
}

func expandAlertRouteRule(rule map[string]interface{}) map[string]interface{} {
	expanded := map[string]interface{}{
		"name":             rule["name"],
		"position":         rule["position"],
		"fallback_rule":    rule["fallback_rule"],
		"non_paging":       rule["non_paging"],
		"destinations":     expandAlertRouteDestinations(rule["destinations"]),
		"condition_groups": expandAlertRouteConditionGroups(rule["condition_groups"]),
	}
	if sources := alertRouteSortedStrings(rule["alerts_source_ids"]); len(sources) > 0 {
		expanded["alerts_source_ids"] = sources
	}
	return expanded
}

func expandAlertRouteConditionGroups(groups interface{}) []interface{} {
	items := alertRouteMaps(groups)
	expanded := make([]interface{}, 0, len(items))
	for _, group := range items {
		expanded = append(expanded, expandAlertRouteConditionGroup(group))
	}
	return expanded
}

func expandAlertRouteConditionGroup(group map[string]interface{}) map[string]interface{} {
	items := alertRouteMaps(group["conditions"])
	conditions := make([]interface{}, 0, len(items))
	for _, condition := range items {
		conditions = append(conditions, expandAlertRouteCondition(condition))
	}
	return map[string]interface{}{
		"position":   group["position"],
		"conditions": conditions,
	}
}

func expandAlertRouteCondition(condition map[string]interface{}) map[string]interface{} {
	expanded := map[string]interface{}{}
	for _, field := range alertRouteConditionFields {
		expanded[field] = condition[field]
	}
	for _, field := range alertRouteConditionNullableFields {
		expanded[field] = alertRouteNilIfBlank(condition[field])
	}
	return expanded
}

func expandAlertRouteDestinations(destinations interface{}) []interface{} {
	items := alertRouteMaps(destinations)
	expanded := make([]interface{}, 0, len(items))
	for _, destination := range items {
		expanded = append(expanded, expandAlertRouteDestination(destination))
	}
	return expanded
}

func expandAlertRouteDestination(destination map[string]interface{}) map[string]interface{} {
	if destination["target_type"] != alertRouteDynamicTargetType {
		return map[string]interface{}{
			"target_type": destination["target_type"],
			"target_id":   destination["target_id"],
		}
	}
	return map[string]interface{}{
		"target_type":          alertRouteDynamicTargetType,
		"catalog_type":         destination["catalog_type"],
		"catalog_id":           alertRouteNilIfBlank(destination["catalog_id"]),
		"match_keys":           expandAlertRouteMatchKeys(destination["match_keys"]),
		"fallback_target_type": alertRouteNilIfBlank(destination["fallback_target_type"]),
		"fallback_target_id":   alertRouteNilIfBlank(destination["fallback_target_id"]),
	}
}

func expandAlertRouteMatchKeys(matchKeys interface{}) []interface{} {
	items := alertRouteMaps(matchKeys)
	expanded := make([]interface{}, 0, len(items))
	for _, matchKey := range items {
		values := alertRouteMatchKeyValues(matchKey)
		normalizers := map[string]interface{}{
			"ignore_case":       values["ignore_case"],
			"ignore_whitespace": values["ignore_whitespace"],
		}
		for _, affix := range []string{"strip_prefix", "strip_suffix"} {
			if values[affix] != "" {
				normalizers[affix] = values[affix]
			}
		}
		expanded = append(expanded, map[string]interface{}{
			"property_ref": values["property_ref"],
			"source_kind":  values["source_kind"],
			"source_ref":   values["source_ref"],
			"normalizers":  normalizers,
		})
	}
	return expanded
}

func flattenAlertRouteRules(rules []interface{}) []map[string]interface{} {
	items := alertRouteMaps(rules)
	flattened := make([]map[string]interface{}, 0, len(items))
	for _, rule := range items {
		flattened = append(flattened, map[string]interface{}{
			"name":              rule["name"],
			"position":          rule["position"],
			"fallback_rule":     rule["fallback_rule"],
			"non_paging":        rule["non_paging"],
			"alerts_source_ids": alertRouteList(rule["alerts_source_ids"]),
			"destinations":      flattenAlertRouteDestinations(rule["destinations"]),
			"condition_groups":  rule["condition_groups"],
		})
	}
	return flattened
}

func flattenAlertRouteDestinations(destinations interface{}) []interface{} {
	items := alertRouteMaps(destinations)
	flattened := make([]interface{}, 0, len(items))
	for _, destination := range items {
		flattened = append(flattened, map[string]interface{}{
			"target_type":          destination["target_type"],
			"target_id":            destination["target_id"],
			"catalog_type":         destination["catalog_type"],
			"catalog_id":           destination["catalog_id"],
			"match_keys":           flattenAlertRouteMatchKeys(destination["match_keys"]),
			"fallback_target_type": destination["fallback_target_type"],
			"fallback_target_id":   destination["fallback_target_id"],
		})
	}
	return flattened
}

func flattenAlertRouteMatchKeys(matchKeys interface{}) []interface{} {
	items := alertRouteMaps(matchKeys)
	flattened := make([]interface{}, 0, len(items))
	for _, matchKey := range items {
		flattened = append(flattened, alertRouteMatchKeyValues(matchKey))
	}
	return flattened
}

func alertRouteMatchKeyValues(matchKey map[string]interface{}) map[string]interface{} {
	normalizers, nested := matchKey["normalizers"].(map[string]interface{})
	if !nested {
		normalizers = matchKey
	}
	return map[string]interface{}{
		"property_ref":      alertRouteString(matchKey["property_ref"]),
		"source_kind":       alertRouteString(matchKey["source_kind"]),
		"source_ref":        alertRouteString(matchKey["source_ref"]),
		"ignore_case":       normalizers["ignore_case"] != false,
		"ignore_whitespace": normalizers["ignore_whitespace"] != false,
		"strip_prefix":      alertRouteString(normalizers["strip_prefix"]),
		"strip_suffix":      alertRouteString(normalizers["strip_suffix"]),
	}
}
