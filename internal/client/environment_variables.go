package client

import (
	"context"
	"net/http"
)

// EnvironmentVariable is a Kinde environment variable. Value is nil for
// secret variables, which are write-only.
type EnvironmentVariable struct {
	ID        string  `json:"id"`
	Key       string  `json:"key"`
	Value     *string `json:"value,omitempty"`
	IsSecret  bool    `json:"is_secret"`
	CreatedOn *string `json:"created_on,omitempty"`
}

// CreateEnvironmentVariableRequest is the body for CreateEnvironmentVariable.
type CreateEnvironmentVariableRequest struct {
	Key      string `json:"key"`
	Value    string `json:"value"`
	IsSecret *bool  `json:"is_secret,omitempty"`
}

// UpdateEnvironmentVariableRequest is the body for UpdateEnvironmentVariable.
// Nil fields are omitted and left unchanged.
type UpdateEnvironmentVariableRequest struct {
	Key      *string `json:"key,omitempty"`
	Value    *string `json:"value,omitempty"`
	IsSecret *bool   `json:"is_secret,omitempty"`
}

type environmentVariableEnvelope struct {
	EnvironmentVariable *EnvironmentVariable `json:"environment_variable"`
}

// CreateEnvironmentVariable creates an environment variable and returns it
// (only ID is populated by the create response).
func (c *Client) CreateEnvironmentVariable(ctx context.Context, req CreateEnvironmentVariableRequest) (*EnvironmentVariable, error) {
	var env environmentVariableEnvelope
	if err := c.do(ctx, http.MethodPost, "/api/v1/environment_variables", nil, req, &env); err != nil {
		return nil, err
	}
	if env.EnvironmentVariable == nil {
		return nil, errMissingEntity("environment_variable")
	}
	return env.EnvironmentVariable, nil
}

// GetEnvironmentVariable fetches an environment variable by ID.
func (c *Client) GetEnvironmentVariable(ctx context.Context, id string) (*EnvironmentVariable, error) {
	var env environmentVariableEnvelope
	if err := c.do(ctx, http.MethodGet, "/api/v1/environment_variables/"+id, nil, nil, &env); err != nil {
		return nil, err
	}
	if env.EnvironmentVariable == nil {
		return nil, errMissingEntity("environment_variable")
	}
	return env.EnvironmentVariable, nil
}

// UpdateEnvironmentVariable updates an environment variable.
func (c *Client) UpdateEnvironmentVariable(ctx context.Context, id string, req UpdateEnvironmentVariableRequest) error {
	return c.do(ctx, http.MethodPatch, "/api/v1/environment_variables/"+id, nil, req, nil)
}

// DeleteEnvironmentVariable deletes an environment variable.
func (c *Client) DeleteEnvironmentVariable(ctx context.Context, id string) error {
	return c.do(ctx, http.MethodDelete, "/api/v1/environment_variables/"+id, nil, nil, nil)
}
