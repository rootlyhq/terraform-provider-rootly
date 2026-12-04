// Hand-maintained: escalation_level is excluded from client codegen (see tools/generate.js)
// because Delay and Position must be nullable *int. A plain int cannot distinguish "caller never set
// delay" from "caller explicitly set delay to 0", and both cases need distinct wire behaviour:
// the former must be omitted from the payload, the latter must be sent as 0.

package client

import (
	"fmt"
	"reflect"

	"github.com/rootlyhq/jsonapi"
	rootlygo "github.com/rootlyhq/terraform-provider-rootly/v5/schema"
)

type EscalationLevel struct {
	ID                                          string        `jsonapi:"primary,escalation_levels"`
	EscalationPolicyId                          string        `jsonapi:"attr,escalation_policy_id,omitempty"`
	EscalationPolicyPathId                      string        `jsonapi:"attr,escalation_policy_path_id,omitempty"`
	PagingStrategyConfigurationStrategy         string        `jsonapi:"attr,paging_strategy_configuration_strategy,omitempty"`
	PagingStrategyConfigurationScheduleStrategy string        `jsonapi:"attr,paging_strategy_configuration_schedule_strategy,omitempty"`
	PagingStrategyConfigurationRepeats          int           `jsonapi:"attr,paging_strategy_configuration_repeats,omitempty"`
	PagingStrategyConfigurationRepeatsMode      string        `jsonapi:"attr,paging_strategy_configuration_repeats_mode,omitempty"`
	PagingStrategyConfigurationRotationScope    string        `jsonapi:"attr,paging_strategy_configuration_rotation_scope,omitempty"`
	PagingStrategyConfigurationPageUsersCount   int           `jsonapi:"attr,paging_strategy_configuration_page_users_count,omitempty"`
	Delay                                       *int          `jsonapi:"attr,delay,omitempty"`
	Position                                    *int          `jsonapi:"attr,position,omitempty"`
	NotificationTargetParams                    []interface{} `jsonapi:"attr,notification_target_params,omitempty"`
}

func (c *Client) ListEscalationLevels(id string, params *rootlygo.ListEscalationLevelsParams) ([]interface{}, error) {
	req, err := rootlygo.NewListEscalationLevelsRequest(c.Rootly.Server, id, params)
	if err != nil {
		return nil, fmt.Errorf("Error building request: %w", err)
	}

	resp, err := c.Do(req)
	if err != nil {
		return nil, fmt.Errorf("Failed to make request: %w", err)
	}

	escalation_levels, err := jsonapi.UnmarshalManyPayload(resp.Body, reflect.TypeOf(new(EscalationLevel)))
	resp.Body.Close()
	if err != nil {
		return nil, fmt.Errorf("Error unmarshaling: %w", err)
	}

	return escalation_levels, nil
}

func (c *Client) CreateEscalationLevel(d *EscalationLevel) (*EscalationLevel, error) {
	buffer, err := MarshalData(d)
	if err != nil {
		return nil, fmt.Errorf("Error marshaling escalation_level: %w", err)
	}

	req, err := rootlygo.NewCreateEscalationLevelRequestWithBody(c.Rootly.Server, d.EscalationPolicyId, c.ContentType, buffer)
	if err != nil {
		return nil, fmt.Errorf("Error building request: %w", err)
	}
	resp, err := c.Do(req)
	if err != nil {
		return nil, fmt.Errorf("Failed to perform request to create escalation_level: %s", err)
	}

	data, err := UnmarshalData(resp.Body, new(EscalationLevel))
	resp.Body.Close()
	if err != nil {
		return nil, fmt.Errorf("Error unmarshaling escalation_level: %w", err)
	}

	return data.(*EscalationLevel), nil
}

func (c *Client) GetEscalationLevel(id string) (*EscalationLevel, error) {
	req, err := rootlygo.NewGetEscalationLevelRequest(c.Rootly.Server, id)
	if err != nil {
		return nil, fmt.Errorf("Error building request: %w", err)
	}

	resp, err := c.Do(req)
	if err != nil {
		return nil, fmt.Errorf("Failed to make request to get escalation_level: %w", err)
	}

	data, err := UnmarshalData(resp.Body, new(EscalationLevel))
	resp.Body.Close()
	if err != nil {
		return nil, fmt.Errorf("Error unmarshaling escalation_level: %w", err)
	}

	return data.(*EscalationLevel), nil
}

func (c *Client) UpdateEscalationLevel(id string, escalation_level *EscalationLevel) (*EscalationLevel, error) {
	buffer, err := MarshalData(escalation_level)
	if err != nil {
		return nil, fmt.Errorf("Error marshaling escalation_level: %w", err)
	}

	req, err := rootlygo.NewUpdateEscalationLevelRequestWithBody(c.Rootly.Server, id, c.ContentType, buffer)
	if err != nil {
		return nil, fmt.Errorf("Error building request: %w", err)
	}
	resp, err := c.Do(req)
	if err != nil {
		return nil, fmt.Errorf("Failed to make request to update escalation_level: %w", err)
	}

	data, err := UnmarshalData(resp.Body, new(EscalationLevel))
	resp.Body.Close()
	if err != nil {
		return nil, fmt.Errorf("Error unmarshaling escalation_level: %w", err)
	}

	return data.(*EscalationLevel), nil
}

func (c *Client) DeleteEscalationLevel(id string) error {
	req, err := rootlygo.NewDeleteEscalationLevelRequest(c.Rootly.Server, id)
	if err != nil {
		return fmt.Errorf("Error building request: %w", err)
	}

	_, err = c.Do(req)
	if err != nil {
		return fmt.Errorf("Failed to make request to delete escalation_level: %w", err)
	}

	return nil
}
