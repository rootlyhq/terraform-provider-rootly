package provider

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	"github.com/rootlyhq/terraform-provider-rootly/v5/client"
	"github.com/rootlyhq/terraform-provider-rootly/v5/internal/diffsuppressfunc"
	"github.com/rootlyhq/terraform-provider-rootly/v5/tools"
)

func resourceTeam() *schema.Resource {
	return &schema.Resource{
		CreateContext: resourceTeamCreate,
		ReadContext:   resourceTeamRead,
		UpdateContext: resourceTeamUpdate,
		DeleteContext: resourceTeamDelete,
		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},
		CustomizeDiff: validateTeamAdminIdsInUserIds,
		Schema: map[string]*schema.Schema{

			"name": &schema.Schema{
				Type:        schema.TypeString,
				Computed:    false,
				Required:    true,
				Optional:    false,
				Sensitive:   false,
				ForceNew:    false,
				WriteOnly:   false,
				Description: "The name of the team",
			},

			"slug": &schema.Schema{
				Type:             schema.TypeString,
				Computed:         true,
				Required:         false,
				Optional:         true,
				Sensitive:        false,
				ForceNew:         false,
				WriteOnly:        false,
				Description:      "",
				Deprecated:       "`slug` is derived from `name` and any configured value is ignored. It will become read-only in the next major version; remove it from your configuration.",
				DiffSuppressFunc: diffsuppressfunc.Skip,
			},

			"description": &schema.Schema{
				Type:        schema.TypeString,
				Computed:    true,
				Required:    false,
				Optional:    true,
				Sensitive:   false,
				ForceNew:    false,
				WriteOnly:   false,
				Description: "The description of the team",
			},

			"notify_emails": &schema.Schema{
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
				Description:      "Emails to attach to the team",
			},

			"color": &schema.Schema{
				Type:        schema.TypeString,
				Computed:    true,
				Required:    false,
				Optional:    true,
				Sensitive:   false,
				ForceNew:    false,
				WriteOnly:   false,
				Description: "The hex color of the team",
			},

			"position": &schema.Schema{
				Type:        schema.TypeInt,
				Computed:    true,
				Required:    false,
				Optional:    true,
				Sensitive:   false,
				ForceNew:    false,
				WriteOnly:   false,
				Description: "Position of the team",
			},

			"backstage_id": &schema.Schema{
				Type:        schema.TypeString,
				Computed:    true,
				Required:    false,
				Optional:    true,
				Sensitive:   false,
				ForceNew:    false,
				WriteOnly:   false,
				Description: "The Backstage entity id associated to this team. eg: :namespace/:kind/:entity_name",
			},

			"external_id": &schema.Schema{
				Type:        schema.TypeString,
				Computed:    true,
				Required:    false,
				Optional:    true,
				Sensitive:   false,
				ForceNew:    false,
				WriteOnly:   false,
				Description: "The external id associated to this team",
			},

			"pagerduty_id": &schema.Schema{
				Type:        schema.TypeString,
				Computed:    true,
				Required:    false,
				Optional:    true,
				Sensitive:   false,
				ForceNew:    false,
				WriteOnly:   false,
				Description: "The PagerDuty group id associated to this team",
			},

			"pagerduty_service_id": &schema.Schema{
				Type:        schema.TypeString,
				Computed:    true,
				Required:    false,
				Optional:    true,
				Sensitive:   false,
				ForceNew:    false,
				WriteOnly:   false,
				Description: "The PagerDuty service id associated to this team",
			},

			"opsgenie_id": &schema.Schema{
				Type:        schema.TypeString,
				Computed:    true,
				Required:    false,
				Optional:    true,
				Sensitive:   false,
				ForceNew:    false,
				WriteOnly:   false,
				Description: "The Opsgenie group id associated to this team",
			},

			"victor_ops_id": &schema.Schema{
				Type:        schema.TypeString,
				Computed:    true,
				Required:    false,
				Optional:    true,
				Sensitive:   false,
				ForceNew:    false,
				WriteOnly:   false,
				Description: "The VictorOps group id associated to this team",
			},

			"pagertree_id": &schema.Schema{
				Type:        schema.TypeString,
				Computed:    true,
				Required:    false,
				Optional:    true,
				Sensitive:   false,
				ForceNew:    false,
				WriteOnly:   false,
				Description: "The PagerTree group id associated to this team",
			},

			"cortex_id": &schema.Schema{
				Type:        schema.TypeString,
				Computed:    true,
				Required:    false,
				Optional:    true,
				Sensitive:   false,
				ForceNew:    false,
				WriteOnly:   false,
				Description: "The Cortex group id associated to this team",
			},

			"service_now_ci_sys_id": &schema.Schema{
				Type:        schema.TypeString,
				Computed:    true,
				Required:    false,
				Optional:    true,
				Sensitive:   false,
				ForceNew:    false,
				WriteOnly:   false,
				Description: "The Service Now CI sys id associated to this team",
			},

			"user_ids": &schema.Schema{
				Type: schema.TypeList,
				Elem: &schema.Schema{
					Type: schema.TypeInt,
				},
				DiffSuppressFunc: tools.EqualIgnoringOrder,
				Computed:         true,
				Required:         false,
				Optional:         true,
				Sensitive:        false,
				ForceNew:         false,
				WriteOnly:        false,
				Description:      "The user ids of the members of this team.",
			},

			"admin_ids": &schema.Schema{
				Type: schema.TypeList,
				Elem: &schema.Schema{
					Type: schema.TypeInt,
				},
				DiffSuppressFunc: tools.EqualIgnoringOrder,
				Computed:         true,
				Required:         false,
				Optional:         true,
				Sensitive:        false,
				ForceNew:         false,
				WriteOnly:        false,
				Description:      "The user ids of the admins of this team. These users must also be present in user_ids attribute.",
			},

			"alert_urgency_id": &schema.Schema{
				Type:        schema.TypeString,
				Computed:    true,
				Required:    false,
				Optional:    true,
				Sensitive:   false,
				ForceNew:    false,
				WriteOnly:   false,
				Description: "The alert urgency id of the team",
			},

			"slack_channels": &schema.Schema{
				Type:             schema.TypeList,
				Computed:         false,
				Required:         false,
				Optional:         true,
				Sensitive:        false,
				ForceNew:         false,
				WriteOnly:        false,
				Description:      "Slack Channels associated with this team",
				DiffSuppressFunc: tools.EqualIgnoringOrderAndFields([]string{"id"}),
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
							Description: "Slack channel ID",
						},

						"name": &schema.Schema{
							Type:             schema.TypeString,
							Computed:         true,
							Required:         false,
							Optional:         true,
							Sensitive:        false,
							ForceNew:         false,
							WriteOnly:        false,
							Description:      "Slack channel name. Rootly looks it up from `id`, so any configured value is ignored. It will become read-only in the next major version.",
							ValidateDiagFunc: warnTeamSlackChannelName,
						},
					},
				},
			},

			"slack_aliases": &schema.Schema{
				Type:             schema.TypeList,
				Computed:         false,
				Required:         false,
				Optional:         true,
				Sensitive:        false,
				ForceNew:         false,
				WriteOnly:        false,
				Description:      "Slack Aliases associated with this team",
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
							Description: "Slack alias ID",
						},

						"name": &schema.Schema{
							Type:        schema.TypeString,
							Computed:    true,
							Required:    false,
							Optional:    true,
							Sensitive:   false,
							ForceNew:    false,
							WriteOnly:   false,
							Description: "Slack alias name",
						},
					},
				},
			},

			"alert_broadcast_enabled": &schema.Schema{
				Type:        schema.TypeBool,
				Computed:    true,
				Required:    false,
				Optional:    true,
				Sensitive:   false,
				ForceNew:    false,
				WriteOnly:   false,
				Description: "Enable alerts to be broadcasted to a specific channel. Value must be one of true or false",
			},

			"alert_broadcast_channel": &schema.Schema{
				Type:        schema.TypeList,
				Computed:    true,
				Required:    false,
				Optional:    true,
				Sensitive:   false,
				ForceNew:    false,
				WriteOnly:   false,
				Description: "Map must contain two fields, `id` and `name`. Slack channel to broadcast alerts to. To clear, supply an empty block `alert_broadcast_channel {}`.",
				MinItems:    0,
				MaxItems:    1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{

						"id": &schema.Schema{
							Type:        schema.TypeString,
							Computed:    false,
							Required:    false,
							Optional:    true,
							Sensitive:   false,
							ForceNew:    false,
							WriteOnly:   false,
							Description: "Slack channel ID",
						},

						"name": &schema.Schema{
							Type:        schema.TypeString,
							Computed:    false,
							Required:    false,
							Optional:    true,
							Sensitive:   false,
							ForceNew:    false,
							WriteOnly:   false,
							Description: "Slack channel name",
						},
					},
				},
			},

			"incident_broadcast_enabled": &schema.Schema{
				Type:        schema.TypeBool,
				Computed:    true,
				Required:    false,
				Optional:    true,
				Sensitive:   false,
				ForceNew:    false,
				WriteOnly:   false,
				Description: "Enable incidents to be broadcasted to a specific channel. Value must be one of true or false",
			},

			"incident_broadcast_channel": &schema.Schema{
				Type:        schema.TypeList,
				Computed:    true,
				Required:    false,
				Optional:    true,
				Sensitive:   false,
				ForceNew:    false,
				WriteOnly:   false,
				Description: "Map must contain two fields, `id` and `name`. Slack channel to broadcast incidents to",
				MinItems:    0,
				MaxItems:    1,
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
							Description: "Slack channel ID",
						},

						"name": &schema.Schema{
							Type:        schema.TypeString,
							Computed:    true,
							Required:    false,
							Optional:    true,
							Sensitive:   false,
							ForceNew:    false,
							WriteOnly:   false,
							Description: "Slack channel name",
						},
					},
				},
			},

			"auto_add_members_when_attached": &schema.Schema{
				Type:        schema.TypeBool,
				Computed:    true,
				Required:    false,
				Optional:    true,
				Sensitive:   false,
				ForceNew:    false,
				WriteOnly:   false,
				Description: "Auto add members to incident channel when team is attached. Value must be one of true or false",
			},

			"sync_members_with_slack_aliases": &schema.Schema{
				Type:        schema.TypeBool,
				Computed:    true,
				Required:    false,
				Optional:    true,
				Sensitive:   false,
				ForceNew:    false,
				WriteOnly:   false,
				Description: "Mirror team membership changes to the Slack user groups listed in `slack_aliases`. Only takes effect when the Slack user group sync feature is enabled for the organization. Value must be one of true or false",
			},

			"schedule_override_policy": &schema.Schema{
				Type:         schema.TypeString,
				Computed:     true,
				Required:     false,
				Optional:     true,
				Sensitive:    false,
				ForceNew:     false,
				WriteOnly:    false,
				Description:  "Who can create and update overrides for schedules owned by this team: `everyone` in the organization, only team `members`, or only team `admins`. Users still need override permission from their on-call role. Only available when the team-level schedule override policy feature is enabled for the organization. Value must be one of `everyone`, `members`, `admins`.",
				ValidateFunc: validation.StringInSlice([]string{"everyone", "members", "admins"}, false),
			},

			"properties": &schema.Schema{
				Type:             schema.TypeList,
				Computed:         false,
				Required:         false,
				Optional:         true,
				Sensitive:        false,
				ForceNew:         false,
				WriteOnly:        false,
				Description:      "Array of property values for this team.",
				DiffSuppressFunc: tools.EqualIgnoringOrder,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{

						"catalog_property_id": &schema.Schema{
							Type:        schema.TypeString,
							Computed:    true,
							Required:    false,
							Optional:    true,
							Sensitive:   false,
							ForceNew:    false,
							WriteOnly:   false,
							Description: "Catalog property ID",
						},

						"value": &schema.Schema{
							Type:        schema.TypeString,
							Computed:    true,
							Required:    false,
							Optional:    true,
							Sensitive:   false,
							ForceNew:    false,
							WriteOnly:   false,
							Description: "The property value",
						},
					},
				},
			},
		},
	}
}

func resourceTeamCreate(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	c := meta.(*client.Client)

	tflog.Trace(ctx, fmt.Sprintf("Creating Team"))

	s := &client.Team{}

	if value, ok := d.GetOkExists("name"); ok {
		s.Name = value.(string)
	}
	if value, ok := d.GetOkExists("description"); ok {
		s.Description = value.(string)
	}
	if value, ok := d.GetOkExists("notify_emails"); ok {
		s.NotifyEmails = value.([]interface{})
	}
	if value, ok := d.GetOkExists("color"); ok {
		s.Color = value.(string)
	}
	if value, ok := d.GetOkExists("position"); ok {
		s.Position = value.(int)
	}
	if value, ok := d.GetOkExists("backstage_id"); ok {
		s.BackstageId = value.(string)
	}
	if value, ok := d.GetOkExists("external_id"); ok {
		s.ExternalId = value.(string)
	}
	if value, ok := d.GetOkExists("pagerduty_id"); ok {
		s.PagerdutyId = value.(string)
	}
	if value, ok := d.GetOkExists("pagerduty_service_id"); ok {
		s.PagerdutyServiceId = value.(string)
	}
	if value, ok := d.GetOkExists("opsgenie_id"); ok {
		s.OpsgenieId = value.(string)
	}
	if value, ok := d.GetOkExists("victor_ops_id"); ok {
		s.VictorOpsId = value.(string)
	}
	if value, ok := d.GetOkExists("pagertree_id"); ok {
		s.PagertreeId = value.(string)
	}
	if value, ok := d.GetOkExists("cortex_id"); ok {
		s.CortexId = value.(string)
	}
	if value, ok := d.GetOkExists("service_now_ci_sys_id"); ok {
		s.ServiceNowCiSysId = value.(string)
	}
	if value, ok := d.GetOkExists("user_ids"); ok {
		s.UserIds = value.([]interface{})
	}
	if value, ok := d.GetOkExists("admin_ids"); ok {
		s.AdminIds = value.([]interface{})
	}
	if value, ok := d.GetOkExists("alert_urgency_id"); ok {
		s.AlertUrgencyId = value.(string)
	}
	if value, ok := d.GetOkExists("slack_channels"); ok {
		s.SlackChannels = teamSlackChannelIds(value.([]interface{}))
	}
	if value, ok := d.GetOkExists("slack_aliases"); ok {
		s.SlackAliases = value.([]interface{})
	}
	if value, ok := d.GetOkExists("alert_broadcast_enabled"); ok {
		s.AlertBroadcastEnabled = tools.Bool(value.(bool))
	}
	if value, ok := d.GetOkExists("alert_broadcast_channel"); ok {
		if valueList, ok := value.([]interface{}); ok && len(valueList) > 0 && valueList[0] != nil {
			if mapValue, ok := valueList[0].(map[string]interface{}); ok && len(mapValue) > 0 {
				s.AlertBroadcastChannel = mapValue
			}
		}
	}
	if value, ok := d.GetOkExists("incident_broadcast_enabled"); ok {
		s.IncidentBroadcastEnabled = tools.Bool(value.(bool))
	}
	if value, ok := d.GetOkExists("incident_broadcast_channel"); ok {
		if valueList, ok := value.([]interface{}); ok && len(valueList) > 0 && valueList[0] != nil {
			if mapValue, ok := valueList[0].(map[string]interface{}); ok {
				s.IncidentBroadcastChannel = mapValue
			}
		}
	}
	if value, ok := d.GetOkExists("auto_add_members_when_attached"); ok {
		s.AutoAddMembersWhenAttached = tools.Bool(value.(bool))
	}
	if value, ok := d.GetOkExists("sync_members_with_slack_aliases"); ok {
		s.SyncMembersWithSlackAliases = tools.Bool(value.(bool))
	}
	if value, ok := d.GetOkExists("schedule_override_policy"); ok {
		s.ScheduleOverridePolicy = value.(string)
	}
	if value, ok := d.GetOkExists("properties"); ok {
		s.Properties = value.([]interface{})
	}

	res, err := c.CreateTeam(s)
	if err != nil {
		return diag.Errorf("Error creating team: %s", err.Error())
	}

	d.SetId(res.ID)
	tflog.Trace(ctx, fmt.Sprintf("created a team resource: %s", d.Id()))

	return resourceTeamRead(ctx, d, meta)
}

func resourceTeamRead(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	c := meta.(*client.Client)
	tflog.Trace(ctx, fmt.Sprintf("Reading Team: %s", d.Id()))

	item, err := c.GetTeam(d.Id())
	if err != nil {
		// In the case of a NotFoundError, it means the resource may have been removed upstream
		// We just remove it from the state.
		if errors.Is(err, client.NewNotFoundError("")) && !d.IsNewResource() {
			tflog.Warn(ctx, fmt.Sprintf("Team (%s) not found, removing from state", d.Id()))
			d.SetId("")
			return nil
		}

		return diag.Errorf("Error reading team: %s", d.Id())
	}

	d.Set("name", item.Name)
	d.Set("slug", item.Slug)
	d.Set("description", item.Description)
	d.Set("notify_emails", item.NotifyEmails)
	d.Set("color", item.Color)
	d.Set("position", item.Position)
	d.Set("backstage_id", item.BackstageId)
	d.Set("external_id", item.ExternalId)
	d.Set("pagerduty_id", item.PagerdutyId)
	d.Set("pagerduty_service_id", item.PagerdutyServiceId)
	d.Set("opsgenie_id", item.OpsgenieId)
	d.Set("victor_ops_id", item.VictorOpsId)
	d.Set("pagertree_id", item.PagertreeId)
	d.Set("cortex_id", item.CortexId)
	d.Set("service_now_ci_sys_id", item.ServiceNowCiSysId)
	d.Set("user_ids", item.UserIds)
	d.Set("admin_ids", item.AdminIds)
	d.Set("alert_urgency_id", item.AlertUrgencyId)

	if item.SlackChannels != nil {
		processed_items_slack_channels := make([]map[string]interface{}, 0)

		for _, c := range item.SlackChannels {
			if rawItem, ok := c.(map[string]interface{}); ok {
				// Create a new map with only the fields defined in the schema
				processed_item_slack_channels := map[string]interface{}{
					"id":   rawItem["id"],
					"name": rawItem["name"],
				}
				processed_items_slack_channels = append(processed_items_slack_channels, processed_item_slack_channels)
			}
		}

		d.Set("slack_channels", processed_items_slack_channels)
	} else {
		d.Set("slack_channels", nil)
	}

	if item.SlackAliases != nil {
		processed_items_slack_aliases := make([]map[string]interface{}, 0)

		for _, c := range item.SlackAliases {
			if rawItem, ok := c.(map[string]interface{}); ok {
				// Create a new map with only the fields defined in the schema
				processed_item_slack_aliases := map[string]interface{}{
					"id":   rawItem["id"],
					"name": rawItem["name"],
				}
				processed_items_slack_aliases = append(processed_items_slack_aliases, processed_item_slack_aliases)
			}
		}

		d.Set("slack_aliases", processed_items_slack_aliases)
	} else {
		d.Set("slack_aliases", nil)
	}

	d.Set("alert_broadcast_enabled", item.AlertBroadcastEnabled)

	processed_item_alert_broadcast_channel := map[string]interface{}{
		"id":   "",
		"name": "",
	}
	if len(item.AlertBroadcastChannel) > 0 {
		if v, ok := item.AlertBroadcastChannel["id"]; ok && v != "" {
			processed_item_alert_broadcast_channel["id"] = v
		}
		if v, ok := item.AlertBroadcastChannel["name"]; ok && v != "" {
			processed_item_alert_broadcast_channel["name"] = v
		}
	}
	d.Set("alert_broadcast_channel", []interface{}{processed_item_alert_broadcast_channel})

	d.Set("incident_broadcast_enabled", item.IncidentBroadcastEnabled)
	singleton_list_incident_broadcast_channel := make([]interface{}, 1, 1)
	processed_item_incident_broadcast_channel := map[string]interface{}{
		"id":   item.IncidentBroadcastChannel["id"],
		"name": item.IncidentBroadcastChannel["name"],
	}
	singleton_list_incident_broadcast_channel[0] = processed_item_incident_broadcast_channel
	d.Set("incident_broadcast_channel", singleton_list_incident_broadcast_channel)

	d.Set("auto_add_members_when_attached", item.AutoAddMembersWhenAttached)
	d.Set("sync_members_with_slack_aliases", item.SyncMembersWithSlackAliases)
	d.Set("schedule_override_policy", item.ScheduleOverridePolicy)

	if item.Properties != nil {
		processed_items_properties := make([]map[string]interface{}, 0)

		for _, c := range item.Properties {
			if rawItem, ok := c.(map[string]interface{}); ok {
				// Create a new map with only the fields defined in the schema
				processed_item_properties := map[string]interface{}{
					"catalog_property_id": rawItem["catalog_property_id"],
					"value":               rawItem["value"],
				}
				processed_items_properties = append(processed_items_properties, processed_item_properties)
			}
		}

		d.Set("properties", processed_items_properties)
	} else {
		d.Set("properties", nil)
	}

	return nil
}

func resourceTeamUpdate(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	c := meta.(*client.Client)
	tflog.Trace(ctx, fmt.Sprintf("Updating Team: %s", d.Id()))

	s := &client.Team{}

	if d.HasChange("name") {
		s.Name = d.Get("name").(string)
	}
	if d.HasChange("description") {
		s.Description = d.Get("description").(string)
	}

	if d.HasChange("notify_emails") {
		if value, ok := d.GetOk("notify_emails"); value != nil && ok {
			s.NotifyEmails = value.([]interface{})
		} else {
			s.NotifyEmails = []interface{}{}
		}
	}

	if d.HasChange("color") {
		s.Color = d.Get("color").(string)
	}
	if d.HasChange("position") {
		s.Position = d.Get("position").(int)
	}
	if d.HasChange("backstage_id") {
		s.BackstageId = d.Get("backstage_id").(string)
	}
	if d.HasChange("external_id") {
		s.ExternalId = d.Get("external_id").(string)
	}
	if d.HasChange("pagerduty_id") {
		s.PagerdutyId = d.Get("pagerduty_id").(string)
	}
	if d.HasChange("pagerduty_service_id") {
		s.PagerdutyServiceId = d.Get("pagerduty_service_id").(string)
	}
	if d.HasChange("opsgenie_id") {
		s.OpsgenieId = d.Get("opsgenie_id").(string)
	}
	if d.HasChange("victor_ops_id") {
		s.VictorOpsId = d.Get("victor_ops_id").(string)
	}
	if d.HasChange("pagertree_id") {
		s.PagertreeId = d.Get("pagertree_id").(string)
	}
	if d.HasChange("cortex_id") {
		s.CortexId = d.Get("cortex_id").(string)
	}
	if d.HasChange("service_now_ci_sys_id") {
		s.ServiceNowCiSysId = d.Get("service_now_ci_sys_id").(string)
	}

	if d.HasChange("user_ids") {
		if value, ok := d.GetOk("user_ids"); value != nil && ok {
			s.UserIds = value.([]interface{})
		} else {
			s.UserIds = []interface{}{}
		}
	}

	if d.HasChange("admin_ids") {
		if value, ok := d.GetOk("admin_ids"); value != nil && ok {
			s.AdminIds = value.([]interface{})
		} else {
			s.AdminIds = []interface{}{}
		}
	}

	if d.HasChange("alert_urgency_id") {
		s.AlertUrgencyId = d.Get("alert_urgency_id").(string)
	}

	if d.HasChange("slack_channels") {
		if value, ok := d.GetOk("slack_channels"); value != nil && ok {
			s.SlackChannels = teamSlackChannelIds(value.([]interface{}))
		} else {
			s.SlackChannels = []interface{}{}
		}
	}

	if d.HasChange("slack_aliases") {
		if value, ok := d.GetOk("slack_aliases"); value != nil && ok {
			s.SlackAliases = value.([]interface{})
		} else {
			s.SlackAliases = []interface{}{}
		}
	}

	if d.HasChange("alert_broadcast_enabled") {
		s.AlertBroadcastEnabled = tools.Bool(d.Get("alert_broadcast_enabled").(bool))
	}
	if d.HasChange("alert_broadcast_channel") {
		s.AlertBroadcastChannel = map[string]interface{}{}
		tps := d.Get("alert_broadcast_channel").([]interface{})
		if len(tps) == 1 {
			s.AlertBroadcastChannel = map[string]interface{}{}
			if v, ok := tps[0].(map[string]interface{}); ok {
				if vv, ok := v["id"].(string); ok && vv != "" {
					s.AlertBroadcastChannel["id"] = vv
				}
				if vv, ok := v["name"].(string); ok && vv != "" {
					s.AlertBroadcastChannel["name"] = vv
				}
			}
		}
	}

	if d.HasChange("incident_broadcast_enabled") {
		s.IncidentBroadcastEnabled = tools.Bool(d.Get("incident_broadcast_enabled").(bool))
	}
	if d.HasChange("incident_broadcast_channel") {
		tps := d.Get("incident_broadcast_channel").([]interface{})
		for _, tpsi := range tps {
			s.IncidentBroadcastChannel = tpsi.(map[string]interface{})
		}
	}

	if d.HasChange("auto_add_members_when_attached") {
		s.AutoAddMembersWhenAttached = tools.Bool(d.Get("auto_add_members_when_attached").(bool))
	}

	if d.HasChange("sync_members_with_slack_aliases") {
		s.SyncMembersWithSlackAliases = tools.Bool(d.Get("sync_members_with_slack_aliases").(bool))
	}

	if d.HasChange("schedule_override_policy") {
		s.ScheduleOverridePolicy = d.Get("schedule_override_policy").(string)
	}

	if d.HasChange("properties") {
		if value, ok := d.GetOk("properties"); value != nil && ok {
			s.Properties = value.([]interface{})
		} else {
			s.Properties = []interface{}{}
		}
	}

	_, err := c.UpdateTeam(d.Id(), s)
	if err != nil {
		return diag.Errorf("Error updating team: %s", err.Error())
	}

	return resourceTeamRead(ctx, d, meta)
}

func warnTeamSlackChannelName(_ interface{}, path cty.Path) diag.Diagnostics {
	return diag.Diagnostics{{
		Severity:      diag.Warning,
		Summary:       "Slack channel name is ignored",
		Detail:        "Rootly looks up the Slack channel name from `id`, so the configured `name` is ignored. Remove `name` from your configuration; it will become read-only in the next major version.",
		AttributePath: path,
	}}
}

// teamSlackChannelIds sends only channel ids so Rootly resolves each name from Slack.
// A computed name in state can belong to a different channel after the list changes.
func teamSlackChannelIds(channels []interface{}) []interface{} {
	ids := make([]interface{}, 0, len(channels))
	for _, c := range channels {
		if m, ok := c.(map[string]interface{}); ok {
			ids = append(ids, map[string]interface{}{"id": m["id"]})
		}
	}
	return ids
}

func resourceTeamDelete(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	c := meta.(*client.Client)
	tflog.Trace(ctx, fmt.Sprintf("Deleting Team: %s", d.Id()))

	err := retry.RetryContext(ctx, 2*time.Minute, func() *retry.RetryError {
		err := c.DeleteTeam(d.Id())
		if err == nil {
			return nil
		}
		if strings.Contains(err.Error(), "dependent alert routing rule targets exist") || strings.Contains(err.Error(), "dependent dynamic destination fallbacks exist") {
			return retry.RetryableError(err)
		}
		return retry.NonRetryableError(err)
	})
	if err != nil {
		// In the case of a NotFoundError, it means the resource may have been removed upstream.
		// We just remove it from the state.
		if errors.Is(err, client.NewNotFoundError("")) && !d.IsNewResource() {
			tflog.Warn(ctx, fmt.Sprintf("Team (%s) not found, removing from state", d.Id()))
			d.SetId("")
			return nil
		}
		return diag.Errorf("Error deleting team: %s", err.Error())
	}

	d.SetId("")

	return nil
}
