package client

import (
	"fmt"
	"reflect"

	"github.com/rootlyhq/jsonapi"
	rootlygo "github.com/rootlyhq/terraform-provider-rootly/v5/schema"
)

type EscalationPath struct {
	ID                       string        `jsonapi:"primary,escalation_paths"`
	Name                     string        `jsonapi:"attr,name,omitempty"`
	Default                  *bool         `jsonapi:"attr,default,omitempty"`
	NotificationType         string        `jsonapi:"attr,notification_type,omitempty"`
	PathType                 string        `jsonapi:"attr,path_type,omitempty"`
	AfterDeferralBehavior    string        `jsonapi:"attr,after_deferral_behavior,omitempty"`
	AfterDeferralPathId      string        `jsonapi:"attr,after_deferral_path_id,omitempty"`
	EscalationPolicyId       string        `jsonapi:"attr,escalation_policy_id,omitempty"`
	MatchMode                string        `jsonapi:"attr,match_mode,omitempty"`
	Position                 int           `jsonapi:"attr,position,omitempty"`
	Repeat                   *bool         `jsonapi:"attr,repeat,omitempty"`
	RepeatCount              int           `jsonapi:"attr,repeat_count,omitempty"`
	InitialDelay             *int          `jsonapi:"attr,initial_delay,omitempty"`
	RetriggerTimeoutMinutes  *int          `jsonapi:"attr,retrigger_timeout_minutes"`
	Rules                    []interface{} `jsonapi:"attr,rules,omitempty"`
	NotificationTypeRules    []interface{} `jsonapi:"attr,notification_type_rules,omitempty"`
	NotificationTypeFallback string        `jsonapi:"attr,notification_type_fallback,omitempty"`
	TimeRestrictionTimeZone  string        `jsonapi:"attr,time_restriction_time_zone,omitempty"`
	TimeRestrictions         []interface{} `jsonapi:"attr,time_restrictions,omitempty"`
}

func (c *Client) ListEscalationPaths(id string, params *rootlygo.ListEscalationPathsParams) ([]interface{}, error) {
	req, err := rootlygo.NewListEscalationPathsRequest(c.Rootly.Server, id, params)
	if err != nil {
		return nil, fmt.Errorf("Error building request: %w", err)
	}

	resp, err := c.Do(req)
	if err != nil {
		return nil, fmt.Errorf("Failed to make request: %w", err)
	}

	escalation_paths, err := jsonapi.UnmarshalManyPayload(resp.Body, reflect.TypeOf(new(EscalationPath)))
	resp.Body.Close()
	if err != nil {
		return nil, fmt.Errorf("Error unmarshaling: %w", err)
	}

	return escalation_paths, nil
}

func (c *Client) CreateEscalationPath(d *EscalationPath) (*EscalationPath, error) {
	buffer, err := MarshalData(d)
	if err != nil {
		return nil, fmt.Errorf("Error marshaling escalation_path: %w", err)
	}

	req, err := rootlygo.NewCreateEscalationPathRequestWithBody(c.Rootly.Server, d.EscalationPolicyId, c.ContentType, buffer)
	if err != nil {
		return nil, fmt.Errorf("Error building request: %w", err)
	}
	resp, err := c.Do(req)
	if err != nil {
		return nil, fmt.Errorf("Failed to perform request to create escalation_path: %s", err)
	}

	data, err := UnmarshalData(resp.Body, new(EscalationPath))
	resp.Body.Close()
	if err != nil {
		return nil, fmt.Errorf("Error unmarshaling escalation_path: %w", err)
	}

	return data.(*EscalationPath), nil
}

func (c *Client) GetEscalationPath(id string) (*EscalationPath, error) {
	req, err := rootlygo.NewGetEscalationPathRequest(c.Rootly.Server, id, nil)
	if err != nil {
		return nil, fmt.Errorf("Error building request: %w", err)
	}

	resp, err := c.Do(req)
	if err != nil {
		return nil, fmt.Errorf("Failed to make request to get escalation_path: %w", err)
	}

	data, err := UnmarshalData(resp.Body, new(EscalationPath))
	resp.Body.Close()
	if err != nil {
		return nil, fmt.Errorf("Error unmarshaling escalation_path: %w", err)
	}

	return data.(*EscalationPath), nil
}

func (c *Client) UpdateEscalationPath(id string, escalation_path *EscalationPath) (*EscalationPath, error) {
	buffer, err := MarshalData(escalation_path)
	if err != nil {
		return nil, fmt.Errorf("Error marshaling escalation_path: %w", err)
	}

	req, err := rootlygo.NewUpdateEscalationPathRequestWithBody(c.Rootly.Server, id, c.ContentType, buffer)
	if err != nil {
		return nil, fmt.Errorf("Error building request: %w", err)
	}
	resp, err := c.Do(req)
	if err != nil {
		return nil, fmt.Errorf("Failed to make request to update escalation_path: %w", err)
	}

	data, err := UnmarshalData(resp.Body, new(EscalationPath))
	resp.Body.Close()
	if err != nil {
		return nil, fmt.Errorf("Error unmarshaling escalation_path: %w", err)
	}

	return data.(*EscalationPath), nil
}

func (c *Client) DeleteEscalationPath(id string) error {
	req, err := rootlygo.NewDeleteEscalationPathRequest(c.Rootly.Server, id)
	if err != nil {
		return fmt.Errorf("Error building request: %w", err)
	}

	_, err = c.Do(req)
	if err != nil {
		return fmt.Errorf("Failed to make request to delete escalation_path: %w", err)
	}

	return nil
}
