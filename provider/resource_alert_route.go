package provider

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	"github.com/rootlyhq/terraform-provider-rootly/v5/client"
	"github.com/rootlyhq/terraform-provider-rootly/v5/internal/diffsuppressfunc"
	"github.com/rootlyhq/terraform-provider-rootly/v5/internal/polling"
	"github.com/rootlyhq/terraform-provider-rootly/v5/tools"
)

// suppressFallbackRuleDiff ignores diffs on the server-owned name of the fallback rule.
func suppressFallbackRuleDiff(k, old, new string, d *schema.ResourceData) bool {
	fallback, _ := d.Get(k[:strings.LastIndex(k, ".")] + ".fallback_rule").(bool)
	return fallback
}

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
					}
					if isFallbackRule {
						for _, attr := range []string{"name", "position"} {
							if v := ruleCty.GetAttr(attr); v.IsKnown() && !v.IsNull() {
								resp.Diagnostics = append(resp.Diagnostics, diag.Diagnostic{
									Severity: diag.Warning,
									Summary:  fmt.Sprintf("`%s` is ignored on the fallback rule", attr),
									Detail:   fmt.Sprintf("The server owns the `%s` of the fallback rule, so the configured value is ignored.", attr),
									AttributePath: cty.Path{
										cty.GetAttrStep{Name: "rules"},
										cty.IndexStep{Key: cty.NumberIntVal(int64(i))},
										cty.GetAttrStep{Name: attr},
									},
								})
							}
						}
					}
					if isFallbackRule && hasConditionGroups {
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
			validateAlertRouteRulePositions,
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
							Type:             schema.TypeString,
							Computed:         true,
							Required:         false,
							Optional:         true,
							Sensitive:        false,
							ForceNew:         false,
							WriteOnly:        false,
							Description:      "The name of the alert routing rule. Ignored on the fallback rule, which the server names itself.",
							DiffSuppressFunc: suppressFallbackRuleDiff,
						},

						"id": &schema.Schema{
							Type:        schema.TypeString,
							Computed:    true,
							Description: "The ID of the alert routing rule",
						},

						"position": &schema.Schema{
							Type:       schema.TypeInt,
							Computed:   true,
							Required:   false,
							Optional:   true,
							Sensitive:  false,
							ForceNew:   false,
							WriteOnly:  false,
							Deprecated: "Rules are evaluated in the order of the `rules` blocks, with the fallback rule last. Remove this attribute.",
							// The provider derives position from block order, so a configured value never applies.
							DiffSuppressFunc: diffsuppressfunc.Skip,
							Description:      "The 1-based position of the alert routing rule in evaluation order, derived from the order of the `rules` blocks",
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
													Description: "Whether whitespace is ignored when matching. Turning it off is only available when dynamic alert routing is enabled for the organization.",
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

	var requestID string
	if rules := d.Get("rules").([]interface{}); len(rules) > 0 {
		requestID = polling.GenerateRequestId()
		s.RequestId = requestID
	}

	res, err := c.CreateAlertRoute(s)
	if err != nil {
		return diag.Errorf("Error creating alert_route: %s", err.Error())
	}

	d.SetId(res.ID)
	tflog.Trace(ctx, fmt.Sprintf("created a alert_route resource: %s", d.Id()))

	if requestID != "" {
		tflog.Debug(ctx, fmt.Sprintf("Waiting for asynchronous rule creation to complete for alert route %s with request_id %s", d.Id(), requestID))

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

		err = polling.WaitForAsyncRuleCreation(ctx, d.Id(), requestID, checkStatusFunc)
		if err != nil {
			return diag.Errorf("Error waiting for alert route rules to be created: %s", err.Error())
		}

		tflog.Debug(ctx, fmt.Sprintf("Alert route rules creation completed for %s", d.Id()))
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
		processed_items_rules := make([]map[string]interface{}, 0)

		for _, c := range item.Rules {
			if rawItem, ok := c.(map[string]interface{}); ok {
				// Create a new map with only the fields defined in the schema
				processed_item_rules := map[string]interface{}{
					"id":                rawItem["id"],
					"name":              rawItem["name"],
					"position":          rawItem["position"],
					"fallback_rule":     rawItem["fallback_rule"],
					"non_paging":        rawItem["non_paging"],
					"alerts_source_ids": alertRouteList(rawItem["alerts_source_ids"]),
					"destinations":      flattenAlertRouteDestinations(rawItem["destinations"]),
					"condition_groups":  rawItem["condition_groups"],
				}
				processed_items_rules = append(processed_items_rules, processed_item_rules)
			}
		}

		d.Set("rules", processed_items_rules)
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

	var requestID string
	if d.HasChange("rules") {
		if value, ok := d.GetOk("rules"); value != nil && ok {
			s.Rules = expandAlertRouteRules(value.([]interface{}))
			if rules := value.([]interface{}); len(rules) > 0 {
				requestID = polling.GenerateRequestId()
				s.RequestId = requestID
				tflog.Debug(ctx, fmt.Sprintf("Including request_id %s for asynchronous rule update", requestID))
			}
		} else {
			s.Rules = []interface{}{}
		}
	}

	_, err := c.UpdateAlertRoute(d.Id(), s)
	if err != nil {
		return diag.Errorf("Error updating alert_route: %s", err.Error())
	}

	if requestID != "" {
		tflog.Debug(ctx, fmt.Sprintf("Waiting for asynchronous rule update to complete for alert route %s with request_id %s", d.Id(), requestID))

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

		err = polling.WaitForAsyncRuleCreation(ctx, d.Id(), requestID, checkStatusFunc)
		if err != nil {
			return diag.Errorf("Error waiting for alert route rules to be updated: %s", err.Error())
		}

		tflog.Debug(ctx, fmt.Sprintf("Alert route rules update completed for %s", d.Id()))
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

// validateAlertRouteRulePositions rejects positions that contradict block order.
// Block order wins, so accepting them would silently change which rule pages first.
func validateAlertRouteRulePositions(_ context.Context, req schema.ValidateResourceConfigFuncRequest, resp *schema.ValidateResourceConfigFuncResponse) {
	rules := req.RawConfig.GetAttr("rules")
	if !rules.IsKnown() || rules.IsNull() {
		return
	}

	previous := cty.NullVal(cty.Number)
	for i, rule := range rules.AsValueSlice() {
		position, fallback := rule.GetAttr("position"), rule.GetAttr("fallback_rule")
		if !position.IsKnown() || position.IsNull() || !fallback.IsKnown() || (!fallback.IsNull() && fallback.True()) {
			continue
		}
		if !previous.IsNull() && position.LessThan(previous).True() {
			resp.Diagnostics = append(resp.Diagnostics, diag.Diagnostic{
				Severity: diag.Error,
				Summary:  "Rule positions contradict block order",
				Detail:   "Rules are evaluated in the order of the `rules` blocks, but this rule's `position` is lower than that of an earlier block. Put the `rules` blocks in the order you want them evaluated, then remove `position`.",
				AttributePath: cty.Path{
					cty.GetAttrStep{Name: "rules"},
					cty.IndexStep{Key: cty.NumberIntVal(int64(i))},
					cty.GetAttrStep{Name: "position"},
				},
			})
		}
		previous = position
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

func expandAlertRouteRules(rules []interface{}) []interface{} {
	for i, rule := range rules {
		ruleMap, ok := rule.(map[string]interface{})
		if !ok {
			continue
		}
		// Block order is evaluation order; the server renumbers from 1 and keeps the fallback rule last.
		ruleMap["position"] = i + 1
		// State matches IDs to blocks by index, so after an insert or reorder an ID can belong to another rule.
		delete(ruleMap, "id")
		ruleMap["destinations"] = expandAlertRouteDestinations(ruleMap["destinations"])
		if len(alertRouteList(ruleMap["alerts_source_ids"])) == 0 {
			delete(ruleMap, "alerts_source_ids")
		}
		conditionGroups, _ := ruleMap["condition_groups"].([]interface{})
		for _, conditionGroup := range conditionGroups {
			conditionGroupMap, ok := conditionGroup.(map[string]interface{})
			if !ok {
				continue
			}
			conditions, _ := conditionGroupMap["conditions"].([]interface{})
			for _, condition := range conditions {
				conditionMap, ok := condition.(map[string]interface{})
				if !ok {
					continue
				}
				for _, field := range alertRouteConditionNullableFields {
					if value, ok := conditionMap[field].(string); ok && value == "" {
						conditionMap[field] = nil
					}
				}
			}
		}
	}
	return rules
}

func expandAlertRouteDestinations(destinations interface{}) []interface{} {
	items, _ := destinations.([]interface{})
	expanded := make([]interface{}, 0, len(items))
	for _, item := range items {
		destination, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		if destination["target_type"] != alertRouteDynamicTargetType {
			expanded = append(expanded, map[string]interface{}{
				"target_type": destination["target_type"],
				"target_id":   destination["target_id"],
			})
			continue
		}
		expanded = append(expanded, map[string]interface{}{
			"target_type":          alertRouteDynamicTargetType,
			"catalog_type":         destination["catalog_type"],
			"catalog_id":           alertRouteNilIfBlank(destination["catalog_id"]),
			"match_keys":           expandAlertRouteMatchKeys(destination["match_keys"]),
			"fallback_target_type": alertRouteNilIfBlank(destination["fallback_target_type"]),
			"fallback_target_id":   alertRouteNilIfBlank(destination["fallback_target_id"]),
		})
	}
	return expanded
}

func expandAlertRouteMatchKeys(matchKeys interface{}) []interface{} {
	items := alertRouteList(matchKeys)
	expanded := make([]interface{}, 0, len(items))
	for _, item := range items {
		matchKey, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		expanded = append(expanded, map[string]interface{}{
			"property_ref": matchKey["property_ref"],
			"source_kind":  matchKey["source_kind"],
			"source_ref":   matchKey["source_ref"],
			"normalizers": map[string]interface{}{
				"ignore_case":       matchKey["ignore_case"],
				"ignore_whitespace": matchKey["ignore_whitespace"],
				"strip_prefix":      alertRouteNilIfBlank(matchKey["strip_prefix"]),
				"strip_suffix":      alertRouteNilIfBlank(matchKey["strip_suffix"]),
			},
		})
	}
	return expanded
}

func flattenAlertRouteDestinations(destinations interface{}) []interface{} {
	items, _ := destinations.([]interface{})
	flattened := make([]interface{}, 0, len(items))
	for _, item := range items {
		destination, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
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
	items, _ := matchKeys.([]interface{})
	flattened := make([]interface{}, 0, len(items))
	for _, item := range items {
		matchKey, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		normalizers, _ := matchKey["normalizers"].(map[string]interface{})
		flattened = append(flattened, map[string]interface{}{
			"property_ref":      matchKey["property_ref"],
			"source_kind":       matchKey["source_kind"],
			"source_ref":        matchKey["source_ref"],
			"ignore_case":       normalizers["ignore_case"] != false,
			"ignore_whitespace": normalizers["ignore_whitespace"] != false,
			"strip_prefix":      alertRouteString(normalizers["strip_prefix"]),
			"strip_suffix":      alertRouteString(normalizers["strip_suffix"]),
		})
	}
	return flattened
}

func alertRouteList(value interface{}) []interface{} {
	items, _ := value.([]interface{})
	return items
}

func alertRouteString(value interface{}) string {
	s, _ := value.(string)
	return s
}

func alertRouteNilIfBlank(value interface{}) interface{} {
	if alertRouteString(value) == "" {
		return nil
	}
	return value
}
