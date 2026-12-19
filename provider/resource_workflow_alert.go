// Hand-maintained: workflow_alert is excluded from codegen (see tools/generate.js)
// because of:
//  1. Nested alert_payload_conditions schema
//  2. v5.5→v5.6 state upgrader
//  3. additional read logic for alert_field_conditions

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
	"github.com/rootlyhq/terraform-provider-rootly/v5/internal/diffsuppressfunc"
	"github.com/rootlyhq/terraform-provider-rootly/v5/internal/sdkutils"
	"github.com/rootlyhq/terraform-provider-rootly/v5/provider/stateupgrade"
	"github.com/rootlyhq/terraform-provider-rootly/v5/tools"
)

func resourceWorkflowAlert() *schema.Resource {
	return &schema.Resource{
		CreateContext: resourceWorkflowAlertCreate,
		ReadContext:   resourceWorkflowAlertRead,
		UpdateContext: resourceWorkflowAlertUpdate,
		DeleteContext: resourceWorkflowAlertDelete,
		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},
		SchemaVersion: 1,
		StateUpgraders: []schema.StateUpgrader{
			{
				Version: 0,
				Type:    stateupgrade.WorkflowAlertV0().CoreConfigSchema().ImpliedType(),
				Upgrade: stateupgrade.UpgradeWorkflowAlertV0ToV1,
			},
		},
		Schema: map[string]*schema.Schema{

			"name": &schema.Schema{
				Type:        schema.TypeString,
				Computed:    false,
				Required:    true,
				Optional:    false,
				Description: "The title of the workflow",
			},

			"slug": &schema.Schema{
				Type:             schema.TypeString,
				Computed:         true,
				Required:         false,
				Optional:         true,
				Description:      "The slug of the workflow",
				Deprecated:       "`slug` is derived from `name` and any configured value is ignored. It will become read-only in the next major version; remove it from your configuration.",
				DiffSuppressFunc: diffsuppressfunc.Skip,
			},

			"description": &schema.Schema{
				Type:        schema.TypeString,
				Computed:    true,
				Required:    false,
				Optional:    true,
				Description: "The description of the workflow",
			},

			"command": &schema.Schema{
				Type:        schema.TypeString,
				Computed:    true,
				Required:    false,
				Optional:    true,
				Description: "Workflow command",
			},

			"command_feedback_enabled": &schema.Schema{
				Type:        schema.TypeBool,
				Computed:    true,
				Required:    false,
				Optional:    true,
				Description: "This will notify you back when the workflow is starting. Value must be one of true or false",
			},

			"wait": &schema.Schema{
				Type:        schema.TypeString,
				Computed:    true,
				Required:    false,
				Optional:    true,
				Description: "Wait this duration before executing",
			},

			"repeat_every_duration": &schema.Schema{
				Type:        schema.TypeString,
				Computed:    true,
				Required:    false,
				Optional:    true,
				Description: "Repeat workflow every duration",
			},

			"repeat_condition_duration_since_first_run": &schema.Schema{
				Type:        schema.TypeString,
				Computed:    true,
				Required:    false,
				Optional:    true,
				Description: "The workflow will stop repeating if its runtime since it's first workflow run exceeds the duration set in this field",
			},

			"repeat_condition_number_of_repeats": &schema.Schema{
				Type:        schema.TypeInt,
				Computed:    true,
				Required:    false,
				Optional:    true,
				Description: "The workflow will stop repeating if the number of repeats exceeds the value set in this field",
			},

			"continuously_repeat": &schema.Schema{
				Type:        schema.TypeBool,
				Computed:    true,
				Required:    false,
				Optional:    true,
				Description: "When continuously repeat is true, repeat workflows aren't automatically stopped when conditions aren't met. This setting won't override your conditions set by repeat_condition_duration_since_first_run and repeat_condition_number_of_repeats parameters.. Value must be one of true or false",
			},

			"repeat_on": &schema.Schema{
				Type: schema.TypeList,
				Elem: &schema.Schema{
					Type: schema.TypeString,
				},
				DiffSuppressFunc: tools.EqualIgnoringOrder,
				Computed:         true,
				Required:         false,
				Optional:         true,
				Description:      "Repeat on weekdays. Value must be one of `S`, `M`, `T`, `W`, `R`, `F`, `U`.",
			},

			"enabled": &schema.Schema{
				Type:     schema.TypeBool,
				Default:  true,
				Optional: true,
			},

			"run_once_per_resource": &schema.Schema{
				Type:        schema.TypeBool,
				Computed:    true,
				Required:    false,
				Optional:    true,
				Description: "When true, the workflow runs at most once per incident. Later triggers on the same incident create a canceled run instead. Manual runs and repeats are not affected. Only applies to incident workflows. Value must be one of true or false",
			},

			"failure_notification_mode": &schema.Schema{
				Type:        schema.TypeString,
				Computed:    true,
				Required:    false,
				Optional:    true,
				Description: "Where failure notifications for this workflow are sent. `inherit` uses the account default channel, `custom` uses `failure_notification_channels`, `off` suppresses them. Value must be one of `inherit`, `custom`, `off`.",
			},

			"failure_notification_channels": &schema.Schema{
				Type:        schema.TypeList,
				Computed:    true,
				Required:    false,
				Optional:    true,
				Description: "Slack channels notified when a run of this workflow fails. Used when `failure_notification_mode` is `custom`.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"id": &schema.Schema{
							Type:        schema.TypeString,
							Required:    true,
							Description: "Slack channel ID. Liquid is allowed, for example `{{ incident.slack_channel_id }}` for the incident channel.",
						},
						"name": &schema.Schema{
							Type:        schema.TypeString,
							Required:    true,
							Description: "Slack channel name",
						},
					},
				},
			},

			"locked": &schema.Schema{
				Type:        schema.TypeBool,
				Computed:    true,
				Required:    false,
				Optional:    true,
				Description: "Restricts workflow edits to admins when turned on. Only admins can set this field.. Value must be one of true or false",
			},

			"position": &schema.Schema{
				Type:        schema.TypeInt,
				Computed:    true,
				Required:    false,
				Optional:    true,
				Description: "The order which the workflow should run with other workflows.",
			},

			"workflow_group_id": &schema.Schema{
				Type:        schema.TypeString,
				Computed:    true,
				Required:    false,
				Optional:    true,
				Description: "The group this workflow belongs to.",
			},

			"trigger_params": &schema.Schema{
				Type:     schema.TypeList,
				MinItems: 1,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{

						"trigger_type": &schema.Schema{
							Type:        schema.TypeString,
							Default:     "alert",
							Required:    false,
							Optional:    true,
							Description: "Value must be one of `alert`.",
						},

						"triggers": &schema.Schema{
							Type: schema.TypeList,
							Elem: &schema.Schema{
								Type: schema.TypeString,
							},
							DiffSuppressFunc: tools.EqualIgnoringOrder,
							Computed:         true,
							Required:         false,
							Optional:         true,
							Description:      "Actions that trigger the workflow. Value must be one of `alert_created`, `alert_status_updated`.",
						},

						"alert_condition": &schema.Schema{
							Type:        schema.TypeString,
							Default:     "ALL",
							Required:    false,
							Optional:    true,
							Description: "Value must be one of `ALL`, `ANY`, `NONE`.",
						},

						"alert_condition_source": &schema.Schema{
							Type:        schema.TypeString,
							Default:     "ANY",
							Required:    false,
							Optional:    true,
							Description: "Value must be one of `IS`, `IS NOT`, `ANY`, `CONTAINS`, `CONTAINS_ALL`, `CONTAINS_NONE`, `NONE`, `SET`, `UNSET`.",
						},

						"alert_condition_source_use_regexp": &schema.Schema{
							Type:        schema.TypeBool,
							Computed:    true,
							Required:    false,
							Optional:    true,
							Description: "Value must be one of true or false",
						},

						"alert_sources": &schema.Schema{
							Type: schema.TypeList,
							Elem: &schema.Schema{
								Type: schema.TypeString,
							},
							DiffSuppressFunc: tools.EqualIgnoringOrder,
							Computed:         true,
							Required:         false,
							Optional:         true,
							Description:      "",
						},

						"alert_condition_source_id": &schema.Schema{
							Type:        schema.TypeString,
							Default:     "ANY",
							Required:    false,
							Optional:    true,
							Description: "Value must be one of `IS`, `IS NOT`, `ANY`, `CONTAINS`, `CONTAINS_ALL`, `CONTAINS_NONE`, `NONE`, `SET`, `UNSET`.",
						},

						"alert_source_ids": &schema.Schema{
							Type: schema.TypeList,
							Elem: &schema.Schema{
								Type: schema.TypeString,
							},
							DiffSuppressFunc: tools.EqualIgnoringOrder,
							Computed:         true,
							Required:         false,
							Optional:         true,
							Description:      "IDs of the alert sources the alert must come from. Use alert_sources to match on source type instead.",
						},

						"alert_condition_label": &schema.Schema{
							Type:        schema.TypeString,
							Default:     "ANY",
							Required:    false,
							Optional:    true,
							Description: "Value must be one of `IS`, `IS NOT`, `ANY`, `CONTAINS`, `CONTAINS_ALL`, `CONTAINS_NONE`, `NONE`, `SET`, `UNSET`.",
						},

						"alert_condition_label_use_regexp": &schema.Schema{
							Type:        schema.TypeBool,
							Computed:    true,
							Required:    false,
							Optional:    true,
							Description: "Value must be one of true or false",
						},

						"alert_condition_status": &schema.Schema{
							Type:        schema.TypeString,
							Default:     "ANY",
							Required:    false,
							Optional:    true,
							Description: "Value must be one of `IS`, `IS NOT`, `ANY`, `CONTAINS`, `CONTAINS_ALL`, `CONTAINS_NONE`, `NONE`, `SET`, `UNSET`.",
						},

						"alert_condition_status_use_regexp": &schema.Schema{
							Type:        schema.TypeBool,
							Computed:    true,
							Required:    false,
							Optional:    true,
							Description: "Value must be one of true or false",
						},

						"alert_statuses": &schema.Schema{
							Type: schema.TypeList,
							Elem: &schema.Schema{
								Type: schema.TypeString,
							},
							DiffSuppressFunc: tools.EqualIgnoringOrder,
							Computed:         true,
							Required:         false,
							Optional:         true,
							Description:      "",
						},

						"alert_labels": &schema.Schema{
							Type: schema.TypeList,
							Elem: &schema.Schema{
								Type: schema.TypeString,
							},
							DiffSuppressFunc: tools.EqualIgnoringOrder,
							Computed:         true,
							Required:         false,
							Optional:         true,
							Description:      "",
						},

						"alert_condition_urgency": &schema.Schema{
							Type:        schema.TypeString,
							Default:     "ANY",
							Required:    false,
							Optional:    true,
							Description: "Value must be one of `IS`, `IS NOT`, `ANY`, `CONTAINS`, `CONTAINS_ALL`, `CONTAINS_NONE`, `NONE`, `SET`, `UNSET`.",
						},

						"alert_condition_group_status": &schema.Schema{
							Type:        schema.TypeString,
							Default:     "ANY",
							Required:    false,
							Optional:    true,
							Description: "Requires alert grouping on alert creation and on-call seats. Ignored otherwise. Value must be one of `IS`, `IS NOT`, `ANY`, `CONTAINS`, `CONTAINS_ALL`, `CONTAINS_NONE`, `NONE`, `SET`, `UNSET`.",
						},

						"alert_condition_group_status_use_regexp": &schema.Schema{
							Type:        schema.TypeBool,
							Computed:    true,
							Required:    false,
							Optional:    true,
							Description: "Value must be one of true or false",
						},

						"alert_group_statuses": &schema.Schema{
							Type: schema.TypeList,
							Elem: &schema.Schema{
								Type: schema.TypeString,
							},
							DiffSuppressFunc: tools.EqualIgnoringOrder,
							Computed:         true,
							Required:         false,
							Optional:         true,
							Description:      "Grouping states the alert must match. `ungrouped` is shown as standalone in the workflow editor. Value must be one of `leader`, `member`, `ungrouped`.",
						},

						"alert_urgency_ids": &schema.Schema{
							Type: schema.TypeList,
							Elem: &schema.Schema{
								Type: schema.TypeString,
							},
							DiffSuppressFunc: tools.EqualIgnoringOrder,
							Computed:         true,
							Required:         false,
							Optional:         true,
							Description:      "",
						},

						"alert_condition_payload": &schema.Schema{
							Type:        schema.TypeString,
							Default:     "ANY",
							Required:    false,
							Optional:    true,
							Description: "Value must be one of `IS`, `IS NOT`, `ANY`, `CONTAINS`, `CONTAINS_ALL`, `CONTAINS_NONE`, `NONE`, `SET`, `UNSET`.",
						},

						"alert_condition_payload_use_regexp": &schema.Schema{
							Type:        schema.TypeBool,
							Computed:    true,
							Required:    false,
							Optional:    true,
							Description: "Value must be one of true or false",
						},

						"alert_payload": &schema.Schema{
							Type: schema.TypeList,
							Elem: &schema.Schema{
								Type: schema.TypeString,
							},
							DiffSuppressFunc: tools.EqualIgnoringOrder,
							Computed:         true,
							Required:         false,
							Optional:         true,
							Description:      "",
						},

						"alert_query_payload": &schema.Schema{
							Type:        schema.TypeString,
							Computed:    true,
							Required:    false,
							Optional:    true,
							Description: "You can use jsonpath syntax. eg: $.incident.teams[*]",
						},

						"alert_field_conditions": &schema.Schema{
							Type:        schema.TypeList,
							Computed:    true,
							Required:    false,
							Optional:    true,
							Description: "",
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"alert_field_id": &schema.Schema{
										Type:        schema.TypeString,
										Required:    true,
										Description: "The ID of the alert field.",
									},
									"condition_type": &schema.Schema{
										Type:         schema.TypeString,
										Required:     true,
										Description:  "Value must be one of `IS`, `IS NOT`, `ANY`, `CONTAINS`, `CONTAINS_ALL`, `CONTAINS_NONE`, `NONE`, `SET`, `UNSET`.",
										ValidateFunc: validation.StringInSlice([]string{"IS", "IS NOT", "ANY", "CONTAINS", "CONTAINS_ALL", "CONTAINS_NONE", "NONE", "SET", "UNSET"}, false),
									},
									"values": &schema.Schema{
										Type:     schema.TypeList,
										Optional: true,
										Elem: &schema.Schema{
											Type: schema.TypeString,
										},
									},
								},
							},
						},

						"alert_payload_conditions": &schema.Schema{
							Type:     schema.TypeList,
							Optional: true,
							Computed: true,
							MaxItems: 1,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"logic": {
										Type:        schema.TypeString,
										Optional:    true,
										Default:     "ALL",
										Description: "Logic operator for conditions. Value must be one of `ALL` or `ANY`.",
									},
									"conditions": {
										Type:     schema.TypeList,
										Optional: true,
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"query": {
													Type:        schema.TypeString,
													Required:    true,
													Description: "JSONPath query. eg: $.commonLabels.namespace",
												},
												"operator": {
													Type:        schema.TypeString,
													Required:    true,
													Description: "Value must be one of `IS`, `IS NOT`, `CONTAINS`, `CONTAINS_ALL`, `CONTAINS_NONE`, `SET`, `UNSET`.",
												},
												"values": {
													Type:     schema.TypeList,
													Required: true,
													Elem: &schema.Schema{
														Type: schema.TypeString,
													},
												},
												"use_regexp": {
													Type:     schema.TypeBool,
													Optional: true,
													Default:  false,
												},
											},
										},
									},
								},
							},
						},
					},
				},
				Computed: true,
				Optional: true,
			},

			"environment_ids": &schema.Schema{
				Type: schema.TypeList,
				Elem: &schema.Schema{
					Type: schema.TypeString,
				},
				DiffSuppressFunc: tools.EqualIgnoringOrder,
				Computed:         true,
				Required:         false,
				Optional:         true,
				Description:      "",
			},

			"severity_ids": &schema.Schema{
				Type: schema.TypeList,
				Elem: &schema.Schema{
					Type: schema.TypeString,
				},
				DiffSuppressFunc: tools.EqualIgnoringOrder,
				Computed:         true,
				Required:         false,
				Optional:         true,
				Description:      "",
			},

			"incident_type_ids": &schema.Schema{
				Type: schema.TypeList,
				Elem: &schema.Schema{
					Type: schema.TypeString,
				},
				DiffSuppressFunc: tools.EqualIgnoringOrder,
				Computed:         true,
				Required:         false,
				Optional:         true,
				Description:      "",
			},

			"incident_role_ids": &schema.Schema{
				Type: schema.TypeList,
				Elem: &schema.Schema{
					Type: schema.TypeString,
				},
				DiffSuppressFunc: tools.EqualIgnoringOrder,
				Computed:         true,
				Required:         false,
				Optional:         true,
				Description:      "",
			},

			"service_ids": &schema.Schema{
				Type: schema.TypeList,
				Elem: &schema.Schema{
					Type: schema.TypeString,
				},
				DiffSuppressFunc: tools.EqualIgnoringOrder,
				Computed:         true,
				Required:         false,
				Optional:         true,
				Description:      "",
			},

			"functionality_ids": &schema.Schema{
				Type: schema.TypeList,
				Elem: &schema.Schema{
					Type: schema.TypeString,
				},
				DiffSuppressFunc: tools.EqualIgnoringOrder,
				Computed:         true,
				Required:         false,
				Optional:         true,
				Description:      "",
			},

			"group_ids": &schema.Schema{
				Type: schema.TypeList,
				Elem: &schema.Schema{
					Type: schema.TypeString,
				},
				DiffSuppressFunc: tools.EqualIgnoringOrder,
				Computed:         true,
				Required:         false,
				Optional:         true,
				Description:      "",
			},

			"group_assignment_ids": &schema.Schema{
				Type: schema.TypeList,
				Elem: &schema.Schema{
					Type: schema.TypeString,
				},
				DiffSuppressFunc: tools.EqualIgnoringOrder,
				Computed:         true,
				Required:         false,
				Optional:         true,
				Description:      "Owning team IDs. Requires team-scoped workflows.",
			},

			"cause_ids": &schema.Schema{
				Type: schema.TypeList,
				Elem: &schema.Schema{
					Type: schema.TypeString,
				},
				DiffSuppressFunc: tools.EqualIgnoringOrder,
				Computed:         true,
				Required:         false,
				Optional:         true,
				Description:      "",
			},

			"sub_status_ids": &schema.Schema{
				Type: schema.TypeList,
				Elem: &schema.Schema{
					Type: schema.TypeString,
				},
				DiffSuppressFunc: tools.EqualIgnoringOrder,
				Computed:         true,
				Required:         false,
				Optional:         true,
				Description:      "",
			},
		},
	}
}

func resourceWorkflowAlertCreate(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	c := meta.(*client.Client)

	tflog.Trace(ctx, fmt.Sprintf("Creating WorkflowAlert"))

	s := &client.Workflow{}

	if value, ok := d.GetOkExists("name"); ok {
		s.Name = value.(string)
	}
	if value, ok := d.GetOkExists("description"); ok {
		s.Description = value.(string)
	}
	if value, ok := d.GetOkExists("command"); ok {
		s.Command = value.(string)
	}
	if value, ok := d.GetOkExists("command_feedback_enabled"); ok {
		s.CommandFeedbackEnabled = tools.Bool(value.(bool))
	}
	if value, ok := d.GetOkExists("wait"); ok {
		s.Wait = value.(string)
	}
	if value, ok := d.GetOkExists("repeat_every_duration"); ok {
		s.RepeatEveryDuration = value.(string)
	}
	if value, ok := d.GetOkExists("repeat_condition_duration_since_first_run"); ok {
		s.RepeatConditionDurationSinceFirstRun = value.(string)
	}
	if value, ok := d.GetOkExists("repeat_condition_number_of_repeats"); ok {
		s.RepeatConditionNumberOfRepeats = value.(int)
	}
	if value, ok := d.GetOkExists("continuously_repeat"); ok {
		s.ContinuouslyRepeat = tools.Bool(value.(bool))
	}
	if value, ok := d.GetOkExists("repeat_on"); ok {
		s.RepeatOn = value.([]interface{})
	}
	if value, ok := d.GetOkExists("enabled"); ok {
		s.Enabled = tools.Bool(value.(bool))
	}
	if value, ok := d.GetOkExists("run_once_per_resource"); ok {
		s.RunOncePerResource = tools.Bool(value.(bool))
	}
	if value, ok := d.GetOkExists("failure_notification_mode"); ok {
		s.FailureNotificationMode = value.(string)
	}
	if value, ok := d.GetOkExists("failure_notification_channels"); ok {
		s.FailureNotificationChannels = value.([]interface{})
	}
	if value, ok := d.GetOkExists("locked"); ok {
		s.Locked = tools.Bool(value.(bool))
	}
	if value, ok := d.GetOkExists("position"); ok {
		s.Position = value.(int)
	}
	if value, ok := d.GetOkExists("workflow_group_id"); ok {
		s.WorkflowGroupId = value.(string)
	}
	if value, ok := d.GetOkExists("trigger_params"); ok {
		tp := value.([]interface{})[0].(map[string]interface{})
		if apc, ok := tp["alert_payload_conditions"]; ok && apc != nil {
			if apcList, ok := apc.([]interface{}); ok && len(apcList) > 0 {
				tp["alert_payload_conditions"] = apcList[0]
			}
		}
		s.TriggerParams = tp
	}
	if value, ok := d.GetOkExists("environment_ids"); ok {
		s.EnvironmentIds = value.([]interface{})
	}
	if value, ok := d.GetOkExists("severity_ids"); ok {
		s.SeverityIds = value.([]interface{})
	}
	if value, ok := d.GetOkExists("incident_type_ids"); ok {
		s.IncidentTypeIds = value.([]interface{})
	}
	if value, ok := d.GetOkExists("incident_role_ids"); ok {
		s.IncidentRoleIds = value.([]interface{})
	}
	if value, ok := d.GetOkExists("service_ids"); ok {
		s.ServiceIds = value.([]interface{})
	}
	if value, ok := d.GetOkExists("functionality_ids"); ok {
		s.FunctionalityIds = value.([]interface{})
	}
	if value, ok := d.GetOkExists("group_ids"); ok {
		s.GroupIds = value.([]interface{})
	}
	if value, ok := d.GetOkExists("group_assignment_ids"); ok {
		s.GroupAssignmentIds = value.([]interface{})
	}
	if value, ok := d.GetOkExists("cause_ids"); ok {
		s.CauseIds = value.([]interface{})
	}
	if value, ok := d.GetOkExists("sub_status_ids"); ok {
		s.SubStatusIds = value.([]interface{})
	}

	res, err := c.CreateWorkflow(s)
	if err != nil {
		return diag.Errorf("Error creating workflow_alert: %s", err.Error())
	}

	d.SetId(res.ID)
	tflog.Trace(ctx, fmt.Sprintf("created a workflow_alert resource: %s", d.Id()))

	return resourceWorkflowAlertRead(ctx, d, meta)
}

func resourceWorkflowAlertRead(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	c := meta.(*client.Client)
	tflog.Trace(ctx, fmt.Sprintf("Reading WorkflowAlert: %s", d.Id()))

	item, err := c.GetWorkflow(d.Id())
	if err != nil {
		// In the case of a NotFoundError, it means the resource may have been removed upstream
		// We just remove it from the state.
		if errors.Is(err, client.NewNotFoundError("")) && !d.IsNewResource() {
			tflog.Warn(ctx, fmt.Sprintf("WorkflowAlert (%s) not found, removing from state", d.Id()))
			d.SetId("")
			return nil
		}

		return diag.Errorf("Error reading workflow_alert: %s", d.Id())
	}

	d.Set("name", item.Name)
	d.Set("slug", item.Slug)
	d.Set("description", item.Description)
	d.Set("command", item.Command)
	d.Set("command_feedback_enabled", item.CommandFeedbackEnabled)
	d.Set("wait", item.Wait)
	d.Set("repeat_every_duration", item.RepeatEveryDuration)
	d.Set("repeat_condition_duration_since_first_run", item.RepeatConditionDurationSinceFirstRun)
	d.Set("repeat_condition_number_of_repeats", item.RepeatConditionNumberOfRepeats)
	d.Set("continuously_repeat", item.ContinuouslyRepeat)
	d.Set("repeat_on", item.RepeatOn)
	d.Set("enabled", item.Enabled)
	d.Set("run_once_per_resource", item.RunOncePerResource)
	d.Set("failure_notification_mode", item.FailureNotificationMode)
	d.Set("failure_notification_channels", item.FailureNotificationChannels)
	d.Set("locked", item.Locked)
	d.Set("position", item.Position)
	d.Set("workflow_group_id", item.WorkflowGroupId)

	tp := item.TriggerParams
	if tp != nil {
		stateupgrade.CoerceAlertPayloadConditions(ctx, tp)

		afc, err := c.GetWorkflowAlertFieldConditions(d.Id())
		if err != nil {
			return diag.Errorf("Error reading workflow_alert alert_field_conditions: %s", err.Error())
		}
		tp["alert_field_conditions"] = afc
	}
	// Prevent panic when new attributes are added to `trigger_params`.
	triggerParamsSchema := resourceWorkflowAlert().Schema["trigger_params"].Elem.(*schema.Resource).Schema
	safeTriggerParams := sdkutils.FilterToSchema(tp, triggerParamsSchema)
	d.Set("trigger_params", []interface{}{safeTriggerParams})

	d.Set("environment_ids", item.EnvironmentIds)
	d.Set("severity_ids", item.SeverityIds)
	d.Set("incident_type_ids", item.IncidentTypeIds)
	d.Set("incident_role_ids", item.IncidentRoleIds)
	d.Set("service_ids", item.ServiceIds)
	d.Set("functionality_ids", item.FunctionalityIds)
	d.Set("group_ids", item.GroupIds)
	d.Set("group_assignment_ids", item.GroupAssignmentIds)
	d.Set("cause_ids", item.CauseIds)
	d.Set("sub_status_ids", item.SubStatusIds)

	return nil
}

func resourceWorkflowAlertUpdate(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	c := meta.(*client.Client)
	tflog.Trace(ctx, fmt.Sprintf("Updating WorkflowAlert: %s", d.Id()))

	s := &client.Workflow{}

	if d.HasChange("name") {
		s.Name = d.Get("name").(string)
	}
	if d.HasChange("description") {
		s.Description = d.Get("description").(string)
	}
	if d.HasChange("command") {
		s.Command = d.Get("command").(string)
	}
	if d.HasChange("command_feedback_enabled") {
		s.CommandFeedbackEnabled = tools.Bool(d.Get("command_feedback_enabled").(bool))
	}
	if d.HasChange("wait") {
		s.Wait = d.Get("wait").(string)
	}
	if d.HasChange("repeat_every_duration") {
		s.RepeatEveryDuration = d.Get("repeat_every_duration").(string)
	}
	if d.HasChange("repeat_condition_duration_since_first_run") {
		s.RepeatConditionDurationSinceFirstRun = d.Get("repeat_condition_duration_since_first_run").(string)
	}
	if d.HasChange("repeat_condition_number_of_repeats") {
		s.RepeatConditionNumberOfRepeats = d.Get("repeat_condition_number_of_repeats").(int)
	}
	if d.HasChange("continuously_repeat") {
		s.ContinuouslyRepeat = tools.Bool(d.Get("continuously_repeat").(bool))
	}
	if d.HasChange("repeat_on") {
		s.RepeatOn = d.Get("repeat_on").([]interface{})
	}
	if d.HasChange("enabled") {
		s.Enabled = tools.Bool(d.Get("enabled").(bool))
	}
	if d.HasChange("run_once_per_resource") {
		s.RunOncePerResource = tools.Bool(d.Get("run_once_per_resource").(bool))
	}
	if d.HasChange("failure_notification_mode") {
		s.FailureNotificationMode = d.Get("failure_notification_mode").(string)
	}
	if d.HasChange("failure_notification_channels") {
		s.FailureNotificationChannels = d.Get("failure_notification_channels").([]interface{})
	}
	if d.HasChange("locked") {
		s.Locked = tools.Bool(d.Get("locked").(bool))
	}
	if d.HasChange("position") {
		s.Position = d.Get("position").(int)
	}
	if d.HasChange("workflow_group_id") {
		s.WorkflowGroupId = d.Get("workflow_group_id").(string)
	}

	if d.HasChange("trigger_params") {
		tps := d.Get("trigger_params").([]interface{})
		for _, tpsi := range tps {
			tp := tpsi.(map[string]interface{})
			if apc, ok := tp["alert_payload_conditions"]; ok && apc != nil {
				if apcList, ok := apc.([]interface{}); ok && len(apcList) > 0 {
					tp["alert_payload_conditions"] = apcList[0]
				}
			}
			s.TriggerParams = tp
		}
	}
	if d.HasChange("environment_ids") {
		s.EnvironmentIds = d.Get("environment_ids").([]interface{})
	}
	if d.HasChange("severity_ids") {
		s.SeverityIds = d.Get("severity_ids").([]interface{})
	}
	if d.HasChange("incident_type_ids") {
		s.IncidentTypeIds = d.Get("incident_type_ids").([]interface{})
	}
	if d.HasChange("incident_role_ids") {
		s.IncidentRoleIds = d.Get("incident_role_ids").([]interface{})
	}
	if d.HasChange("service_ids") {
		s.ServiceIds = d.Get("service_ids").([]interface{})
	}
	if d.HasChange("functionality_ids") {
		s.FunctionalityIds = d.Get("functionality_ids").([]interface{})
	}
	if d.HasChange("group_ids") {
		s.GroupIds = d.Get("group_ids").([]interface{})
	}
	if d.HasChange("group_assignment_ids") {
		s.GroupAssignmentIds = d.Get("group_assignment_ids").([]interface{})
	}
	if d.HasChange("cause_ids") {
		s.CauseIds = d.Get("cause_ids").([]interface{})
	}
	if d.HasChange("sub_status_ids") {
		s.SubStatusIds = d.Get("sub_status_ids").([]interface{})
	}

	_, err := c.UpdateWorkflow(d.Id(), s)
	if err != nil {
		return diag.Errorf("Error updating workflow_alert: %s", err.Error())
	}

	return resourceWorkflowAlertRead(ctx, d, meta)
}

func resourceWorkflowAlertDelete(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	c := meta.(*client.Client)
	tflog.Trace(ctx, fmt.Sprintf("Deleting WorkflowAlert: %s", d.Id()))

	err := c.DeleteWorkflow(d.Id())
	if err != nil {
		// In the case of a NotFoundError, it means the resource may have been removed upstream.
		// We just remove it from the state.
		if errors.Is(err, client.NewNotFoundError("")) && !d.IsNewResource() {
			tflog.Warn(ctx, fmt.Sprintf("WorkflowAlert (%s) not found, removing from state", d.Id()))
			d.SetId("")
			return nil
		}
		return diag.Errorf("Error deleting workflow_alert: %s", err.Error())
	}

	d.SetId("")

	return nil
}
