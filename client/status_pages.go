package client

import (
	"fmt"
	"reflect"

	"github.com/rootlyhq/jsonapi"
	rootlygo "github.com/rootlyhq/terraform-provider-rootly/v5/schema"
)

type StatusPage struct {
	ID                          string                 `jsonapi:"primary,status_pages"`
	Title                       string                 `jsonapi:"attr,title,omitempty"`
	Slug                        string                 `jsonapi:"attr,slug,omitempty"`
	PublicTitle                 string                 `jsonapi:"attr,public_title,omitempty"`
	Description                 string                 `jsonapi:"attr,description,omitempty"`
	PublicDescription           string                 `jsonapi:"attr,public_description,omitempty"`
	HeaderColor                 string                 `jsonapi:"attr,header_color,omitempty"`
	FooterColor                 string                 `jsonapi:"attr,footer_color,omitempty"`
	AllowSearchEngineIndex      *bool                  `jsonapi:"attr,allow_search_engine_index,omitempty"`
	AllowEmailSubscribers       *bool                  `jsonapi:"attr,allow_email_subscribers,omitempty"`
	AllowSmsSubscribers         *bool                  `jsonapi:"attr,allow_sms_subscribers,omitempty"`
	AllowRssAtomFeeds           *bool                  `jsonapi:"attr,allow_rss_atom_feeds,omitempty"`
	AllowPageSubscriptions      *bool                  `jsonapi:"attr,allow_page_subscriptions,omitempty"`
	AllowIncidentSubscriptions  *bool                  `jsonapi:"attr,allow_incident_subscriptions,omitempty"`
	ShowUptime                  *bool                  `jsonapi:"attr,show_uptime,omitempty"`
	ShowUptimeLastDays          int                    `jsonapi:"attr,show_uptime_last_days,omitempty"`
	IncidentHistoryWindow       string                 `jsonapi:"attr,incident_history_window,omitempty"`
	ResolvedIncidentBannerHours *int                   `jsonapi:"attr,resolved_incident_banner_hours,omitempty"`
	SuccessMessage              string                 `jsonapi:"attr,success_message,omitempty"`
	FailureMessage              string                 `jsonapi:"attr,failure_message,omitempty"`
	AuthenticationMethod        string                 `jsonapi:"attr,authentication_method,omitempty"`
	AuthenticationEnabled       *bool                  `jsonapi:"attr,authentication_enabled,omitempty"`
	AuthenticationPassword      string                 `jsonapi:"attr,authentication_password,omitempty"`
	SamlIdpSsoServiceUrl        string                 `jsonapi:"attr,saml_idp_sso_service_url,omitempty"`
	SamlIdpSloServiceUrl        string                 `jsonapi:"attr,saml_idp_slo_service_url,omitempty"`
	SamlIdpCert                 string                 `jsonapi:"attr,saml_idp_cert,omitempty"`
	SamlIdpCertFingerprint      string                 `jsonapi:"attr,saml_idp_cert_fingerprint,omitempty"`
	SamlNameIdentifierFormat    string                 `jsonapi:"attr,saml_name_identifier_format,omitempty"`
	SamlIdpEntityId             string                 `jsonapi:"attr,saml_idp_entity_id,omitempty"`
	SamlConfigurationId         string                 `jsonapi:"attr,saml_configuration_id,omitempty"`
	SamlAccessRules             []interface{}          `jsonapi:"attr,saml_access_rules,omitempty"`
	SamlAccessRulesMatch        string                 `jsonapi:"attr,saml_access_rules_match,omitempty"`
	SectionOrder                []interface{}          `jsonapi:"attr,section_order,omitempty"`
	WebsiteUrl                  string                 `jsonapi:"attr,website_url,omitempty"`
	WebsitePrivacyUrl           string                 `jsonapi:"attr,website_privacy_url,omitempty"`
	WebsiteSupportUrl           string                 `jsonapi:"attr,website_support_url,omitempty"`
	GaTrackingId                string                 `jsonapi:"attr,ga_tracking_id,omitempty"`
	TimeZone                    string                 `jsonapi:"attr,time_zone,omitempty"`
	Public                      *bool                  `jsonapi:"attr,public,omitempty"`
	ServiceIds                  []interface{}          `jsonapi:"attr,service_ids,omitempty"`
	FunctionalityIds            []interface{}          `jsonapi:"attr,functionality_ids,omitempty"`
	ExternalDomainNames         []interface{}          `jsonapi:"attr,external_domain_names,omitempty"`
	CnameRecords                map[string]interface{} `jsonapi:"attr,cname_records,omitempty"`
	Enabled                     *bool                  `jsonapi:"attr,enabled,omitempty"`
	PublicationStatus           string                 `jsonapi:"attr,publication_status,omitempty"`
}

func (c *Client) ListStatusPages(params *rootlygo.ListStatusPagesParams) ([]interface{}, error) {
	req, err := rootlygo.NewListStatusPagesRequest(c.Rootly.Server, params)
	if err != nil {
		return nil, fmt.Errorf("Error building request: %w", err)
	}

	resp, err := c.Do(req)
	if err != nil {
		return nil, fmt.Errorf("Failed to make request: %w", err)
	}

	status_pages, err := jsonapi.UnmarshalManyPayload(resp.Body, reflect.TypeOf(new(StatusPage)))
	resp.Body.Close()
	if err != nil {
		return nil, fmt.Errorf("Error unmarshaling: %w", err)
	}

	return status_pages, nil
}

func (c *Client) CreateStatusPage(d *StatusPage) (*StatusPage, error) {
	buffer, err := MarshalData(d)
	if err != nil {
		return nil, fmt.Errorf("Error marshaling status_page: %w", err)
	}

	req, err := rootlygo.NewCreateStatusPageRequestWithBody(c.Rootly.Server, c.ContentType, buffer)
	if err != nil {
		return nil, fmt.Errorf("Error building request: %w", err)
	}
	resp, err := c.Do(req)
	if err != nil {
		return nil, fmt.Errorf("Failed to perform request to create status_page: %s", err)
	}

	data, err := UnmarshalData(resp.Body, new(StatusPage))
	resp.Body.Close()
	if err != nil {
		return nil, fmt.Errorf("Error unmarshaling status_page: %w", err)
	}

	return data.(*StatusPage), nil
}

func (c *Client) GetStatusPage(id string) (*StatusPage, error) {
	req, err := rootlygo.NewGetStatusPageRequest(c.Rootly.Server, id)
	if err != nil {
		return nil, fmt.Errorf("Error building request: %w", err)
	}

	resp, err := c.Do(req)
	if err != nil {
		return nil, fmt.Errorf("Failed to make request to get status_page: %w", err)
	}

	data, err := UnmarshalData(resp.Body, new(StatusPage))
	resp.Body.Close()
	if err != nil {
		return nil, fmt.Errorf("Error unmarshaling status_page: %w", err)
	}

	return data.(*StatusPage), nil
}

func (c *Client) UpdateStatusPage(id string, status_page *StatusPage) (*StatusPage, error) {
	buffer, err := MarshalData(status_page)
	if err != nil {
		return nil, fmt.Errorf("Error marshaling status_page: %w", err)
	}

	req, err := rootlygo.NewUpdateStatusPageRequestWithBody(c.Rootly.Server, id, c.ContentType, buffer)
	if err != nil {
		return nil, fmt.Errorf("Error building request: %w", err)
	}
	resp, err := c.Do(req)
	if err != nil {
		return nil, fmt.Errorf("Failed to make request to update status_page: %w", err)
	}

	data, err := UnmarshalData(resp.Body, new(StatusPage))
	resp.Body.Close()
	if err != nil {
		return nil, fmt.Errorf("Error unmarshaling status_page: %w", err)
	}

	return data.(*StatusPage), nil
}

func (c *Client) DeleteStatusPage(id string) error {
	req, err := rootlygo.NewDeleteStatusPageRequest(c.Rootly.Server, id)
	if err != nil {
		return fmt.Errorf("Error building request: %w", err)
	}

	resp, err := c.Do(req)
	if err != nil {
		return fmt.Errorf("Failed to make request to delete status_page: %w", err)
	}
	resp.Body.Close()

	return nil
}
