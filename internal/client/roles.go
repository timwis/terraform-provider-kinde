package client

import (
	"context"
	"net/http"
)

// Role is a Kinde role.
type Role struct {
	ID            string  `json:"id"`
	Key           *string `json:"key,omitempty"`
	Name          *string `json:"name,omitempty"`
	Description   *string `json:"description,omitempty"`
	IsDefaultRole *bool   `json:"is_default_role,omitempty"`
}

// CreateRoleRequest is the body for CreateRole.
type CreateRoleRequest struct {
	Name                   string  `json:"name"`
	Key                    string  `json:"key"`
	Description            *string `json:"description,omitempty"`
	IsDefaultRole          *bool   `json:"is_default_role,omitempty"`
	AssignmentPermissionID *string `json:"assignment_permission_id,omitempty"`
}

// UpdateRoleRequest is the body for UpdateRole. Name and Key are required by
// the API.
type UpdateRoleRequest struct {
	Name                   string  `json:"name"`
	Key                    string  `json:"key"`
	Description            *string `json:"description,omitempty"`
	IsDefaultRole          *bool   `json:"is_default_role,omitempty"`
	AssignmentPermissionID *string `json:"assignment_permission_id,omitempty"`
}

type roleEnvelope struct {
	Role *Role `json:"role"`
}

// CreateRole creates a role and returns it (only ID is populated by the
// create response).
func (c *Client) CreateRole(ctx context.Context, req CreateRoleRequest) (*Role, error) {
	var env roleEnvelope
	if err := c.do(ctx, http.MethodPost, "/api/v1/roles", nil, req, &env); err != nil {
		return nil, err
	}
	if env.Role == nil {
		return nil, errMissingEntity("role")
	}
	return env.Role, nil
}

// GetRole fetches a role by ID.
func (c *Client) GetRole(ctx context.Context, id string) (*Role, error) {
	var env roleEnvelope
	if err := c.do(ctx, http.MethodGet, "/api/v1/roles/"+id, nil, nil, &env); err != nil {
		return nil, err
	}
	if env.Role == nil {
		return nil, errMissingEntity("role")
	}
	return env.Role, nil
}

// UpdateRole updates a role.
func (c *Client) UpdateRole(ctx context.Context, id string, req UpdateRoleRequest) error {
	return c.do(ctx, http.MethodPatch, "/api/v1/roles/"+id, nil, req, nil)
}

// DeleteRole deletes a role.
func (c *Client) DeleteRole(ctx context.Context, id string) error {
	return c.do(ctx, http.MethodDelete, "/api/v1/roles/"+id, nil, nil, nil)
}
