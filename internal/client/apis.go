package client

import (
	"context"
	"net/http"
)

// API is a Kinde API (resource server).
type API struct {
	ID              string  `json:"id"`
	Name            *string `json:"name,omitempty"`
	Audience        *string `json:"audience,omitempty"`
	IsManagementAPI *bool   `json:"is_management_api,omitempty"`
}

// CreateAPIRequest is the body for CreateAPI.
type CreateAPIRequest struct {
	Name     string `json:"name"`
	Audience string `json:"audience"`
}

type apiEnvelope struct {
	API *API `json:"api"`
}

// CreateAPI registers a new API and returns it (only ID is populated by the
// create response).
func (c *Client) CreateAPI(ctx context.Context, req CreateAPIRequest) (*API, error) {
	var env apiEnvelope
	if err := c.do(ctx, http.MethodPost, "/api/v1/apis", nil, req, &env); err != nil {
		return nil, err
	}
	if env.API == nil {
		return nil, errMissingEntity("api")
	}
	return env.API, nil
}

// GetAPI fetches an API by ID.
func (c *Client) GetAPI(ctx context.Context, id string) (*API, error) {
	var env apiEnvelope
	if err := c.do(ctx, http.MethodGet, "/api/v1/apis/"+id, nil, nil, &env); err != nil {
		return nil, err
	}
	if env.API == nil {
		return nil, errMissingEntity("api")
	}
	return env.API, nil
}

// DeleteAPI deletes an API.
func (c *Client) DeleteAPI(ctx context.Context, id string) error {
	return c.do(ctx, http.MethodDelete, "/api/v1/apis/"+id, nil, nil, nil)
}

// APIScope is a scope attached to an API.
type APIScope struct {
	ID  string `json:"id"`
	Key string `json:"key"`
}

// APIListItem is a single entry from ListAPIs.
type APIListItem struct {
	ID              string     `json:"id"`
	Name            string     `json:"name"`
	Audience        string     `json:"audience"`
	IsManagementAPI bool       `json:"is_management_api"`
	Scopes          []APIScope `json:"scopes,omitempty"`
}

// ListAPIs returns all APIs. The endpoint is not paginated.
func (c *Client) ListAPIs(ctx context.Context) ([]APIListItem, error) {
	var env struct {
		APIs []APIListItem `json:"apis"`
	}
	if err := c.do(ctx, http.MethodGet, "/api/v1/apis", nil, nil, &env); err != nil {
		return nil, err
	}
	return env.APIs, nil
}
