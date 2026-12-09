package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

// Hand-maintained: instructions are fixed slots addressed by surface, with no create
// endpoint and a nullable, per-version id, so tools/generate.js cannot build this client.
type AiInstruction struct {
	Surface   string
	Body      string
	Source    string
	UpdatedAt string
}

type aiInstructionDocument struct {
	Data struct {
		Type       string `json:"type"`
		Attributes struct {
			Surface   string  `json:"surface,omitempty"`
			Body      *string `json:"body"`
			Source    string  `json:"source,omitempty"`
			UpdatedAt *string `json:"updated_at,omitempty"`
		} `json:"attributes"`
	} `json:"data"`
}

func (c *Client) GetAiInstruction(surface string) (*AiInstruction, error) {
	return c.doAiInstruction(http.MethodGet, surface, nil)
}

func (c *Client) PutAiInstruction(surface, body string) (*AiInstruction, error) {
	payload := aiInstructionDocument{}
	payload.Data.Type = "ai_instructions"
	payload.Data.Attributes.Body = &body
	encoded, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("Error marshaling ai_instruction: %w", err)
	}
	return c.doAiInstruction(http.MethodPut, surface, encoded)
}

func (c *Client) DeleteAiInstruction(surface string) error {
	req, err := c.aiInstructionRequest(http.MethodDelete, surface, nil)
	if err != nil {
		return err
	}
	resp, err := c.Do(req)
	if err != nil {
		return fmt.Errorf("Failed to make request to delete ai_instruction: %w", err)
	}
	resp.Body.Close()
	return nil
}

func (c *Client) doAiInstruction(method, surface string, body []byte) (*AiInstruction, error) {
	req, err := c.aiInstructionRequest(method, surface, body)
	if err != nil {
		return nil, err
	}
	resp, err := c.Do(req)
	if err != nil {
		return nil, fmt.Errorf("Failed to make request to %s ai_instruction: %w", strings.ToLower(method), err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNoContent {
		return nil, fmt.Errorf("Rootly cleared the %s instruction instead of saving it: the body was blank", surface)
	}

	var doc aiInstructionDocument
	if err := json.NewDecoder(resp.Body).Decode(&doc); err != nil {
		return nil, fmt.Errorf("Error unmarshaling ai_instruction: %w", err)
	}

	attributes := doc.Data.Attributes
	instruction := &AiInstruction{Surface: attributes.Surface, Source: attributes.Source}
	if attributes.Body != nil {
		instruction.Body = *attributes.Body
	}
	if attributes.UpdatedAt != nil {
		instruction.UpdatedAt = *attributes.UpdatedAt
	}
	return instruction, nil
}

func (c *Client) aiInstructionRequest(method, surface string, body []byte) (*http.Request, error) {
	endpoint, err := url.JoinPath(c.Rootly.Server, "v1/ai/sre/instructions", url.PathEscape(surface))
	if err != nil {
		return nil, fmt.Errorf("Error building request: %w", err)
	}
	req, err := http.NewRequest(method, endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("Error building request: %w", err)
	}
	return req, nil
}
