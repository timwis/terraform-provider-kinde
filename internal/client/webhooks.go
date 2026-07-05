package client

import (
	"context"
	"fmt"
	"net/http"
)

// Webhook is a Kinde webhook.
type Webhook struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Endpoint    string   `json:"endpoint"`
	Description *string  `json:"description,omitempty"`
	EventTypes  []string `json:"event_types,omitempty"`
	CreatedOn   *string  `json:"created_on,omitempty"`
}

// CreateWebhookRequest is the body for CreateWebhook.
type CreateWebhookRequest struct {
	Name        string   `json:"name"`
	Endpoint    string   `json:"endpoint"`
	EventTypes  []string `json:"event_types"`
	Description *string  `json:"description,omitempty"`
}

// UpdateWebhookRequest is the body for UpdateWebhook. The endpoint cannot be
// changed after creation.
type UpdateWebhookRequest struct {
	Name        string   `json:"name"`
	EventTypes  []string `json:"event_types"`
	Description *string  `json:"description,omitempty"`
}

// CreateWebhook creates a webhook and returns it (only ID and endpoint are
// populated by the create response).
func (c *Client) CreateWebhook(ctx context.Context, req CreateWebhookRequest) (*Webhook, error) {
	var env struct {
		Webhook *Webhook `json:"webhook"`
	}
	if err := c.do(ctx, http.MethodPost, "/api/v1/webhooks", nil, req, &env); err != nil {
		return nil, err
	}
	if env.Webhook == nil {
		return nil, errMissingEntity("webhook")
	}
	return env.Webhook, nil
}

// ListWebhooks returns all webhooks.
func (c *Client) ListWebhooks(ctx context.Context) ([]Webhook, error) {
	var env struct {
		Webhooks []Webhook `json:"webhooks"`
	}
	if err := c.do(ctx, http.MethodGet, "/api/v1/webhooks", nil, nil, &env); err != nil {
		return nil, err
	}
	return env.Webhooks, nil
}

// GetWebhook looks a webhook up by ID via the list endpoint (the API has no
// get-by-id endpoint). Returns ErrNotFound if it does not exist.
func (c *Client) GetWebhook(ctx context.Context, id string) (*Webhook, error) {
	hooks, err := c.ListWebhooks(ctx)
	if err != nil {
		return nil, err
	}
	for _, h := range hooks {
		if h.ID == id {
			return &h, nil
		}
	}
	return nil, fmt.Errorf("webhook %s: %w", id, ErrNotFound)
}

// UpdateWebhook updates a webhook.
func (c *Client) UpdateWebhook(ctx context.Context, id string, req UpdateWebhookRequest) error {
	return c.do(ctx, http.MethodPatch, "/api/v1/webhooks/"+id, nil, req, nil)
}

// DeleteWebhook deletes a webhook.
func (c *Client) DeleteWebhook(ctx context.Context, id string) error {
	return c.do(ctx, http.MethodDelete, "/api/v1/webhooks/"+id, nil, nil, nil)
}
