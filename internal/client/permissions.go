package client

import (
	"context"
	"fmt"
	"net/http"
)

// Permission is a Kinde permission.
type Permission struct {
	ID          string `json:"id"`
	Key         string `json:"key"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

// PermissionRequest is the body for CreatePermission and UpdatePermission.
type PermissionRequest struct {
	Name        string  `json:"name"`
	Key         string  `json:"key"`
	Description *string `json:"description,omitempty"`
}

// CreatePermission creates a permission. The API does not return the created
// permission's ID; use FindPermissionByKey to resolve it.
func (c *Client) CreatePermission(ctx context.Context, req PermissionRequest) error {
	return c.do(ctx, http.MethodPost, "/api/v1/permissions", nil, req, nil)
}

// UpdatePermission updates a permission.
func (c *Client) UpdatePermission(ctx context.Context, id string, req PermissionRequest) error {
	return c.do(ctx, http.MethodPatch, "/api/v1/permissions/"+id, nil, req, nil)
}

// DeletePermission deletes a permission.
func (c *Client) DeletePermission(ctx context.Context, id string) error {
	return c.do(ctx, http.MethodDelete, "/api/v1/permissions/"+id, nil, nil, nil)
}

// ListPermissions returns all permissions, following pagination.
func (c *Client) ListPermissions(ctx context.Context) ([]Permission, error) {
	type page struct {
		Permissions []Permission `json:"permissions"`
		NextToken   string       `json:"next_token"`
	}
	var out []Permission
	err := paginate(ctx, c, "/api/v1/permissions", func(p *page) string {
		out = append(out, p.Permissions...)
		return p.NextToken
	})
	return out, err
}

// FindPermissionByKey looks a permission up by its key. Returns ErrNotFound
// if no permission has the key.
func (c *Client) FindPermissionByKey(ctx context.Context, key string) (*Permission, error) {
	return c.findPermission(ctx, func(p Permission) bool { return p.Key == key }, "key "+key)
}

// FindPermissionByID looks a permission up by its ID. Returns ErrNotFound if
// no permission has the ID.
func (c *Client) FindPermissionByID(ctx context.Context, id string) (*Permission, error) {
	return c.findPermission(ctx, func(p Permission) bool { return p.ID == id }, "id "+id)
}

func (c *Client) findPermission(ctx context.Context, match func(Permission) bool, desc string) (*Permission, error) {
	perms, err := c.ListPermissions(ctx)
	if err != nil {
		return nil, err
	}
	for _, p := range perms {
		if match(p) {
			return &p, nil
		}
	}
	return nil, fmt.Errorf("permission with %s: %w", desc, ErrNotFound)
}
