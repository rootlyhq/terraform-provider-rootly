package apiclient

import (
	"bytes"
	"context"
	"io"

	"github.com/rootlyhq/jsonapi"
)

// AlertConfiguration is the org's single alert configuration record. Attributes the caller leaves unspecified
// are omitted from the PUT body: the API rejects (403) attributes whose feature is not enabled, even as null.
type AlertConfiguration struct {
	ID                              string                                                `jsonapi:"primary,alert_configurations"`
	DefaultUserNotificationSettings jsonapi.NullableAttr[DefaultUserNotificationSettings] `jsonapi:"attr,default_user_notification_settings,omitempty"`
	AlertAcknowledgment             jsonapi.NullableAttr[AlertAcknowledgment]             `jsonapi:"attr,alert_acknowledgment,omitempty"`
	ManualPagingFormSettings        jsonapi.NullableAttr[[]string]                        `jsonapi:"attr,manual_paging_form_settings,omitempty"`
	ManualPagingUrgencyIds          jsonapi.NullableAttr[[]string]                        `jsonapi:"attr,manual_paging_urgency_ids,omitempty"`
}

type DefaultUserNotificationSettings struct {
	AudibleContactTypes jsonapi.NullableAttr[[]string] `jsonapi:"attr,audible_contact_types,omitempty"`
	QuietContactTypes   jsonapi.NullableAttr[[]string] `jsonapi:"attr,quiet_contact_types,omitempty"`
}

type AlertAcknowledgment struct {
	TimeoutEnabled        jsonapi.NullableAttr[bool]  `jsonapi:"attr,timeout_enabled,omitempty"`
	TimeoutMinutes        jsonapi.NullableAttr[int64] `jsonapi:"attr,timeout_minutes,omitempty"`
	RetriggerManualAlerts jsonapi.NullableAttr[bool]  `jsonapi:"attr,retrigger_manual_alerts,omitempty"`
}

func (c *Client) GetAlertConfiguration(ctx context.Context) (*AlertConfiguration, error) {
	httpResp, err := c.ClientWithResponses.GetAlertConfiguration(ctx)
	if err != nil {
		return nil, err
	}

	defer httpResp.Body.Close()
	body, err := io.ReadAll(httpResp.Body)
	if err != nil {
		return nil, err
	}

	var resp AlertConfiguration
	if err := jsonapi.UnmarshalPayload(bytes.NewReader(body), &resp); err != nil {
		return nil, err
	}

	return &resp, nil
}

func (c *Client) UpdateAlertConfiguration(ctx context.Context, req AlertConfiguration) (*AlertConfiguration, error) {
	var buf bytes.Buffer
	if err := jsonapi.MarshalPayload(&buf, &req); err != nil {
		return nil, err
	}

	httpResp, err := c.ClientWithResponses.UpdateAlertConfigurationWithBody(ctx, "application/vnd.api+json", bytes.NewReader(buf.Bytes()))
	if err != nil {
		return nil, err
	}

	defer httpResp.Body.Close()
	body, err := io.ReadAll(httpResp.Body)
	if err != nil {
		return nil, err
	}

	var resp AlertConfiguration
	if err := jsonapi.UnmarshalPayload(bytes.NewReader(body), &resp); err != nil {
		return nil, err
	}

	return &resp, nil
}
