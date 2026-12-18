package provider

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/rootlyhq/terraform-provider-rootly/v5/client"
	"github.com/rootlyhq/terraform-provider-rootly/v5/internal/diffsuppressfunc"
	"github.com/rootlyhq/terraform-provider-rootly/v5/internal/sdkutils"
	"github.com/rootlyhq/terraform-provider-rootly/v5/tools"
)

func resourceService() *schema.Resource {
	return &schema.Resource{
		CustomizeDiff: sdkutils.ExplicitEmptyStrings("backstage_id", "external_id", "pagerduty_id", "opsgenie_id", "cortex_id", "service_now_ci_sys_id"),
		CreateContext: resourceServiceCreate,
		ReadContext:   resourceServiceRead,
		UpdateContext: resourceServiceUpdate,
		DeleteContext: resourceServiceDelete,
		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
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
				Description: "The name of the service",
			},

			"slug": &schema.Schema{
				Type:             schema.TypeString,
				Computed:         true,
				Required:         false,
				Optional:         true,
				Sensitive:        false,
				ForceNew:         false,
				WriteOnly:        false,
				Description:      "The slug of the service",
				DiffSuppressFunc: diffsuppressfunc.Skip,
				Deprecated:       "Deprecated. `slug` is derived from `name`; any submitted value is ignored. This property will be removed from the request schema in a future version.",
			},

			"managed_by": &schema.Schema{
				Type:        schema.TypeString,
				Computed:    true,
				Required:    false,
				Optional:    false,
				Sensitive:   false,
				ForceNew:    false,
				WriteOnly:   false,
				Description: "How this service is managed (provenance): web, api, terraform, etc. Read-only.. Value must be one of `web`, `admin_web`, `api`, `terraform`, `pulumi`, `backstage`, `catalog_sync`.",
			},

			"description": &schema.Schema{
				Type:        schema.TypeString,
				Computed:    true,
				Required:    false,
				Optional:    true,
				Sensitive:   false,
				ForceNew:    false,
				WriteOnly:   false,
				Description: "The description of the service",
			},

			"public_description": &schema.Schema{
				Type:        schema.TypeString,
				Computed:    true,
				Required:    false,
				Optional:    true,
				Sensitive:   false,
				ForceNew:    false,
				WriteOnly:   false,
				Description: "The status page description of the service",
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
				Description:      "Emails attached to the service",
			},

			"color": &schema.Schema{
				Type:        schema.TypeString,
				Computed:    true,
				Required:    false,
				Optional:    true,
				Sensitive:   false,
				ForceNew:    false,
				WriteOnly:   false,
				Description: "The hex color of the service",
			},

			"position": &schema.Schema{
				Type:        schema.TypeInt,
				Computed:    true,
				Required:    false,
				Optional:    true,
				Sensitive:   false,
				ForceNew:    false,
				WriteOnly:   false,
				Description: "Position of the service",
			},

			"backstage_id": &schema.Schema{
				Type:        schema.TypeString,
				Default:     nil,
				Computed:    true,
				Required:    false,
				Optional:    true,
				Sensitive:   false,
				ForceNew:    false,
				WriteOnly:   false,
				Description: "The Backstage entity id associated to this service. eg: :namespace/:kind/:entity_name. Omit to preserve an existing value; set to an empty string to clear it.",
			},

			"external_id": &schema.Schema{
				Type:        schema.TypeString,
				Default:     nil,
				Computed:    true,
				Required:    false,
				Optional:    true,
				Sensitive:   false,
				ForceNew:    false,
				WriteOnly:   false,
				Description: "The external id associated to this service. Omit to preserve an existing value; set to an empty string to clear it.",
			},

			"pagerduty_id": &schema.Schema{
				Type:        schema.TypeString,
				Default:     nil,
				Computed:    true,
				Required:    false,
				Optional:    true,
				Sensitive:   false,
				ForceNew:    false,
				WriteOnly:   false,
				Description: "The PagerDuty service id associated to this service. Omit to preserve an existing value; set to an empty string to clear it.",
			},

			"opsgenie_id": &schema.Schema{
				Type:        schema.TypeString,
				Default:     nil,
				Computed:    true,
				Required:    false,
				Optional:    true,
				Sensitive:   false,
				ForceNew:    false,
				WriteOnly:   false,
				Description: "The Opsgenie service id associated to this service. Omit to preserve an existing value; set to an empty string to clear it.",
			},

			"cortex_id": &schema.Schema{
				Type:        schema.TypeString,
				Default:     nil,
				Computed:    true,
				Required:    false,
				Optional:    true,
				Sensitive:   false,
				ForceNew:    false,
				WriteOnly:   false,
				Description: "The Cortex group id associated to this service. Omit to preserve an existing value; set to an empty string to clear it.",
			},

			"service_now_ci_sys_id": &schema.Schema{
				Type:        schema.TypeString,
				Default:     nil,
				Computed:    true,
				Required:    false,
				Optional:    true,
				Sensitive:   false,
				ForceNew:    false,
				WriteOnly:   false,
				Description: "The Service Now CI sys id associated to this service. Omit to preserve an existing value; set to an empty string to clear it.",
			},

			"github_repository_name": &schema.Schema{
				Type:        schema.TypeString,
				Computed:    true,
				Required:    false,
				Optional:    true,
				Sensitive:   false,
				ForceNew:    false,
				WriteOnly:   false,
				Description: "The GitHub repository name associated to this service. eg: rootlyhq/my-service",
			},

			"github_repository_branch": &schema.Schema{
				Type:        schema.TypeString,
				Computed:    true,
				Required:    false,
				Optional:    true,
				Sensitive:   false,
				ForceNew:    false,
				WriteOnly:   false,
				Description: "The GitHub repository branch associated to this service. eg: main",
			},

			"gitlab_repository_name": &schema.Schema{
				Type:        schema.TypeString,
				Computed:    true,
				Required:    false,
				Optional:    true,
				Sensitive:   false,
				ForceNew:    false,
				WriteOnly:   false,
				Description: "The GitLab repository name associated to this service. eg: rootlyhq/my-service",
			},

			"gitlab_repository_branch": &schema.Schema{
				Type:        schema.TypeString,
				Computed:    true,
				Required:    false,
				Optional:    true,
				Sensitive:   false,
				ForceNew:    false,
				WriteOnly:   false,
				Description: "The GitLab repository branch associated to this service. eg: main",
			},

			"kubernetes_deployment_name": &schema.Schema{
				Type:        schema.TypeString,
				Computed:    true,
				Required:    false,
				Optional:    true,
				Sensitive:   false,
				ForceNew:    false,
				WriteOnly:   false,
				Description: "The Kubernetes deployment name associated to this service. eg: namespace/deployment-name",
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
				Sensitive:        false,
				ForceNew:         false,
				WriteOnly:        false,
				Description:      "Environments associated with this service",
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
				Sensitive:        false,
				ForceNew:         false,
				WriteOnly:        false,
				Description:      "Services dependent on this service",
			},

			"owner_group_ids": &schema.Schema{
				Type: schema.TypeList,
				Elem: &schema.Schema{
					Type: schema.TypeString,
				},
				DiffSuppressFunc: tools.EqualIgnoringOrder,
				Computed:         true,
				Required:         false,
				Optional:         true,
				Sensitive:        false,
				ForceNew:         false,
				WriteOnly:        false,
				Description:      "Owner Teams associated with this service",
			},

			"owner_user_ids": &schema.Schema{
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
				Description:      "Owner Users associated with this service",
			},

			"alert_urgency_id": &schema.Schema{
				Type:        schema.TypeString,
				Computed:    true,
				Required:    false,
				Optional:    true,
				Sensitive:   false,
				ForceNew:    false,
				WriteOnly:   false,
				Description: "The alert urgency id of the service",
			},

			"escalation_policy_id": &schema.Schema{
				Type:        schema.TypeString,
				Computed:    true,
				Required:    false,
				Optional:    true,
				Sensitive:   false,
				ForceNew:    false,
				WriteOnly:   false,
				Description: "The escalation policy id of the service",
			},

			"alerts_email_enabled": &schema.Schema{
				Type:        schema.TypeBool,
				Computed:    true,
				Required:    false,
				Optional:    true,
				Sensitive:   false,
				ForceNew:    false,
				WriteOnly:   false,
				Description: "Enable alerts through email. Value must be one of true or false",
			},

			"alerts_email_address": &schema.Schema{
				Type:        schema.TypeString,
				Computed:    true,
				Required:    false,
				Optional:    true,
				Sensitive:   false,
				ForceNew:    false,
				WriteOnly:   false,
				Description: "Email generated to send alerts to",
			},

			"slack_channels": &schema.Schema{
				Type:             schema.TypeList,
				Computed:         false,
				Required:         false,
				Optional:         true,
				Sensitive:        false,
				ForceNew:         false,
				WriteOnly:        false,
				Description:      "Slack Channels associated with this service",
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

			"slack_aliases": &schema.Schema{
				Type:             schema.TypeList,
				Computed:         false,
				Required:         false,
				Optional:         true,
				Sensitive:        false,
				ForceNew:         false,
				WriteOnly:        false,
				Description:      "Slack Aliases associated with this service",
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

			"properties": &schema.Schema{
				Type:             schema.TypeList,
				Computed:         false,
				Required:         false,
				Optional:         true,
				Sensitive:        false,
				ForceNew:         false,
				WriteOnly:        false,
				Description:      "Array of property values for this service.",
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

func resourceServiceCreate(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	c := meta.(*client.Client)

	tflog.Trace(ctx, fmt.Sprintf("Creating Service"))

	s := &client.Service{}

	if value, ok := d.GetOkExists("name"); ok {
		s.Name = value.(string)
	}
	if value, ok := d.GetOkExists("description"); ok {
		s.Description = value.(string)
	}
	if value, ok := d.GetOkExists("public_description"); ok {
		s.PublicDescription = value.(string)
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
		s.BackstageId = tools.String(value.(string))
	}
	if value, ok := d.GetOkExists("external_id"); ok {
		s.ExternalId = tools.String(value.(string))
	}
	if value, ok := d.GetOkExists("pagerduty_id"); ok {
		s.PagerdutyId = tools.String(value.(string))
	}
	if value, ok := d.GetOkExists("opsgenie_id"); ok {
		s.OpsgenieId = tools.String(value.(string))
	}
	if value, ok := d.GetOkExists("cortex_id"); ok {
		s.CortexId = tools.String(value.(string))
	}
	if value, ok := d.GetOkExists("service_now_ci_sys_id"); ok {
		s.ServiceNowCiSysId = tools.String(value.(string))
	}
	if value, ok := d.GetOkExists("github_repository_name"); ok {
		s.GithubRepositoryName = value.(string)
	}
	if value, ok := d.GetOkExists("github_repository_branch"); ok {
		s.GithubRepositoryBranch = value.(string)
	}
	if value, ok := d.GetOkExists("gitlab_repository_name"); ok {
		s.GitlabRepositoryName = value.(string)
	}
	if value, ok := d.GetOkExists("gitlab_repository_branch"); ok {
		s.GitlabRepositoryBranch = value.(string)
	}
	if value, ok := d.GetOkExists("kubernetes_deployment_name"); ok {
		s.KubernetesDeploymentName = value.(string)
	}
	if value, ok := d.GetOkExists("environment_ids"); ok {
		s.EnvironmentIds = value.([]interface{})
	}
	if value, ok := d.GetOkExists("service_ids"); ok {
		s.ServiceIds = value.([]interface{})
	}
	if value, ok := d.GetOkExists("owner_group_ids"); ok {
		s.OwnerGroupIds = value.([]interface{})
	}
	if value, ok := d.GetOkExists("owner_user_ids"); ok {
		s.OwnerUserIds = value.([]interface{})
	}
	if value, ok := d.GetOkExists("alert_urgency_id"); ok {
		s.AlertUrgencyId = value.(string)
	}
	if value, ok := d.GetOkExists("escalation_policy_id"); ok {
		s.EscalationPolicyId = value.(string)
	}
	if value, ok := d.GetOkExists("alerts_email_enabled"); ok {
		s.AlertsEmailEnabled = tools.Bool(value.(bool))
	}
	if value, ok := d.GetOkExists("alerts_email_address"); ok {
		s.AlertsEmailAddress = value.(string)
	}
	if value, ok := d.GetOkExists("slack_channels"); ok {
		s.SlackChannels = value.([]interface{})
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
	if value, ok := d.GetOkExists("properties"); ok {
		s.Properties = value.([]interface{})
	}

	res, err := c.CreateService(s)
	if err != nil {
		return diag.Errorf("Error creating service: %s", err.Error())
	}

	d.SetId(res.ID)
	tflog.Trace(ctx, fmt.Sprintf("created a service resource: %s", d.Id()))

	return resourceServiceRead(ctx, d, meta)
}

func resourceServiceRead(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	c := meta.(*client.Client)
	tflog.Trace(ctx, fmt.Sprintf("Reading Service: %s", d.Id()))

	item, err := c.GetService(d.Id())
	if err != nil {
		// In the case of a NotFoundError, it means the resource may have been removed upstream
		// We just remove it from the state.
		if errors.Is(err, client.NewNotFoundError("")) && !d.IsNewResource() {
			tflog.Warn(ctx, fmt.Sprintf("Service (%s) not found, removing from state", d.Id()))
			d.SetId("")
			return nil
		}

		return diag.Errorf("Error reading service: %s", d.Id())
	}

	d.Set("name", item.Name)
	d.Set("slug", item.Slug)
	d.Set("managed_by", item.ManagedBy)
	d.Set("description", item.Description)
	d.Set("public_description", item.PublicDescription)
	d.Set("notify_emails", item.NotifyEmails)
	d.Set("color", item.Color)
	d.Set("position", item.Position)
	d.Set("backstage_id", item.BackstageId)
	d.Set("external_id", item.ExternalId)
	d.Set("pagerduty_id", item.PagerdutyId)
	d.Set("opsgenie_id", item.OpsgenieId)
	d.Set("cortex_id", item.CortexId)
	d.Set("service_now_ci_sys_id", item.ServiceNowCiSysId)
	d.Set("github_repository_name", item.GithubRepositoryName)
	d.Set("github_repository_branch", item.GithubRepositoryBranch)
	d.Set("gitlab_repository_name", item.GitlabRepositoryName)
	d.Set("gitlab_repository_branch", item.GitlabRepositoryBranch)
	d.Set("kubernetes_deployment_name", item.KubernetesDeploymentName)
	d.Set("environment_ids", item.EnvironmentIds)
	d.Set("service_ids", item.ServiceIds)
	d.Set("owner_group_ids", item.OwnerGroupIds)
	d.Set("owner_user_ids", item.OwnerUserIds)
	d.Set("alert_urgency_id", item.AlertUrgencyId)
	d.Set("escalation_policy_id", item.EscalationPolicyId)
	d.Set("alerts_email_enabled", item.AlertsEmailEnabled)
	d.Set("alerts_email_address", item.AlertsEmailAddress)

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

func resourceServiceUpdate(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	c := meta.(*client.Client)
	tflog.Trace(ctx, fmt.Sprintf("Updating Service: %s", d.Id()))

	s := &client.Service{}

	if d.HasChange("name") {
		s.Name = d.Get("name").(string)
	}
	if d.HasChange("description") {
		s.Description = d.Get("description").(string)
	}
	if d.HasChange("public_description") {
		s.PublicDescription = d.Get("public_description").(string)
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
	s.BackstageId = sdkutils.OptionalComputedStringUpdate(d, "backstage_id")
	s.ExternalId = sdkutils.OptionalComputedStringUpdate(d, "external_id")
	s.PagerdutyId = sdkutils.OptionalComputedStringUpdate(d, "pagerduty_id")
	s.OpsgenieId = sdkutils.OptionalComputedStringUpdate(d, "opsgenie_id")
	s.CortexId = sdkutils.OptionalComputedStringUpdate(d, "cortex_id")
	s.ServiceNowCiSysId = sdkutils.OptionalComputedStringUpdate(d, "service_now_ci_sys_id")
	if d.HasChange("github_repository_name") {
		s.GithubRepositoryName = d.Get("github_repository_name").(string)
	}
	if d.HasChange("github_repository_branch") {
		s.GithubRepositoryBranch = d.Get("github_repository_branch").(string)
	}
	if d.HasChange("gitlab_repository_name") {
		s.GitlabRepositoryName = d.Get("gitlab_repository_name").(string)
	}
	if d.HasChange("gitlab_repository_branch") {
		s.GitlabRepositoryBranch = d.Get("gitlab_repository_branch").(string)
	}
	if d.HasChange("kubernetes_deployment_name") {
		s.KubernetesDeploymentName = d.Get("kubernetes_deployment_name").(string)
	}

	if d.HasChange("environment_ids") {
		if value, ok := d.GetOk("environment_ids"); value != nil && ok {
			s.EnvironmentIds = value.([]interface{})
		} else {
			s.EnvironmentIds = []interface{}{}
		}
	}

	if d.HasChange("service_ids") {
		if value, ok := d.GetOk("service_ids"); value != nil && ok {
			s.ServiceIds = value.([]interface{})
		} else {
			s.ServiceIds = []interface{}{}
		}
	}

	if d.HasChange("owner_group_ids") {
		if value, ok := d.GetOk("owner_group_ids"); value != nil && ok {
			s.OwnerGroupIds = value.([]interface{})
		} else {
			s.OwnerGroupIds = []interface{}{}
		}
	}

	if d.HasChange("owner_user_ids") {
		if value, ok := d.GetOk("owner_user_ids"); value != nil && ok {
			s.OwnerUserIds = value.([]interface{})
		} else {
			s.OwnerUserIds = []interface{}{}
		}
	}

	if d.HasChange("alert_urgency_id") {
		s.AlertUrgencyId = d.Get("alert_urgency_id").(string)
	}
	if d.HasChange("escalation_policy_id") {
		s.EscalationPolicyId = d.Get("escalation_policy_id").(string)
	}
	if d.HasChange("alerts_email_enabled") {
		s.AlertsEmailEnabled = tools.Bool(d.Get("alerts_email_enabled").(bool))
	}
	if d.HasChange("alerts_email_address") {
		s.AlertsEmailAddress = d.Get("alerts_email_address").(string)
	}

	if d.HasChange("slack_channels") {
		if value, ok := d.GetOk("slack_channels"); value != nil && ok {
			s.SlackChannels = value.([]interface{})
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

	if d.HasChange("properties") {
		if value, ok := d.GetOk("properties"); value != nil && ok {
			s.Properties = value.([]interface{})
		} else {
			s.Properties = []interface{}{}
		}
	}

	_, err := c.UpdateService(d.Id(), s)
	if err != nil {
		return diag.Errorf("Error updating service: %s", err.Error())
	}

	return resourceServiceRead(ctx, d, meta)
}

func resourceServiceDelete(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	c := meta.(*client.Client)
	tflog.Trace(ctx, fmt.Sprintf("Deleting Service: %s", d.Id()))

	err := retry.RetryContext(ctx, 2*time.Minute, func() *retry.RetryError {
		err := c.DeleteService(d.Id())
		if err == nil {
			return nil
		}
		if (strings.Contains(err.Error(), "Escalation Policy Rule (ID:") && !strings.Contains(err.Error(), "Escalation Policy: ")) || strings.Contains(err.Error(), "dependent alert routing rule targets exist") || strings.Contains(err.Error(), "dependent dynamic destination fallbacks exist") {
			return retry.RetryableError(err)
		}
		return retry.NonRetryableError(err)
	})
	if err != nil {
		// In the case of a NotFoundError, it means the resource may have been removed upstream.
		// We just remove it from the state.
		if errors.Is(err, client.NewNotFoundError("")) && !d.IsNewResource() {
			tflog.Warn(ctx, fmt.Sprintf("Service (%s) not found, removing from state", d.Id()))
			d.SetId("")
			return nil
		}
		return diag.Errorf("Error deleting service: %s", err.Error())
	}

	d.SetId("")

	return nil
}
