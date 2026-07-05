package client

import (
	"context"
	"net/http"
)

// Application is a Kinde application (client). Pointer fields are absent from
// some API responses.
type Application struct {
	ID              string  `json:"id"`
	Name            *string `json:"name,omitempty"`
	Type            *string `json:"type,omitempty"`
	ClientID        *string `json:"client_id,omitempty"`
	ClientSecret    *string `json:"client_secret,omitempty"`
	LoginURI        *string `json:"login_uri,omitempty"`
	HomepageURI     *string `json:"homepage_uri,omitempty"`
	HasCancelButton *bool   `json:"has_cancel_button,omitempty"`
}

// CreateApplicationRequest is the body for CreateApplication.
type CreateApplicationRequest struct {
	Name    string  `json:"name"`
	Type    string  `json:"type"`
	OrgCode *string `json:"org_code,omitempty"`
}

// UpdateApplicationRequest is the body for UpdateApplication. Nil fields are
// omitted and left unchanged.
type UpdateApplicationRequest struct {
	Name        *string `json:"name,omitempty"`
	LoginURI    *string `json:"login_uri,omitempty"`
	HomepageURI *string `json:"homepage_uri,omitempty"`
}

type applicationEnvelope struct {
	Application *Application `json:"application"`
}

// CreateApplication creates an application and returns it (ID, client ID and
// client secret are populated from the create response).
func (c *Client) CreateApplication(ctx context.Context, req CreateApplicationRequest) (*Application, error) {
	var env applicationEnvelope
	if err := c.do(ctx, http.MethodPost, "/api/v1/applications", nil, req, &env); err != nil {
		return nil, err
	}
	if env.Application == nil {
		return nil, errMissingEntity("application")
	}
	return env.Application, nil
}

// GetApplication fetches an application by ID.
func (c *Client) GetApplication(ctx context.Context, id string) (*Application, error) {
	var env applicationEnvelope
	if err := c.do(ctx, http.MethodGet, "/api/v1/applications/"+id, nil, nil, &env); err != nil {
		return nil, err
	}
	if env.Application == nil {
		return nil, errMissingEntity("application")
	}
	return env.Application, nil
}

// UpdateApplication updates an application's settings.
func (c *Client) UpdateApplication(ctx context.Context, id string, req UpdateApplicationRequest) error {
	return c.do(ctx, http.MethodPatch, "/api/v1/applications/"+id, nil, req, nil)
}

// DeleteApplication deletes an application.
func (c *Client) DeleteApplication(ctx context.Context, id string) error {
	return c.do(ctx, http.MethodDelete, "/api/v1/applications/"+id, nil, nil, nil)
}

// ApplicationListItem is a single entry from ListApplications.
type ApplicationListItem struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Type string `json:"type"`
}

// ListApplications returns all applications, following pagination.
func (c *Client) ListApplications(ctx context.Context) ([]ApplicationListItem, error) {
	type page struct {
		Applications []ApplicationListItem `json:"applications"`
		NextToken    string                `json:"next_token"`
	}
	var out []ApplicationListItem
	err := paginate(ctx, c, "/api/v1/applications", func(p *page) string {
		out = append(out, p.Applications...)
		return p.NextToken
	})
	return out, err
}
