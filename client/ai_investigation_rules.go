package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
)

// Hand-maintained: the swagger names the write schemas investigation_rule_create/_update
// rather than new_/update_, and conditions are nested objects, which tools/generate.js
// does not handle.
type AiInvestigationRule struct {
	ID              string                         `json:"-"`
	Name            string                         `json:"name"`
	ResourceType    string                         `json:"resource_type"`
	Status          string                         `json:"status,omitempty"`
	Instruction     *string                        `json:"instruction"`
	CooldownSeconds *int                           `json:"cooldown_seconds,omitempty"`
	Position        *int                           `json:"position,omitempty"`
	Conditions      []AiInvestigationRuleCondition `json:"conditions"`
}

type AiInvestigationRuleCondition struct {
	Field    string   `json:"field"`
	Key      *string  `json:"key"`
	Operator string   `json:"operator"`
	Values   []string `json:"values"`
}

type aiInvestigationRuleDocument struct {
	Data struct {
		ID         string              `json:"id,omitempty"`
		Type       string              `json:"type"`
		Attributes AiInvestigationRule `json:"attributes"`
	} `json:"data"`
}

func (c *Client) CreateAiInvestigationRule(rule *AiInvestigationRule) (*AiInvestigationRule, error) {
	return c.doAiInvestigationRule(http.MethodPost, "", rule)
}

func (c *Client) GetAiInvestigationRule(id string) (*AiInvestigationRule, error) {
	return c.doAiInvestigationRule(http.MethodGet, id, nil)
}

func (c *Client) UpdateAiInvestigationRule(id string, rule *AiInvestigationRule) (*AiInvestigationRule, error) {
	return c.doAiInvestigationRule(http.MethodPut, id, rule)
}

func (c *Client) DeleteAiInvestigationRule(id string) error {
	_, err := c.doAiInvestigationRule(http.MethodDelete, id, nil)
	return err
}

func (c *Client) doAiInvestigationRule(method, id string, rule *AiInvestigationRule) (*AiInvestigationRule, error) {
	path := []string{"v1/ai/sre/investigation_rules"}
	if id != "" {
		path = append(path, url.PathEscape(id))
	}
	endpoint, err := url.JoinPath(c.Rootly.Server, path...)
	if err != nil {
		return nil, fmt.Errorf("Error building request: %w", err)
	}

	var body []byte
	if rule != nil {
		doc := aiInvestigationRuleDocument{}
		doc.Data.Type = "investigation_rules"
		doc.Data.Attributes = *rule
		if doc.Data.Attributes.Conditions == nil {
			doc.Data.Attributes.Conditions = []AiInvestigationRuleCondition{}
		}
		if body, err = json.Marshal(doc); err != nil {
			return nil, fmt.Errorf("Error marshaling ai_investigation_rule: %w", err)
		}
	}

	req, err := http.NewRequest(method, endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("Error building request: %w", err)
	}
	resp, err := c.Do(req)
	if err != nil {
		return nil, fmt.Errorf("Failed to make request to %s ai_investigation_rule: %w", method, err)
	}
	defer resp.Body.Close()

	var doc aiInvestigationRuleDocument
	if err := json.NewDecoder(resp.Body).Decode(&doc); err != nil {
		return nil, fmt.Errorf("Error unmarshaling ai_investigation_rule: %w", err)
	}
	result := doc.Data.Attributes
	result.ID = doc.Data.ID
	return &result, nil
}
