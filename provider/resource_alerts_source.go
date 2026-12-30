// Hand-maintained: alerts_source is excluded from codegen (see tools/generate.js)
// because of custom retry logic, nested attribute handling, and resolution rule processing.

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
	"github.com/rootlyhq/terraform-provider-rootly/v5/tools"
)

func resourceAlertsSource() *schema.Resource {
	return &schema.Resource{
		CreateContext: resourceAlertsSourceCreate,
		ReadContext:   resourceAlertsSourceRead,
		UpdateContext: resourceAlertsSourceUpdate,
		DeleteContext: resourceAlertsSourceDelete,
		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},
		CustomizeDiff: validateAlertsSourceAutoResolve,
		Schema: map[string]*schema.Schema{

			"name": &schema.Schema{
				Type:        schema.TypeString,
				Computed:    false,
				Required:    true,
				Optional:    false,
				Sensitive:   false,
				ForceNew:    false,
				WriteOnly:   false,
				Description: "The name of the alert source",
			},

			"source_type": &schema.Schema{
				Type:         schema.TypeString,
				Default:      "email",
				Required:     false,
				Optional:     true,
				Sensitive:    false,
				ForceNew:     true,
				WriteOnly:    false,
				Description:  "The alert source type. Value must be one of `email`, `app_dynamics`, `catchpoint`, `cloudflare`, `kibana`, `crowdstrike`, `datadog`, `dynatrace`, `alertmanager`, `google_cloud`, `grafana`, `sentry`, `generic_webhook`, `cloud_watch`, `aws_sns`, `checkly`, `azure`, `new_relic`, `splunk`, `chronosphere`, `app_optics`, `bug_snag`, `honeycomb`, `monte_carlo`, `nagios`, `prtg`.",
				ValidateFunc: validation.StringInSlice([]string{"email", "app_dynamics", "catchpoint", "cloudflare", "kibana", "crowdstrike", "datadog", "dynatrace", "alertmanager", "google_cloud", "grafana", "sentry", "generic_webhook", "cloud_watch", "aws_sns", "checkly", "azure", "new_relic", "splunk", "chronosphere", "app_optics", "bug_snag", "honeycomb", "monte_carlo", "nagios", "prtg"}, false),
			},

			"alert_urgency_id": &schema.Schema{
				Type:        schema.TypeString,
				Computed:    true,
				Required:    false,
				Optional:    true,
				Sensitive:   false,
				ForceNew:    false,
				WriteOnly:   false,
				Description: "ID for the default alert urgency assigned to this alert source",
			},

			"auto_resolve": &schema.Schema{
				Type:        schema.TypeBool,
				Computed:    true,
				Required:    false,
				Optional:    true,
				Sensitive:   false,
				ForceNew:    false,
				WriteOnly:   false,
				Description: "CloudWatch and generic_webhook sources only. Set to false to keep alerts open. For CloudWatch, Rootly then adds each OK and repeat ALARM to the open alert's timeline instead of resolving it. For generic_webhook, Rootly adds each payload that matches the resolve condition to the open alert's timeline instead of resolving it. Defaults to true.",
			},

			"deduplicate_alerts_by_key": &schema.Schema{
				Type:        schema.TypeBool,
				Computed:    true,
				Required:    false,
				Optional:    true,
				Sensitive:   false,
				ForceNew:    false,
				WriteOnly:   false,
				Description: "Toggle alert deduplication using deduplication key. If enabled, deduplication_key_kind and deduplication_key_path are required.. Value must be one of true or false",
			},

			"deduplication_key_kind": &schema.Schema{
				Type:         schema.TypeString,
				Default:      "payload",
				Required:     false,
				Optional:     true,
				Sensitive:    false,
				ForceNew:     false,
				WriteOnly:    false,
				Description:  "Kind of deduplication key.. Value must be one of `payload`.",
				ValidateFunc: validation.StringInSlice([]string{"payload"}, false),
			},

			"deduplication_key_path": &schema.Schema{
				Type:        schema.TypeString,
				Computed:    true,
				Required:    false,
				Optional:    true,
				Sensitive:   false,
				ForceNew:    false,
				WriteOnly:   false,
				Description: "Path to deduplication key. This is a JSON Path to extract the deduplication key from the request body.",
			},

			"deduplication_key_regexp": &schema.Schema{
				Type:        schema.TypeString,
				Computed:    true,
				Required:    false,
				Optional:    true,
				Sensitive:   false,
				ForceNew:    false,
				WriteOnly:   false,
				Description: "Regular expression to extract key from value found at key path.",
			},

			"owner_group_ids": &schema.Schema{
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
				Description:      "List of team IDs that will own the alert source",
			},

			"attach_owner_groups_to_alerts": &schema.Schema{
				Type:        schema.TypeBool,
				Computed:    true,
				Required:    false,
				Optional:    true,
				Sensitive:   false,
				ForceNew:    false,
				WriteOnly:   false,
				Description: "Whether to attach the alert source's owning teams to its alerts. Attached teams are not paged.",
			},

			"enabled": &schema.Schema{
				Type:        schema.TypeBool,
				Computed:    true,
				Required:    false,
				Optional:    true,
				Sensitive:   false,
				ForceNew:    false,
				WriteOnly:   false,
				Description: "Whether the alert source is enabled. Disabled sources do not create alerts from incoming events.",
			},

			"alert_template_attributes": &schema.Schema{
				Type:          schema.TypeList,
				Computed:      true,
				Required:      false,
				Optional:      true,
				Sensitive:     false,
				ForceNew:      false,
				WriteOnly:     false,
				Description:   "Note that when alert fields are enabled at the team level, alert template attributes cannot be provided. Use `alert_source_fields_attributes` instead.",
				ConflictsWith: []string{"alert_source_fields_attributes"},
				MinItems:      0,
				MaxItems:      1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{

						"title": &schema.Schema{
							Type:        schema.TypeString,
							Computed:    true,
							Required:    false,
							Optional:    true,
							Sensitive:   false,
							ForceNew:    false,
							WriteOnly:   false,
							Description: "The alert title.",
						},

						"description": &schema.Schema{
							Type:        schema.TypeString,
							Computed:    true,
							Required:    false,
							Optional:    true,
							Sensitive:   false,
							ForceNew:    false,
							WriteOnly:   false,
							Description: "The alert description.",
						},

						"external_url": &schema.Schema{
							Type:        schema.TypeString,
							Computed:    true,
							Required:    false,
							Optional:    true,
							Sensitive:   false,
							ForceNew:    false,
							WriteOnly:   false,
							Description: "The alert URL.",
						},
					},
				},
			},

			"alert_source_urgency_rules_attributes": &schema.Schema{
				Type:             schema.TypeList,
				Required:         false,
				Optional:         true,
				Sensitive:        false,
				ForceNew:         false,
				WriteOnly:        false,
				Description:      "List of rules that define the conditions under which the alert urgency will be set automatically based on the alert payload. For `kibana` and `crowdstrike` sources, leaving this unset keeps the urgency rules Rootly creates with the source. Removing every block from such a source also leaves its existing urgency rules unchanged, so delete them in Rootly instead",
				DiffSuppressFunc: suppressSeededUrgencyRules,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{

						"json_path": &schema.Schema{
							Type:        schema.TypeString,
							Computed:    true,
							Required:    false,
							Optional:    true,
							Sensitive:   false,
							ForceNew:    false,
							WriteOnly:   false,
							Description: "JSON path expression to extract a specific value from the alert's payload for evaluation",
						},

						"operator": &schema.Schema{
							Type:         schema.TypeString,
							Default:      "is",
							Required:     false,
							Optional:     true,
							Sensitive:    false,
							ForceNew:     false,
							WriteOnly:    false,
							Description:  "Comparison operator used to evaluate the extracted value against the specified condition. Value must be one of `is`, `is_not`, `contains`, `does_not_contain`.",
							ValidateFunc: validation.StringInSlice([]string{"is", "is_not", "contains", "does_not_contain"}, false),
						},

						"value": &schema.Schema{
							Type:        schema.TypeString,
							Computed:    true,
							Required:    false,
							Optional:    true,
							Sensitive:   false,
							ForceNew:    false,
							WriteOnly:   false,
							Description: "Value that the extracted payload data is compared to using the specified operator to determine a match",
						},

						"conditionable_type": &schema.Schema{
							Type:         schema.TypeString,
							Required:     false,
							Computed:     true,
							Optional:     true,
							Sensitive:    false,
							ForceNew:     false,
							WriteOnly:    false,
							Description:  "The type of the conditionable. Value must be one of `AlertField or (empty string)`.",
							ValidateFunc: validation.StringInSlice([]string{"AlertField"}, false),
						},

						"conditionable_id": &schema.Schema{
							Type:        schema.TypeString,
							Computed:    true,
							Required:    false,
							Optional:    true,
							Sensitive:   false,
							ForceNew:    false,
							WriteOnly:   false,
							Description: "The ID of the conditionable. If conditionable_type is AlertField, this is the ID of the alert field.",
						},

						"kind": &schema.Schema{
							Type:         schema.TypeString,
							Default:      "payload",
							Required:     false,
							Optional:     true,
							Sensitive:    false,
							ForceNew:     false,
							WriteOnly:    false,
							Description:  "The kind of the conditionable. Value must be one of `payload`, `alert_field`.",
							ValidateFunc: validation.StringInSlice([]string{"payload", "alert_field"}, false),
						},

						"alert_urgency_id": &schema.Schema{
							Type:        schema.TypeString,
							Computed:    true,
							Required:    false,
							Optional:    true,
							Sensitive:   false,
							ForceNew:    false,
							WriteOnly:   false,
							Description: "The ID of the alert urgency",
						},
					},
				},
			},

			"sourceable_attributes": &schema.Schema{
				Type:        schema.TypeList,
				Computed:    true,
				Required:    false,
				Optional:    true,
				Sensitive:   false,
				ForceNew:    false,
				WriteOnly:   false,
				Description: "Provide additional attributes for generic_webhook alerts source",
				MinItems:    0,
				MaxItems:    1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{

						"auto_resolve": &schema.Schema{
							Type:        schema.TypeBool,
							Computed:    true,
							Required:    false,
							Optional:    true,
							Sensitive:   false,
							ForceNew:    false,
							WriteOnly:   false,
							Deprecated:  "Configure auto-resolve with resolution_rule_attributes, and use the top-level auto_resolve to keep alerts open. This field will be removed in a future major version.",
							Description: "Set this to true to auto-resolve alerts based on field_mappings_attributes conditions. Value must be one of true or false",
						},

						"resolve_state": &schema.Schema{
							Type:        schema.TypeString,
							Computed:    true,
							Required:    false,
							Optional:    true,
							Sensitive:   false,
							ForceNew:    false,
							WriteOnly:   false,
							Description: "This value is matched with the value extracted from alerts payload using JSON path in field_mappings_attributes",
						},

						"accept_threaded_emails": &schema.Schema{
							Type:        schema.TypeBool,
							Computed:    true,
							Required:    false,
							Optional:    true,
							Sensitive:   false,
							ForceNew:    false,
							WriteOnly:   false,
							Description: "Set this to false to reject threaded emails. Value must be one of true or false",
						},

						"field_mappings_attributes": &schema.Schema{
							Type:             schema.TypeList,
							Computed:         true,
							Required:         false,
							Optional:         true,
							Sensitive:        false,
							ForceNew:         false,
							WriteOnly:        false,
							Description:      "Specify rules to auto resolve alerts",
							DiffSuppressFunc: tools.EqualIgnoringOrder,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{

									"field": &schema.Schema{
										Type:         schema.TypeString,
										Default:      "external_id",
										Required:     false,
										Optional:     true,
										Sensitive:    false,
										ForceNew:     false,
										WriteOnly:    false,
										Description:  "Select the field on which the condition to be evaluated. Value must be one of `external_id`, `state`, `alert_title`, `alert_external_url`, `notification_target_type`, `notification_target_id`.",
										ValidateFunc: validation.StringInSlice([]string{"external_id", "state", "alert_title", "alert_external_url", "notification_target_type", "notification_target_id"}, false),
									},

									"json_path": &schema.Schema{
										Type:        schema.TypeString,
										Computed:    true,
										Required:    false,
										Optional:    true,
										Sensitive:   false,
										ForceNew:    false,
										WriteOnly:   false,
										Description: "JSON path expression to extract a specific value from the alert's payload for evaluation",
									},
								},
							},
						},
					},
				},
			},

			"resolution_rule_attributes": &schema.Schema{
				Type:        schema.TypeList,
				Computed:    true,
				Required:    false,
				Optional:    true,
				Sensitive:   false,
				ForceNew:    false,
				WriteOnly:   false,
				Description: "Provide additional attributes for email alerts source",
				MinItems:    0,
				MaxItems:    1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{

						"enabled": &schema.Schema{
							Type:      schema.TypeBool,
							Default:   true,
							Optional:  true,
							Sensitive: false,
							ForceNew:  false,
							WriteOnly: false,
						},

						"condition_type": &schema.Schema{
							Type:         schema.TypeString,
							Default:      "all",
							Required:     false,
							Optional:     true,
							Sensitive:    false,
							ForceNew:     false,
							WriteOnly:    false,
							Description:  "The type of condition to evaluate to apply auto resolution rule. Value must be one of `all`, `any`.",
							ValidateFunc: validation.StringInSlice([]string{"all", "any"}, false),
						},

						"identifier_matchable_type": &schema.Schema{
							Type:         schema.TypeString,
							Computed:     true,
							Required:     false,
							Optional:     true,
							Sensitive:    false,
							ForceNew:     false,
							WriteOnly:    false,
							Description:  "The type of the identifier matchable. Value must be one of `AlertField`.",
							ValidateFunc: validation.StringInSlice([]string{"AlertField"}, false),
						},

						"identifier_matchable_id": &schema.Schema{
							Type:        schema.TypeString,
							Computed:    true,
							Required:    false,
							Optional:    true,
							Sensitive:   false,
							ForceNew:    false,
							WriteOnly:   false,
							Description: "The ID of the identifier matchable. If identifier_matchable_type is AlertField, this is the ID of the alert field.",
						},

						"identifier_reference_kind": &schema.Schema{
							Type:         schema.TypeString,
							Default:      "payload",
							Required:     false,
							Optional:     true,
							Sensitive:    false,
							ForceNew:     false,
							WriteOnly:    false,
							Description:  "The kind of the identifier reference. Value must be one of `payload`, `alert_field`.",
							ValidateFunc: validation.StringInSlice([]string{"payload", "alert_field"}, false),
						},

						"identifier_json_path": &schema.Schema{
							Type:        schema.TypeString,
							Computed:    true,
							Required:    false,
							Optional:    true,
							Sensitive:   false,
							ForceNew:    false,
							WriteOnly:   false,
							Description: "JSON path expression to extract unique alert identifier used to match triggered alerts with resolving alerts",
						},

						"identifier_value_regex": &schema.Schema{
							Type:        schema.TypeString,
							Computed:    true,
							Required:    false,
							Optional:    true,
							Sensitive:   false,
							ForceNew:    false,
							WriteOnly:   false,
							Description: "Regex group to further specify the part of the string used as a unique identifier",
						},

						"conditions_attributes": &schema.Schema{
							Type:             schema.TypeList,
							Computed:         false,
							Required:         false,
							Optional:         true,
							Sensitive:        false,
							ForceNew:         false,
							WriteOnly:        false,
							Description:      "List of conditions to evaluate for auto resolution",
							DiffSuppressFunc: tools.EqualIgnoringOrder,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{

									"field": &schema.Schema{
										Type:        schema.TypeString,
										Computed:    true,
										Required:    false,
										Optional:    true,
										Sensitive:   false,
										ForceNew:    false,
										WriteOnly:   false,
										Description: "JSON path expression to extract a specific value from the alert's payload for evaluation",
									},

									"operator": &schema.Schema{
										Type:         schema.TypeString,
										Default:      "is",
										Required:     false,
										Optional:     true,
										Sensitive:    false,
										ForceNew:     false,
										WriteOnly:    false,
										Description:  "Comparison operator used to evaluate the extracted value against the specified condition. Value must be one of `is`, `is_not`, `contains`, `does_not_contain`, `starts_with`, `ends_with`.",
										ValidateFunc: validation.StringInSlice([]string{"is", "is_not", "contains", "does_not_contain", "starts_with", "ends_with"}, false),
									},

									"value": &schema.Schema{
										Type:        schema.TypeString,
										Computed:    true,
										Required:    false,
										Optional:    true,
										Sensitive:   false,
										ForceNew:    false,
										WriteOnly:   false,
										Description: "Value that the extracted payload data is compared to using the specified operator to determine a match",
									},

									"conditionable_type": &schema.Schema{
										Type:         schema.TypeString,
										Required:     false,
										Computed:     true,
										Optional:     true,
										Sensitive:    false,
										ForceNew:     false,
										WriteOnly:    false,
										Description:  "The type of the conditionable. Value must be one of `AlertField or (empty string)`.",
										ValidateFunc: validation.StringInSlice([]string{"AlertField"}, false),
									},

									"conditionable_id": &schema.Schema{
										Type:        schema.TypeString,
										Computed:    true,
										Required:    false,
										Optional:    true,
										Sensitive:   false,
										ForceNew:    false,
										WriteOnly:   false,
										Description: "The ID of the conditionable. If conditionable_type is AlertField, this is the ID of the alert field.",
									},

									"kind": &schema.Schema{
										Type:         schema.TypeString,
										Default:      "payload",
										Required:     false,
										Optional:     true,
										Sensitive:    false,
										ForceNew:     false,
										WriteOnly:    false,
										Description:  "The kind of the conditionable. Value must be one of `payload`, `alert_field`.",
										ValidateFunc: validation.StringInSlice([]string{"payload", "alert_field"}, false),
									},
								},
							},
						},
					},
				},
			},

			"alert_source_fields_attributes": &schema.Schema{
				Type:             schema.TypeList,
				Computed:         true,
				Required:         false,
				Optional:         true,
				Sensitive:        false,
				ForceNew:         false,
				WriteOnly:        false,
				Description:      "List of alert fields to be added to the alert source. Note: This attribute requires the alert field feature to be enabled on your account. Contact Rootly customer support if you need assistance with this feature.",
				ConflictsWith:    []string{"alert_template_attributes"},
				DiffSuppressFunc: tools.EqualIgnoringOrderAndFields([]string{"alert_field_id", "template_body"}),
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{

						"alert_field_id": &schema.Schema{
							Type:        schema.TypeString,
							Computed:    false,
							Required:    true,
							Optional:    false,
							Sensitive:   false,
							ForceNew:    false,
							WriteOnly:   false,
							Description: "The ID of the alert field",
						},

						"template_body": &schema.Schema{
							Type:        schema.TypeString,
							Computed:    false,
							Required:    false,
							Optional:    true,
							Sensitive:   false,
							ForceNew:    false,
							WriteOnly:   false,
							Description: "Liquid expression to extract a specific value from the alert's payload for evaluation",
						},
					},
				},
			},

			"status": &schema.Schema{
				Type:         schema.TypeString,
				Computed:     true,
				Required:     false,
				Optional:     true,
				Sensitive:    false,
				ForceNew:     false,
				WriteOnly:    false,
				Description:  "The status of the alert source. Value must be one of `connected`, `setup_complete`, `setup_incomplete`.",
				ValidateFunc: validation.StringInSlice([]string{"connected", "setup_complete", "setup_incomplete"}, false),
			},

			"secret": &schema.Schema{
				Type:        schema.TypeString,
				Computed:    true,
				Required:    false,
				Optional:    false,
				Sensitive:   true,
				ForceNew:    false,
				WriteOnly:   false,
				Description: "The secret used to authenticate non-email alert sources. Stored in Terraform state unless `skip_secret` is set; use the [`rootly_alerts_source_secret`](../ephemeral-resources/alerts_source_secret.md) ephemeral resource to read it without storing it.",
			},

			"skip_secret": &schema.Schema{
				Type:        schema.TypeBool,
				Optional:    true,
				Description: "When `true`, `secret` is not stored in Terraform state and is left as an empty string. Read it with the [`rootly_alerts_source_secret`](../ephemeral-resources/alerts_source_secret.md) ephemeral resource instead. Defaults to `false`.",
			},

			"email": &schema.Schema{
				Type:        schema.TypeString,
				Computed:    true,
				Required:    false,
				Optional:    true,
				Sensitive:   false,
				ForceNew:    false,
				WriteOnly:   false,
				Description: "The email generated for email alert sources",
			},

			"webhook_endpoint": &schema.Schema{
				Type:        schema.TypeString,
				Computed:    true,
				Required:    false,
				Optional:    true,
				Sensitive:   false,
				ForceNew:    false,
				WriteOnly:   false,
				Description: "The webhook URL generated for non-email alert sources. When on-call is enabled, it ends in a `/notify/<TYPE>/<ID>` placeholder that must be replaced before use; use `webhook_endpoint_base` for the URL without the placeholder.",
			},

			"webhook_endpoint_base": &schema.Schema{
				Type:        schema.TypeString,
				Computed:    true,
				Required:    false,
				Optional:    false,
				Sensitive:   false,
				ForceNew:    false,
				WriteOnly:   false,
				Description: "The webhook URL for non-email alert sources, without a notification target placeholder. Empty for source types that have no incoming webhook endpoint. Requests must still send `secret` as the source's setup instructions describe; CloudWatch and AWS SNS sources take it as a `?secret=` query parameter. To route alerts to a specific target, append `/notify/<type>/<id>` with the type and ID of the service, team, or escalation policy to page.",
			},
		},
	}
}

// sourceTypesWithSeededUrgencyRules lists the source types for which Rootly
// creates default urgency rules along with the source.
var sourceTypesWithSeededUrgencyRules = map[string]bool{
	"kibana":      true,
	"crowdstrike": true,
}

func suppressSeededUrgencyRules(key, oldValue, newValue string, d *schema.ResourceData) bool {
	priorSourceType, _ := d.GetChange("source_type")
	if sourceTypesWithSeededUrgencyRules[priorSourceType.(string)] && !urgencyRulesConfigured(d) {
		return true
	}

	return tools.EqualIgnoringOrder(key, oldValue, newValue, d)
}

func urgencyRulesConfigured(d *schema.ResourceData) bool {
	rawConfig := d.GetRawConfig()
	if rawConfig.IsNull() || !rawConfig.IsKnown() {
		return true
	}

	rules := rawConfig.GetAttr("alert_source_urgency_rules_attributes")

	return !rules.IsKnown() || (!rules.IsNull() && rules.LengthInt() > 0)
}

func resourceAlertsSourceCreate(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	c := meta.(*client.Client)

	tflog.Trace(ctx, fmt.Sprintf("Creating AlertsSource"))

	s := &client.AlertsSource{}

	if value, ok := d.GetOkExists("name"); ok {
		s.Name = value.(string)
	}
	if value, ok := d.GetOkExists("source_type"); ok {
		s.SourceType = value.(string)
	}
	if value, ok := d.GetOkExists("alert_urgency_id"); ok {
		s.AlertUrgencyId = value.(string)
	}
	if value, ok := d.GetOkExists("deduplicate_alerts_by_key"); ok {
		s.DeduplicateAlertsByKey = tools.Bool(value.(bool))
	}
	if value, ok := d.GetOkExists("auto_resolve"); ok {
		s.AutoResolve = tools.Bool(value.(bool))
	}
	if value, ok := d.GetOkExists("deduplication_key_kind"); ok {
		s.DeduplicationKeyKind = value.(string)
	}
	if value, ok := d.GetOkExists("deduplication_key_path"); ok {
		s.DeduplicationKeyPath = value.(string)
	}
	if value, ok := d.GetOkExists("deduplication_key_regexp"); ok {
		s.DeduplicationKeyRegexp = value.(string)
	}
	if value, ok := d.GetOkExists("owner_group_ids"); ok {
		s.OwnerGroupIds = value.([]interface{})
	}
	if value, ok := d.GetOkExists("attach_owner_groups_to_alerts"); ok {
		s.AttachOwnerGroupsToAlerts = tools.Bool(value.(bool))
	}
	if value, ok := d.GetOkExists("enabled"); ok {
		s.Enabled = tools.Bool(value.(bool))
	}
	if value, ok := d.GetOkExists("alert_template_attributes"); ok {
		if valueList, ok := value.([]interface{}); ok && len(valueList) > 0 && valueList[0] != nil {
			if mapValue, ok := valueList[0].(map[string]interface{}); ok {
				s.AlertTemplateAttributes = mapValue
			}
		}
	}
	if value, ok := d.GetOkExists("alert_source_urgency_rules_attributes"); ok {
		s.AlertSourceUrgencyRulesAttributes = value.([]interface{})
	}
	if value, ok := d.GetOkExists("sourceable_attributes"); ok {
		if valueList, ok := value.([]interface{}); ok && len(valueList) > 0 && valueList[0] != nil {
			if mapValue, ok := valueList[0].(map[string]interface{}); ok {
				s.SourceableAttributes = mapValue
			}
		}
	}
	if value, ok := d.GetOkExists("resolution_rule_attributes"); ok {
		if valueList, ok := value.([]interface{}); ok && len(valueList) > 0 && valueList[0] != nil {
			if mapValue, ok := valueList[0].(map[string]interface{}); ok {
				s.ResolutionRuleAttributes = mapValue
			}
		}
	}
	if value, ok := d.GetOkExists("alert_source_fields_attributes"); ok {
		s.AlertSourceFieldsAttributes = value.([]interface{})
	}
	if value, ok := d.GetOkExists("status"); ok {
		s.Status = value.(string)
	}
	if value, ok := d.GetOkExists("email"); ok {
		s.Email = value.(string)
	}
	if value, ok := d.GetOkExists("webhook_endpoint"); ok {
		s.WebhookEndpoint = value.(string)
	}

	res, err := c.CreateAlertsSource(s)
	if err != nil {
		return diag.Errorf("Error creating alerts_source: %s", err.Error())
	}

	d.SetId(res.ID)
	tflog.Trace(ctx, fmt.Sprintf("created a alerts_source resource: %s", d.Id()))

	return resourceAlertsSourceRead(ctx, d, meta)
}

func resourceAlertsSourceRead(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	c := meta.(*client.Client)
	tflog.Trace(ctx, fmt.Sprintf("Reading AlertsSource: %s", d.Id()))

	item, err := c.GetAlertsSource(d.Id())
	if err != nil {
		// In the case of a NotFoundError, it means the resource may have been removed upstream
		// We just remove it from the state.
		if errors.Is(err, client.NewNotFoundError("")) && !d.IsNewResource() {
			tflog.Warn(ctx, fmt.Sprintf("AlertsSource (%s) not found, removing from state", d.Id()))
			d.SetId("")
			return nil
		}

		return diag.Errorf("Error reading alerts_source: %s", d.Id())
	}

	d.Set("name", item.Name)
	d.Set("source_type", item.SourceType)
	d.Set("alert_urgency_id", item.AlertUrgencyId)
	d.Set("deduplicate_alerts_by_key", item.DeduplicateAlertsByKey)
	d.Set("auto_resolve", item.AutoResolve == nil || *item.AutoResolve)
	d.Set("deduplication_key_kind", item.DeduplicationKeyKind)
	d.Set("deduplication_key_path", item.DeduplicationKeyPath)
	d.Set("deduplication_key_regexp", item.DeduplicationKeyRegexp)
	d.Set("owner_group_ids", item.OwnerGroupIds)
	d.Set("attach_owner_groups_to_alerts", item.AttachOwnerGroupsToAlerts)
	d.Set("enabled", item.Enabled)
	singleton_list_alert_template_attributes := make([]interface{}, 1, 1)
	processed_item_alert_template_attributes := map[string]interface{}{
		"title":        item.AlertTemplateAttributes["title"],
		"description":  item.AlertTemplateAttributes["description"],
		"external_url": item.AlertTemplateAttributes["external_url"],
	}
	singleton_list_alert_template_attributes[0] = processed_item_alert_template_attributes
	d.Set("alert_template_attributes", singleton_list_alert_template_attributes)

	if item.AlertSourceUrgencyRulesAttributes != nil {
		processed_items_alert_source_urgency_rules_attributes := make([]map[string]interface{}, 0)

		for _, c := range item.AlertSourceUrgencyRulesAttributes {
			if rawItem, ok := c.(map[string]interface{}); ok {
				// Create a new map with only the fields defined in the schema
				processed_item_alert_source_urgency_rules_attributes := map[string]interface{}{
					"json_path":          rawItem["json_path"],
					"operator":           rawItem["operator"],
					"value":              rawItem["value"],
					"conditionable_type": rawItem["conditionable_type"],
					"conditionable_id":   rawItem["conditionable_id"],
					"kind":               rawItem["kind"],
					"alert_urgency_id":   rawItem["alert_urgency_id"],
				}
				processed_items_alert_source_urgency_rules_attributes = append(processed_items_alert_source_urgency_rules_attributes, processed_item_alert_source_urgency_rules_attributes)
			}
		}

		d.Set("alert_source_urgency_rules_attributes", processed_items_alert_source_urgency_rules_attributes)
	} else {
		d.Set("alert_source_urgency_rules_attributes", nil)
	}

	// Process field_mappings_attributes to include only schema-defined fields
	var processed_field_mappings_attributes []map[string]interface{}
	if fieldMappings, ok := item.SourceableAttributes["field_mappings_attributes"].([]interface{}); ok && fieldMappings != nil {
		processed_field_mappings_attributes = make([]map[string]interface{}, 0)
		for _, fm := range fieldMappings {
			if rawItem, ok := fm.(map[string]interface{}); ok {
				// Create a new map with only the fields defined in the schema
				processed_item := map[string]interface{}{
					"field":     rawItem["field"],
					"json_path": rawItem["json_path"],
				}
				processed_field_mappings_attributes = append(processed_field_mappings_attributes, processed_item)
			}
		}
	}

	singleton_list_sourceable_attributes := make([]interface{}, 1, 1)
	processed_item_sourceable_attributes := map[string]interface{}{
		"auto_resolve":              item.SourceableAttributes["auto_resolve"],
		"resolve_state":             item.SourceableAttributes["resolve_state"],
		"accept_threaded_emails":    item.SourceableAttributes["accept_threaded_emails"],
		"field_mappings_attributes": processed_field_mappings_attributes,
	}
	singleton_list_sourceable_attributes[0] = processed_item_sourceable_attributes
	d.Set("sourceable_attributes", singleton_list_sourceable_attributes)

	if item.ResolutionRuleAttributes != nil && len(item.ResolutionRuleAttributes) > 0 {
		var processedConditions []interface{}
		if rawConditions, ok := item.ResolutionRuleAttributes["conditions_attributes"].([]interface{}); ok && rawConditions != nil {
			processedConditions = make([]interface{}, 0, len(rawConditions))
			for _, entry := range rawConditions {
				if m, ok := entry.(map[string]interface{}); ok {
					processedConditions = append(processedConditions, map[string]interface{}{
						"field":              m["field"],
						"operator":           m["operator"],
						"value":              m["value"],
						"conditionable_type": m["conditionable_type"],
						"conditionable_id":   m["conditionable_id"],
						"kind":               m["kind"],
					})
				}
			}
		}
		singleton_list_resolution_rule_attributes := make([]interface{}, 1, 1)
		processed_item_resolution_rule_attributes := map[string]interface{}{
			"enabled":                   item.ResolutionRuleAttributes["enabled"],
			"condition_type":            item.ResolutionRuleAttributes["condition_type"],
			"identifier_matchable_type": item.ResolutionRuleAttributes["identifier_matchable_type"],
			"identifier_matchable_id":   item.ResolutionRuleAttributes["identifier_matchable_id"],
			"identifier_reference_kind": item.ResolutionRuleAttributes["identifier_reference_kind"],
			"identifier_json_path":      item.ResolutionRuleAttributes["identifier_json_path"],
			"identifier_value_regex":    item.ResolutionRuleAttributes["identifier_value_regex"],
			"conditions_attributes":     processedConditions,
		}
		singleton_list_resolution_rule_attributes[0] = processed_item_resolution_rule_attributes
		d.Set("resolution_rule_attributes", singleton_list_resolution_rule_attributes)
	}

	if item.AlertSourceFieldsAttributes != nil {
		processed_items_alert_source_fields_attributes := make([]map[string]interface{}, 0)

		// Get explicitly configured alert_field_ids
		// Try to read from raw config first (available during plan/apply)
		configuredFieldIds := make(map[string]bool)
		explicitlyProvided := false

		if rawConfig := d.GetRawConfig(); !rawConfig.IsNull() {
			if attr := rawConfig.GetAttr("alert_source_fields_attributes"); !attr.IsNull() && attr.IsKnown() {
				// The field is explicitly set in the config - extract field IDs from raw config
				explicitlyProvided = true
				for it := attr.ElementIterator(); it.Next(); {
					_, val := it.Element()
					if !val.IsNull() && val.IsKnown() {
						fieldIdAttr := val.GetAttr("alert_field_id")
						if !fieldIdAttr.IsNull() && fieldIdAttr.IsKnown() {
							configuredFieldIds[fieldIdAttr.AsString()] = true
						}
					}
				}
			}
		}

		// During refresh, GetRawConfig may not have values. In that case, check if there are
		// any non-custom fields in the API response - if so, they must have been explicitly configured
		// (since we never add non-custom fields as computed values)
		if !explicitlyProvided {
			hasNonCustomField := false
			for _, c := range item.AlertSourceFieldsAttributes {
				if rawItem, ok := c.(map[string]interface{}); ok {
					if alertField, ok := rawItem["alert_field"].(map[string]interface{}); ok {
						if kind, ok := alertField["kind"].(string); ok && kind != "custom" {
							hasNonCustomField = true
							break
						}
					}
				}
			}

			if hasNonCustomField {
				// Non-custom fields present means user explicitly configured them
				// Read all configured field IDs from state
				if configuredFields, ok := d.GetOk("alert_source_fields_attributes"); ok {
					if fieldList, ok := configuredFields.([]interface{}); ok {
						explicitlyProvided = true
						for _, field := range fieldList {
							if fieldMap, ok := field.(map[string]interface{}); ok {
								if fieldId, ok := fieldMap["alert_field_id"].(string); ok {
									configuredFieldIds[fieldId] = true
								}
							}
						}
					}
				}
			}
		}

		for _, c := range item.AlertSourceFieldsAttributes {
			if rawItem, ok := c.(map[string]interface{}); ok {
				alertFieldId, _ := rawItem["alert_field_id"].(string)

				// If explicitly provided, only include fields that match configured IDs
				if explicitlyProvided {
					if !configuredFieldIds[alertFieldId] {
						continue
					}
				} else {
					// If not explicitly provided, only include custom fields
					alertField, ok := rawItem["alert_field"].(map[string]interface{})
					if !ok {
						continue
					}

					kind, ok := alertField["kind"].(string)
					if !ok || kind != "custom" {
						continue
					}
				}

				// Create a new map with only the fields defined in the schema
				processed_item_alert_source_fields_attributes := map[string]interface{}{
					"alert_field_id": rawItem["alert_field_id"],
					"template_body":  rawItem["template_body"],
				}
				processed_items_alert_source_fields_attributes = append(processed_items_alert_source_fields_attributes, processed_item_alert_source_fields_attributes)
			}
		}

		d.Set("alert_source_fields_attributes", processed_items_alert_source_fields_attributes)
	} else {
		d.Set("alert_source_fields_attributes", nil)
	}

	d.Set("status", item.Status)
	// Zero value keeps the secret, so existing and imported state behave as before.
	if d.Get("skip_secret").(bool) {
		d.Set("secret", nil)
	} else {
		d.Set("secret", item.Secret)
	}
	d.Set("email", item.Email)
	d.Set("webhook_endpoint", item.WebhookEndpoint)
	d.Set("webhook_endpoint_base", item.WebhookEndpointBase)

	return nil
}

func resourceAlertsSourceUpdate(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	c := meta.(*client.Client)
	tflog.Trace(ctx, fmt.Sprintf("Updating AlertsSource: %s", d.Id()))

	s := &client.AlertsSource{}

	if d.HasChange("name") {
		s.Name = d.Get("name").(string)
	}
	if d.HasChange("source_type") {
		s.SourceType = d.Get("source_type").(string)
	}
	if d.HasChange("alert_urgency_id") {
		s.AlertUrgencyId = d.Get("alert_urgency_id").(string)
	}
	if d.HasChange("deduplicate_alerts_by_key") {
		s.DeduplicateAlertsByKey = tools.Bool(d.Get("deduplicate_alerts_by_key").(bool))
	}
	if d.HasChange("auto_resolve") {
		s.AutoResolve = tools.Bool(d.Get("auto_resolve").(bool))
	}
	if d.HasChange("deduplication_key_kind") {
		s.DeduplicationKeyKind = d.Get("deduplication_key_kind").(string)
	}
	if d.HasChange("deduplication_key_path") {
		s.DeduplicationKeyPath = d.Get("deduplication_key_path").(string)
	}
	if d.HasChange("deduplication_key_regexp") {
		s.DeduplicationKeyRegexp = d.Get("deduplication_key_regexp").(string)
	}

	if d.HasChange("owner_group_ids") {
		if value, ok := d.GetOk("owner_group_ids"); value != nil && ok {
			s.OwnerGroupIds = value.([]interface{})
		} else {
			s.OwnerGroupIds = []interface{}{}
		}
	}
	if d.HasChange("attach_owner_groups_to_alerts") {
		s.AttachOwnerGroupsToAlerts = tools.Bool(d.Get("attach_owner_groups_to_alerts").(bool))
	}
	if d.HasChange("enabled") {
		s.Enabled = tools.Bool(d.Get("enabled").(bool))
	}

	if d.HasChange("alert_template_attributes") {
		tps := d.Get("alert_template_attributes").([]interface{})
		for _, tpsi := range tps {
			s.AlertTemplateAttributes = tpsi.(map[string]interface{})
		}
	}

	if d.HasChange("alert_source_urgency_rules_attributes") {
		if value, ok := d.GetOk("alert_source_urgency_rules_attributes"); value != nil && ok {
			s.AlertSourceUrgencyRulesAttributes = value.([]interface{})
		} else {
			s.AlertSourceUrgencyRulesAttributes = []interface{}{}
		}
	}

	if d.HasChange("sourceable_attributes") {
		tps := d.Get("sourceable_attributes").([]interface{})
		for _, tpsi := range tps {
			s.SourceableAttributes = tpsi.(map[string]interface{})
		}
	}

	if d.HasChange("resolution_rule_attributes") {
		tps := d.Get("resolution_rule_attributes").([]interface{})
		for _, tpsi := range tps {
			s.ResolutionRuleAttributes = tpsi.(map[string]interface{})
		}
	}

	if d.HasChange("alert_source_fields_attributes") {
		if value, ok := d.GetOk("alert_source_fields_attributes"); value != nil && ok {
			s.AlertSourceFieldsAttributes = value.([]interface{})
		} else {
			s.AlertSourceFieldsAttributes = []interface{}{}
		}
	}

	if d.HasChange("status") {
		s.Status = d.Get("status").(string)
	}
	if d.HasChange("email") {
		s.Email = d.Get("email").(string)
	}
	if d.HasChange("webhook_endpoint") {
		s.WebhookEndpoint = d.Get("webhook_endpoint").(string)
	}

	// skip_secret is Terraform-only; skip the API call when it is the only change.
	if d.HasChangesExcept("skip_secret") {
		_, err := c.UpdateAlertsSource(d.Id(), s)
		if err != nil {
			return diag.Errorf("Error updating alerts_source: %s", err.Error())
		}
	}

	return resourceAlertsSourceRead(ctx, d, meta)
}

func resourceAlertsSourceDelete(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	c := meta.(*client.Client)
	tflog.Trace(ctx, fmt.Sprintf("Deleting AlertsSource: %s", d.Id()))

	err := c.DeleteAlertsSource(d.Id())
	if err != nil {
		// In the case of a NotFoundError, it means the resource may have been removed upstream.
		// We just remove it from the state.
		if errors.Is(err, client.NewNotFoundError("")) && !d.IsNewResource() {
			tflog.Warn(ctx, fmt.Sprintf("AlertsSource (%s) not found, removing from state", d.Id()))
			d.SetId("")
			return nil
		}
		return diag.Errorf("Error deleting alerts_source: %s", err.Error())
	}

	d.SetId("")

	return nil
}

func validateAlertsSourceAutoResolve(_ context.Context, d *schema.ResourceDiff, _ interface{}) error {
	config := d.GetRawConfig()
	if config.IsNull() || !d.NewValueKnown("source_type") {
		return nil
	}
	autoResolve := config.GetAttr("auto_resolve")
	if autoResolve.IsNull() || !autoResolve.IsKnown() || autoResolve.True() {
		return nil
	}
	if sourceType := d.Get("source_type").(string); sourceType != "cloud_watch" && sourceType != "generic_webhook" {
		return fmt.Errorf("auto_resolve can only be set to false on cloud_watch and generic_webhook alert sources, not %s", sourceType)
	}
	return nil
}
