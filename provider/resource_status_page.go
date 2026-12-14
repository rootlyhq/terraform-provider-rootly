// Hand-maintained: status_page is excluded from codegen (see tools/generate.js)
// because section_order, service_ids, and functionality_ids need Computed: true to
// prevent drift from API-returned defaults and from catalog-backed status page
// components attaching their source to the page server-side.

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
	"github.com/rootlyhq/terraform-provider-rootly/v5/tools"
)

func resourceStatusPage() *schema.Resource {
	return &schema.Resource{
		CustomizeDiff: sdkutils.ExplicitEmptyStrings("saml_idp_entity_id"),
		CreateContext: resourceStatusPageCreate,
		ReadContext:   resourceStatusPageRead,
		UpdateContext: resourceStatusPageUpdate,
		DeleteContext: resourceStatusPageDelete,
		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},
		Schema: map[string]*schema.Schema{

			"title": &schema.Schema{
				Type:        schema.TypeString,
				Computed:    false,
				Required:    true,
				Optional:    false,
				Sensitive:   false,
				ForceNew:    false,
				WriteOnly:   false,
				Description: "The title of the status page",
			},

			"slug": &schema.Schema{
				Type:             schema.TypeString,
				Computed:         true,
				Required:         false,
				Optional:         true,
				Sensitive:        false,
				ForceNew:         false,
				WriteOnly:        false,
				Description:      "The slug of the status page",
				Deprecated:       "`slug` is derived from `name` and any configured value is ignored. It will become read-only in the next major version; remove it from your configuration.",
				DiffSuppressFunc: diffsuppressfunc.Skip,
			},

			"public_title": &schema.Schema{
				Type:        schema.TypeString,
				Computed:    true,
				Required:    false,
				Optional:    true,
				Sensitive:   false,
				ForceNew:    false,
				WriteOnly:   false,
				Description: "The public title of the status page",
			},

			"description": &schema.Schema{
				Type:        schema.TypeString,
				Computed:    true,
				Required:    false,
				Optional:    true,
				Sensitive:   false,
				ForceNew:    false,
				WriteOnly:   false,
				Description: "The description of the status page",
			},

			"public_description": &schema.Schema{
				Type:        schema.TypeString,
				Computed:    true,
				Required:    false,
				Optional:    true,
				Sensitive:   false,
				ForceNew:    false,
				WriteOnly:   false,
				Description: "The public description of the status page",
			},

			"header_color": &schema.Schema{
				Type:        schema.TypeString,
				Computed:    true,
				Required:    false,
				Optional:    true,
				Sensitive:   false,
				ForceNew:    false,
				WriteOnly:   false,
				Description: "The color of the header. Eg. \"#0061F2\"",
			},

			"footer_color": &schema.Schema{
				Type:        schema.TypeString,
				Computed:    true,
				Required:    false,
				Optional:    true,
				Sensitive:   false,
				ForceNew:    false,
				WriteOnly:   false,
				Description: "The color of the footer. Eg. \"#1F2F41\"",
			},

			"allow_search_engine_index": &schema.Schema{
				Type:        schema.TypeBool,
				Computed:    true,
				Required:    false,
				Optional:    true,
				Sensitive:   false,
				ForceNew:    false,
				WriteOnly:   false,
				Description: "Allow search engines to include your public status page in search results. Value must be one of true or false",
			},

			"allow_email_subscribers": &schema.Schema{
				Type:        schema.TypeBool,
				Computed:    true,
				Optional:    true,
				Description: "Allow users to receive notifications via email. Value must be one of true or false",
			},

			"allow_sms_subscribers": &schema.Schema{
				Type:        schema.TypeBool,
				Computed:    true,
				Optional:    true,
				Description: "Allow users to receive notifications via SMS. Value must be one of true or false",
			},

			"allow_rss_atom_feeds": &schema.Schema{
				Type:        schema.TypeBool,
				Computed:    true,
				Optional:    true,
				Description: "Allow users to access incident feeds via RSS/Atom. The API ignores this on private status pages. Value must be one of true or false",
			},

			"allow_page_subscriptions": &schema.Schema{
				Type:        schema.TypeBool,
				Computed:    true,
				Optional:    true,
				Description: "Allow visitors to subscribe to all status page updates. Value must be one of true or false",
			},

			"allow_incident_subscriptions": &schema.Schema{
				Type:        schema.TypeBool,
				Computed:    true,
				Optional:    true,
				Description: "Allow visitors to subscribe to updates for a single incident or scheduled maintenance. Value must be one of true or false",
			},

			"show_uptime": &schema.Schema{
				Type:        schema.TypeBool,
				Computed:    true,
				Required:    false,
				Optional:    true,
				Sensitive:   false,
				ForceNew:    false,
				WriteOnly:   false,
				Description: "Show uptime. Value must be one of true or false",
			},

			"show_uptime_last_days": &schema.Schema{
				Type:        schema.TypeInt,
				Computed:    true,
				Required:    false,
				Optional:    true,
				Sensitive:   false,
				ForceNew:    false,
				WriteOnly:   false,
				Description: "Show uptime over x days. Value must be one of `30`, `60`, `90`.",
			},

			"incident_history_window": &schema.Schema{
				Type:         schema.TypeString,
				Computed:     true,
				Optional:     true,
				Description:  "How far back resolved incidents and completed maintenances are shown. Value must be one of `all`, `last_90_days`, `last_30_days`, `last_7_days`, `none`.",
				ValidateFunc: validation.StringInSlice([]string{"all", "last_90_days", "last_30_days", "last_7_days", "none"}, false),
			},

			"resolved_incident_banner_hours": &schema.Schema{
				Type:         schema.TypeInt,
				Computed:     true,
				Optional:     true,
				Description:  "Hours a resolved incident stays on the status page banner. 0 turns it off. Value must be between 0 and 24.",
				ValidateFunc: validation.IntBetween(0, 24),
			},

			"success_message": &schema.Schema{
				Type:        schema.TypeString,
				Computed:    true,
				Required:    false,
				Optional:    true,
				Sensitive:   false,
				ForceNew:    false,
				WriteOnly:   false,
				Description: "Message showing when all components are operational",
			},

			"failure_message": &schema.Schema{
				Type:        schema.TypeString,
				Computed:    true,
				Required:    false,
				Optional:    true,
				Sensitive:   false,
				ForceNew:    false,
				WriteOnly:   false,
				Description: "Message showing when at least one component is not operational",
			},

			"authentication_method": &schema.Schema{
				Type:         schema.TypeString,
				Default:      "none",
				Required:     false,
				Optional:     true,
				Sensitive:    false,
				ForceNew:     false,
				WriteOnly:    false,
				Description:  "Authentication method. Value must be one of `none`, `password`, `saml`.",
				ValidateFunc: validation.StringInSlice([]string{"none", "password", "saml"}, false),
			},

			"authentication_enabled": &schema.Schema{
				Type:        schema.TypeBool,
				Computed:    true,
				Required:    false,
				Optional:    true,
				Sensitive:   false,
				ForceNew:    false,
				WriteOnly:   false,
				Description: "Enable authentication (deprecated - use authentication_method instead). Value must be one of true or false",
			},

			"authentication_password": &schema.Schema{
				Type:             schema.TypeString,
				Computed:         true,
				Required:         false,
				Optional:         true,
				Sensitive:        true,
				ForceNew:         false,
				WriteOnly:        false,
				Description:      "Authentication password",
				DiffSuppressFunc: diffsuppressfunc.Skip,
			},

			"saml_idp_sso_service_url": &schema.Schema{
				Type:        schema.TypeString,
				Computed:    true,
				Required:    false,
				Optional:    true,
				Sensitive:   false,
				ForceNew:    false,
				WriteOnly:   false,
				Description: "SAML IdP SSO service URL",
			},

			"saml_idp_slo_service_url": &schema.Schema{
				Type:        schema.TypeString,
				Computed:    true,
				Required:    false,
				Optional:    true,
				Sensitive:   false,
				ForceNew:    false,
				WriteOnly:   false,
				Description: "SAML IdP SLO service URL",
			},

			"saml_idp_cert": &schema.Schema{
				Type:             schema.TypeString,
				Computed:         true,
				Required:         false,
				Optional:         true,
				Sensitive:        false,
				ForceNew:         false,
				WriteOnly:        false,
				Description:      "SAML IdP certificate",
				DiffSuppressFunc: diffsuppressfunc.Skip,
			},

			"saml_idp_cert_fingerprint": &schema.Schema{
				Type:        schema.TypeString,
				Computed:    true,
				Required:    false,
				Optional:    true,
				Sensitive:   false,
				ForceNew:    false,
				WriteOnly:   false,
				Description: "SAML IdP certificate fingerprint",
			},

			"saml_name_identifier_format": &schema.Schema{
				Type:         schema.TypeString,
				Computed:     true,
				Required:     false,
				Optional:     true,
				Sensitive:    false,
				ForceNew:     false,
				WriteOnly:    false,
				Description:  "SAML name identifier format. Value must be one of `urn:oasis:names:tc:SAML:1.1:nameid-format:emailAddress`, `urn:oasis:names:tc:SAML:2.0:nameid-format:persistent`, `urn:oasis:names:tc:SAML:2.0:nameid-format:transient`, `urn:oasis:names:tc:SAML:1.1:nameid-format:unspecified`.",
				ValidateFunc: validation.StringInSlice([]string{"urn:oasis:names:tc:SAML:1.1:nameid-format:emailAddress", "urn:oasis:names:tc:SAML:2.0:nameid-format:persistent", "urn:oasis:names:tc:SAML:2.0:nameid-format:transient", "urn:oasis:names:tc:SAML:1.1:nameid-format:unspecified"}, false),
			},

			"saml_idp_entity_id": &schema.Schema{
				Type:         schema.TypeString,
				Computed:     true,
				Optional:     true,
				Description:  "SAML IdP entity ID (issuer). Blank accepts any issuer. For pages on a shared SAML configuration, returns the configuration's value and rejects different values.",
				ValidateFunc: validation.StringLenBetween(0, 2048),
			},

			"saml_configuration_id": &schema.Schema{
				Type:        schema.TypeString,
				Computed:    true,
				Optional:    true,
				Description: "ID of the shared SAML configuration used by the page. Manage shared configurations with /v1/status-page-saml-configurations.",
			},

			"saml_access_rules": &schema.Schema{
				Type:        schema.TypeList,
				Computed:    true,
				Optional:    true,
				MaxItems:    10,
				Description: "Rules that decide which signed-in SAML users can view the page. Values are compared case-sensitively.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"claim": &schema.Schema{
							Type:         schema.TypeString,
							Optional:     true,
							Description:  "SAML attribute name. Required for is_any_of.",
							ValidateFunc: validation.StringLenBetween(0, 255),
						},
						"operator": &schema.Schema{
							Type:         schema.TypeString,
							Required:     true,
							Description:  "is_any_of matches attribute values; email_domain_is_any_of matches the domain of the email NameID, not email attributes. Value must be one of `is_any_of`, `email_domain_is_any_of`.",
							ValidateFunc: validation.StringInSlice([]string{"is_any_of", "email_domain_is_any_of"}, false),
						},
						"values": &schema.Schema{
							Type:        schema.TypeList,
							Required:    true,
							MinItems:    1,
							MaxItems:    500,
							Description: "Accepted values",
							Elem: &schema.Schema{
								Type:         schema.TypeString,
								ValidateFunc: validation.StringLenBetween(1, 255),
							},
						},
					},
				},
			},

			"saml_access_rules_match": &schema.Schema{
				Type:         schema.TypeString,
				Computed:     true,
				Optional:     true,
				Description:  "Whether all rules or any rule must match. Value must be one of `all`, `any`.",
				ValidateFunc: validation.StringInSlice([]string{"all", "any"}, false),
			},

			"section_order": &schema.Schema{
				Type: schema.TypeList,
				Elem: &schema.Schema{
					Type:         schema.TypeString,
					ValidateFunc: validation.StringInSlice([]string{"maintenance", "system_status", "incidents"}, false),
				},
				Computed:    true,
				Required:    false,
				Optional:    true,
				Sensitive:   false,
				ForceNew:    false,
				WriteOnly:   false,
				Description: "Order of sections on the status page. Value must be a list of `maintenance`, `system_status`, `incidents`.",
			},

			"website_url": &schema.Schema{
				Type:        schema.TypeString,
				Computed:    true,
				Required:    false,
				Optional:    true,
				Sensitive:   false,
				ForceNew:    false,
				WriteOnly:   false,
				Description: "Website URL",
			},

			"website_privacy_url": &schema.Schema{
				Type:        schema.TypeString,
				Computed:    true,
				Required:    false,
				Optional:    true,
				Sensitive:   false,
				ForceNew:    false,
				WriteOnly:   false,
				Description: "Website Privacy URL",
			},

			"website_support_url": &schema.Schema{
				Type:        schema.TypeString,
				Computed:    true,
				Required:    false,
				Optional:    true,
				Sensitive:   false,
				ForceNew:    false,
				WriteOnly:   false,
				Description: "Website Support URL",
			},

			"ga_tracking_id": &schema.Schema{
				Type:        schema.TypeString,
				Computed:    true,
				Required:    false,
				Optional:    true,
				Sensitive:   false,
				ForceNew:    false,
				WriteOnly:   false,
				Description: "Google Analytics tracking ID",
			},

			"time_zone": &schema.Schema{
				Type:        schema.TypeString,
				Default:     "Etc/UTC",
				Required:    false,
				Optional:    true,
				Sensitive:   false,
				ForceNew:    false,
				WriteOnly:   false,
				Description: "A valid IANA time zone name.",
			},

			"public": &schema.Schema{
				Type:        schema.TypeBool,
				Computed:    true,
				Required:    false,
				Optional:    true,
				Sensitive:   false,
				ForceNew:    false,
				WriteOnly:   false,
				Description: "Make the status page accessible to the public. Value must be one of true or false",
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
				Description:      "Services attached to the status page",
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
				Sensitive:        false,
				ForceNew:         false,
				WriteOnly:        false,
				Description:      "Functionalities attached to the status page",
			},

			"external_domain_names": &schema.Schema{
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
				Description:      "External domain names attached to the status page",
			},

			"cname_records": &schema.Schema{
				Type: schema.TypeMap,
				Elem: &schema.Schema{
					Type: schema.TypeString,
				},
				Computed:    true,
				Description: "CNAME records mapping external domain names to their DNS target values. Populated asynchronously after setting external_domain_names.",
			},

			"enabled": &schema.Schema{
				Type:             schema.TypeBool,
				Default:          true,
				Optional:         true,
				Sensitive:        false,
				ForceNew:         false,
				WriteOnly:        false,
				DiffSuppressFunc: suppressEnabledWithPublicationStatus,
			},

			"publication_status": &schema.Schema{
				Type:          schema.TypeString,
				Computed:      true,
				Optional:      true,
				ConflictsWith: []string{"enabled"},
				Description:   "Publication status of the status page. Draft pages have never been published, active pages are live, and unpublished pages were taken down. Value must be one of `draft`, `active`, `unpublished`.",
				ValidateFunc:  validation.StringInSlice([]string{"draft", "active", "unpublished"}, false),
			},
		},
	}
}

func statusPagePublicationStatusConfigured(d *schema.ResourceData) bool {
	config := d.GetRawConfig()
	return !config.IsNull() && config.IsKnown() && !config.GetAttr("publication_status").IsNull()
}

func suppressEnabledWithPublicationStatus(_, _, _ string, d *schema.ResourceData) bool {
	return statusPagePublicationStatusConfigured(d)
}

func expandStatusPageSamlAccessRules(value interface{}) []interface{} {
	items := value.([]interface{})
	rules := make([]interface{}, 0, len(items))
	for _, item := range items {
		attrs, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		rule := map[string]interface{}{
			"operator": attrs["operator"],
			"values":   attrs["values"],
		}
		if claim, _ := attrs["claim"].(string); claim != "" {
			rule["claim"] = claim
		}
		rules = append(rules, rule)
	}
	return rules
}

func flattenStatusPageSamlAccessRules(rules []interface{}) []interface{} {
	flattened := make([]interface{}, 0, len(rules))
	for _, item := range rules {
		rule, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		claim, _ := rule["claim"].(string)
		operator, _ := rule["operator"].(string)
		values, _ := rule["values"].([]interface{})
		flattened = append(flattened, map[string]interface{}{
			"claim":    claim,
			"operator": operator,
			"values":   values,
		})
	}
	return flattened
}

func resourceStatusPageCreate(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	c := meta.(*client.Client)

	tflog.Trace(ctx, fmt.Sprintf("Creating StatusPage"))

	s := &client.StatusPage{}

	if value, ok := d.GetOkExists("title"); ok {
		s.Title = value.(string)
	}
	if value, ok := d.GetOkExists("public_title"); ok {
		s.PublicTitle = value.(string)
	}
	if value, ok := d.GetOkExists("description"); ok {
		s.Description = value.(string)
	}
	if value, ok := d.GetOkExists("public_description"); ok {
		s.PublicDescription = value.(string)
	}
	if value, ok := d.GetOkExists("header_color"); ok {
		s.HeaderColor = value.(string)
	}
	if value, ok := d.GetOkExists("footer_color"); ok {
		s.FooterColor = value.(string)
	}
	if value, ok := d.GetOkExists("allow_search_engine_index"); ok {
		s.AllowSearchEngineIndex = tools.Bool(value.(bool))
	}
	if value, ok := d.GetOkExists("allow_email_subscribers"); ok {
		s.AllowEmailSubscribers = tools.Bool(value.(bool))
	}
	if value, ok := d.GetOkExists("allow_sms_subscribers"); ok {
		s.AllowSmsSubscribers = tools.Bool(value.(bool))
	}
	if value, ok := d.GetOkExists("allow_rss_atom_feeds"); ok {
		s.AllowRssAtomFeeds = tools.Bool(value.(bool))
	}
	if value, ok := d.GetOkExists("allow_page_subscriptions"); ok {
		s.AllowPageSubscriptions = tools.Bool(value.(bool))
	}
	if value, ok := d.GetOkExists("allow_incident_subscriptions"); ok {
		s.AllowIncidentSubscriptions = tools.Bool(value.(bool))
	}
	if value, ok := d.GetOkExists("show_uptime"); ok {
		s.ShowUptime = tools.Bool(value.(bool))
	}
	if value, ok := d.GetOkExists("show_uptime_last_days"); ok {
		s.ShowUptimeLastDays = value.(int)
	}
	if value, ok := d.GetOkExists("incident_history_window"); ok {
		s.IncidentHistoryWindow = value.(string)
	}
	if value, ok := d.GetOkExists("resolved_incident_banner_hours"); ok {
		s.ResolvedIncidentBannerHours = tools.Int(value.(int))
	}
	if value, ok := d.GetOkExists("success_message"); ok {
		s.SuccessMessage = value.(string)
	}
	if value, ok := d.GetOkExists("failure_message"); ok {
		s.FailureMessage = value.(string)
	}
	if value, ok := d.GetOkExists("authentication_method"); ok {
		s.AuthenticationMethod = value.(string)
	}
	if value, ok := d.GetOkExists("authentication_enabled"); ok {
		s.AuthenticationEnabled = tools.Bool(value.(bool))
	}
	if value, ok := d.GetOkExists("authentication_password"); ok {
		s.AuthenticationPassword = value.(string)
	}
	if value, ok := d.GetOkExists("saml_idp_sso_service_url"); ok {
		s.SamlIdpSsoServiceUrl = value.(string)
	}
	if value, ok := d.GetOkExists("saml_idp_slo_service_url"); ok {
		s.SamlIdpSloServiceUrl = value.(string)
	}
	if value, ok := d.GetOkExists("saml_idp_cert"); ok {
		s.SamlIdpCert = value.(string)
	}
	if value, ok := d.GetOkExists("saml_idp_cert_fingerprint"); ok {
		s.SamlIdpCertFingerprint = value.(string)
	}
	if value, ok := d.GetOkExists("saml_name_identifier_format"); ok {
		s.SamlNameIdentifierFormat = value.(string)
	}
	if value, ok := d.GetOkExists("saml_idp_entity_id"); ok {
		s.SamlIdpEntityId = tools.String(value.(string))
	}
	if value, ok := d.GetOkExists("saml_configuration_id"); ok {
		s.SamlConfigurationId = value.(string)
	}
	if value, ok := d.GetOkExists("saml_access_rules"); ok {
		s.SamlAccessRules = expandStatusPageSamlAccessRules(value)
	}
	if value, ok := d.GetOkExists("saml_access_rules_match"); ok {
		s.SamlAccessRulesMatch = value.(string)
	}
	if value, ok := d.GetOkExists("section_order"); ok {
		s.SectionOrder = value.([]interface{})
	}
	if value, ok := d.GetOkExists("website_url"); ok {
		s.WebsiteUrl = value.(string)
	}
	if value, ok := d.GetOkExists("website_privacy_url"); ok {
		s.WebsitePrivacyUrl = value.(string)
	}
	if value, ok := d.GetOkExists("website_support_url"); ok {
		s.WebsiteSupportUrl = value.(string)
	}
	if value, ok := d.GetOkExists("ga_tracking_id"); ok {
		s.GaTrackingId = value.(string)
	}
	if value, ok := d.GetOkExists("time_zone"); ok {
		s.TimeZone = value.(string)
	}
	if value, ok := d.GetOkExists("public"); ok {
		s.Public = tools.Bool(value.(bool))
	}
	if value, ok := d.GetOkExists("service_ids"); ok {
		s.ServiceIds = value.([]interface{})
	}
	if value, ok := d.GetOkExists("functionality_ids"); ok {
		s.FunctionalityIds = value.([]interface{})
	}
	if value, ok := d.GetOkExists("external_domain_names"); ok {
		s.ExternalDomainNames = value.([]interface{})
	}
	if value, ok := d.GetOkExists("publication_status"); ok {
		s.PublicationStatus = value.(string)
	} else if value, ok := d.GetOkExists("enabled"); ok {
		s.Enabled = tools.Bool(value.(bool))
	}

	res, err := c.CreateStatusPage(s)
	if err != nil {
		return diag.Errorf("Error creating status_page: %s", err.Error())
	}

	d.SetId(res.ID)
	tflog.Trace(ctx, fmt.Sprintf("created a status_page resource: %s", d.Id()))

	return resourceStatusPageRead(ctx, d, meta)
}

func resourceStatusPageRead(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	c := meta.(*client.Client)
	tflog.Trace(ctx, fmt.Sprintf("Reading StatusPage: %s", d.Id()))

	item, err := c.GetStatusPage(d.Id())
	if err != nil {
		// In the case of a NotFoundError, it means the resource may have been removed upstream
		// We just remove it from the state.
		if errors.Is(err, client.NewNotFoundError("")) && !d.IsNewResource() {
			tflog.Warn(ctx, fmt.Sprintf("StatusPage (%s) not found, removing from state", d.Id()))
			d.SetId("")
			return nil
		}

		return diag.Errorf("Error reading status_page: %s", d.Id())
	}

	d.Set("title", item.Title)
	d.Set("slug", item.Slug)
	d.Set("public_title", item.PublicTitle)
	d.Set("description", item.Description)
	d.Set("public_description", item.PublicDescription)
	d.Set("header_color", item.HeaderColor)
	d.Set("footer_color", item.FooterColor)
	d.Set("allow_search_engine_index", item.AllowSearchEngineIndex)
	d.Set("allow_email_subscribers", item.AllowEmailSubscribers)
	d.Set("allow_sms_subscribers", item.AllowSmsSubscribers)
	d.Set("allow_rss_atom_feeds", item.AllowRssAtomFeeds)
	d.Set("allow_page_subscriptions", item.AllowPageSubscriptions)
	d.Set("allow_incident_subscriptions", item.AllowIncidentSubscriptions)
	d.Set("show_uptime", item.ShowUptime)
	d.Set("show_uptime_last_days", item.ShowUptimeLastDays)
	d.Set("incident_history_window", item.IncidentHistoryWindow)
	d.Set("resolved_incident_banner_hours", item.ResolvedIncidentBannerHours)
	d.Set("success_message", item.SuccessMessage)
	d.Set("failure_message", item.FailureMessage)
	d.Set("authentication_method", item.AuthenticationMethod)
	d.Set("authentication_enabled", item.AuthenticationEnabled)
	d.Set("authentication_password", item.AuthenticationPassword)
	d.Set("saml_idp_sso_service_url", item.SamlIdpSsoServiceUrl)
	d.Set("saml_idp_slo_service_url", item.SamlIdpSloServiceUrl)
	d.Set("saml_idp_cert", item.SamlIdpCert)
	d.Set("saml_idp_cert_fingerprint", item.SamlIdpCertFingerprint)
	d.Set("saml_name_identifier_format", item.SamlNameIdentifierFormat)
	d.Set("saml_idp_entity_id", item.SamlIdpEntityId)
	d.Set("saml_configuration_id", item.SamlConfigurationId)
	d.Set("saml_access_rules", flattenStatusPageSamlAccessRules(item.SamlAccessRules))
	d.Set("saml_access_rules_match", item.SamlAccessRulesMatch)
	d.Set("section_order", item.SectionOrder)
	d.Set("website_url", item.WebsiteUrl)
	d.Set("website_privacy_url", item.WebsitePrivacyUrl)
	d.Set("website_support_url", item.WebsiteSupportUrl)
	d.Set("ga_tracking_id", item.GaTrackingId)
	d.Set("time_zone", item.TimeZone)
	d.Set("public", item.Public)
	d.Set("service_ids", item.ServiceIds)
	d.Set("functionality_ids", item.FunctionalityIds)
	d.Set("external_domain_names", item.ExternalDomainNames)
	d.Set("cname_records", item.CnameRecords)
	d.Set("enabled", item.Enabled)
	d.Set("publication_status", item.PublicationStatus)

	return nil
}

func resourceStatusPageUpdate(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	c := meta.(*client.Client)
	tflog.Trace(ctx, fmt.Sprintf("Updating StatusPage: %s", d.Id()))

	s := &client.StatusPage{}

	if d.HasChange("title") {
		s.Title = d.Get("title").(string)
	}
	if d.HasChange("public_title") {
		s.PublicTitle = d.Get("public_title").(string)
	}
	if d.HasChange("description") {
		s.Description = d.Get("description").(string)
	}
	if d.HasChange("public_description") {
		s.PublicDescription = d.Get("public_description").(string)
	}
	if d.HasChange("header_color") {
		s.HeaderColor = d.Get("header_color").(string)
	}
	if d.HasChange("footer_color") {
		s.FooterColor = d.Get("footer_color").(string)
	}
	if d.HasChange("allow_search_engine_index") {
		s.AllowSearchEngineIndex = tools.Bool(d.Get("allow_search_engine_index").(bool))
	}
	if d.HasChange("allow_email_subscribers") {
		s.AllowEmailSubscribers = tools.Bool(d.Get("allow_email_subscribers").(bool))
	}
	if d.HasChange("allow_sms_subscribers") {
		s.AllowSmsSubscribers = tools.Bool(d.Get("allow_sms_subscribers").(bool))
	}
	if d.HasChange("allow_rss_atom_feeds") {
		s.AllowRssAtomFeeds = tools.Bool(d.Get("allow_rss_atom_feeds").(bool))
	}
	if d.HasChange("allow_page_subscriptions") {
		s.AllowPageSubscriptions = tools.Bool(d.Get("allow_page_subscriptions").(bool))
	}
	if d.HasChange("allow_incident_subscriptions") {
		s.AllowIncidentSubscriptions = tools.Bool(d.Get("allow_incident_subscriptions").(bool))
	}
	if d.HasChange("show_uptime") {
		s.ShowUptime = tools.Bool(d.Get("show_uptime").(bool))
	}
	if d.HasChange("show_uptime_last_days") {
		s.ShowUptimeLastDays = d.Get("show_uptime_last_days").(int)
	}
	if d.HasChange("incident_history_window") {
		s.IncidentHistoryWindow = d.Get("incident_history_window").(string)
	}
	if d.HasChange("resolved_incident_banner_hours") {
		s.ResolvedIncidentBannerHours = tools.Int(d.Get("resolved_incident_banner_hours").(int))
	}
	if d.HasChange("success_message") {
		s.SuccessMessage = d.Get("success_message").(string)
	}
	if d.HasChange("failure_message") {
		s.FailureMessage = d.Get("failure_message").(string)
	}
	if d.HasChange("authentication_method") {
		s.AuthenticationMethod = d.Get("authentication_method").(string)
	}
	if d.HasChange("authentication_enabled") {
		s.AuthenticationEnabled = tools.Bool(d.Get("authentication_enabled").(bool))
	}
	if d.HasChange("authentication_password") {
		s.AuthenticationPassword = d.Get("authentication_password").(string)
	}
	if d.HasChange("saml_idp_sso_service_url") {
		s.SamlIdpSsoServiceUrl = d.Get("saml_idp_sso_service_url").(string)
	}
	if d.HasChange("saml_idp_slo_service_url") {
		s.SamlIdpSloServiceUrl = d.Get("saml_idp_slo_service_url").(string)
	}
	if d.HasChange("saml_idp_cert") {
		s.SamlIdpCert = d.Get("saml_idp_cert").(string)
	}
	if d.HasChange("saml_idp_cert_fingerprint") {
		s.SamlIdpCertFingerprint = d.Get("saml_idp_cert_fingerprint").(string)
	}
	if d.HasChange("saml_name_identifier_format") {
		s.SamlNameIdentifierFormat = d.Get("saml_name_identifier_format").(string)
	}
	s.SamlIdpEntityId = sdkutils.OptionalComputedStringUpdate(d, "saml_idp_entity_id")
	if d.HasChange("saml_configuration_id") {
		s.SamlConfigurationId = d.Get("saml_configuration_id").(string)
	}
	if d.HasChange("saml_access_rules") {
		s.SamlAccessRules = expandStatusPageSamlAccessRules(d.Get("saml_access_rules"))
	}
	if d.HasChange("saml_access_rules_match") {
		s.SamlAccessRulesMatch = d.Get("saml_access_rules_match").(string)
	}

	if d.HasChange("section_order") {
		if value, ok := d.GetOk("section_order"); value != nil && ok {
			s.SectionOrder = value.([]interface{})
		} else {
			s.SectionOrder = []interface{}{}
		}
	}

	if d.HasChange("website_url") {
		s.WebsiteUrl = d.Get("website_url").(string)
	}
	if d.HasChange("website_privacy_url") {
		s.WebsitePrivacyUrl = d.Get("website_privacy_url").(string)
	}
	if d.HasChange("website_support_url") {
		s.WebsiteSupportUrl = d.Get("website_support_url").(string)
	}
	if d.HasChange("ga_tracking_id") {
		s.GaTrackingId = d.Get("ga_tracking_id").(string)
	}
	if d.HasChange("time_zone") {
		s.TimeZone = d.Get("time_zone").(string)
	}
	if d.HasChange("public") {
		s.Public = tools.Bool(d.Get("public").(bool))
	}

	if d.HasChange("service_ids") {
		if value, ok := d.GetOk("service_ids"); value != nil && ok {
			s.ServiceIds = value.([]interface{})
		} else {
			s.ServiceIds = []interface{}{}
		}
	}

	if d.HasChange("functionality_ids") {
		if value, ok := d.GetOk("functionality_ids"); value != nil && ok {
			s.FunctionalityIds = value.([]interface{})
		} else {
			s.FunctionalityIds = []interface{}{}
		}
	}

	if d.HasChange("external_domain_names") {
		if value, ok := d.GetOk("external_domain_names"); value != nil && ok {
			s.ExternalDomainNames = value.([]interface{})
		} else {
			s.ExternalDomainNames = []interface{}{}
		}
	}

	if d.HasChange("publication_status") {
		s.PublicationStatus = d.Get("publication_status").(string)
	}
	if d.HasChange("enabled") && !statusPagePublicationStatusConfigured(d) {
		s.Enabled = tools.Bool(d.Get("enabled").(bool))
	}

	_, err := c.UpdateStatusPage(d.Id(), s)
	if err != nil {
		return diag.Errorf("Error updating status_page: %s", err.Error())
	}

	return resourceStatusPageRead(ctx, d, meta)
}

func resourceStatusPageDelete(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	c := meta.(*client.Client)
	tflog.Trace(ctx, fmt.Sprintf("Deleting StatusPage: %s", d.Id()))

	err := c.DeleteStatusPage(d.Id())
	if err != nil {
		// In the case of a NotFoundError, it means the resource may have been removed upstream.
		// We just remove it from the state.
		if errors.Is(err, client.NewNotFoundError("")) && !d.IsNewResource() {
			tflog.Warn(ctx, fmt.Sprintf("StatusPage (%s) not found, removing from state", d.Id()))
			d.SetId("")
			return nil
		}
		return diag.Errorf("Error deleting status_page: %s", err.Error())
	}

	d.SetId("")

	return nil
}
