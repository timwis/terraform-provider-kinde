package client

import (
	"context"
	"net/http"
	"net/url"
)

// Color is how the API represents a brand color in read responses (create
// and update requests use plain strings).
type Color struct {
	Raw string `json:"raw"`
	Hex string `json:"hex"`
	Hsl string `json:"hsl"`
}

// RawOrNil returns a pointer to the raw color string, or nil for a nil Color.
func (c *Color) RawOrNil() *string {
	if c == nil {
		return nil
	}
	return &c.Raw
}

// Organization is a Kinde organization as returned by GetOrganization.
type Organization struct {
	Code                    string   `json:"code"`
	Name                    *string  `json:"name,omitempty"`
	Handle                  *string  `json:"handle,omitempty"`
	ExternalID              *string  `json:"external_id,omitempty"`
	IsDefault               *bool    `json:"is_default,omitempty"`
	IsSuspended             *bool    `json:"is_suspended,omitempty"`
	IsAutoMembershipEnabled *bool    `json:"is_auto_membership_enabled,omitempty"`
	IsAllowRegistrations    *bool    `json:"is_allow_registrations,omitempty"`
	AllowedDomains          []string `json:"allowed_domains,omitempty"`
	BackgroundColor         *Color   `json:"background_color,omitempty"`
	BackgroundColorDark     *Color   `json:"background_color_dark,omitempty"`
	ButtonColor             *Color   `json:"button_color,omitempty"`
	ButtonColorDark         *Color   `json:"button_color_dark,omitempty"`
	ButtonTextColor         *Color   `json:"button_text_color,omitempty"`
	ButtonTextColorDark     *Color   `json:"button_text_color_dark,omitempty"`
	LinkColor               *Color   `json:"link_color,omitempty"`
	LinkColorDark           *Color   `json:"link_color_dark,omitempty"`
	ThemeCode               *string  `json:"theme_code,omitempty"`
	ColorScheme             *string  `json:"color_scheme,omitempty"`
	ButtonBorderRadius      *int64   `json:"button_border_radius,omitempty"`
	CardBorderRadius        *int64   `json:"card_border_radius,omitempty"`
	InputBorderRadius       *int64   `json:"input_border_radius,omitempty"`
	FaviconSvg              *string  `json:"favicon_svg,omitempty"`
	FaviconFallback         *string  `json:"favicon_fallback,omitempty"`
	Logo                    *string  `json:"logo,omitempty"`
	LogoDark                *string  `json:"logo_dark,omitempty"`
	SenderName              *string  `json:"sender_name,omitempty"`
	SenderEmail             *string  `json:"sender_email,omitempty"`
	CreatedOn               *string  `json:"created_on,omitempty"`
	SuspendedOn             *string  `json:"suspended_on,omitempty"`
}

// CreateOrganizationRequest is the body for CreateOrganization.
type CreateOrganizationRequest struct {
	Name                    string  `json:"name"`
	Handle                  *string `json:"handle,omitempty"`
	ExternalID              *string `json:"external_id,omitempty"`
	IsAutoMembershipEnabled *bool   `json:"is_auto_membership_enabled,omitempty"`
	BackgroundColor         *string `json:"background_color,omitempty"`
	BackgroundColorDark     *string `json:"background_color_dark,omitempty"`
	ButtonColor             *string `json:"button_color,omitempty"`
	ButtonColorDark         *string `json:"button_color_dark,omitempty"`
	ButtonTextColor         *string `json:"button_text_color,omitempty"`
	ButtonTextColorDark     *string `json:"button_text_color_dark,omitempty"`
	LinkColor               *string `json:"link_color,omitempty"`
	LinkColorDark           *string `json:"link_color_dark,omitempty"`
	ThemeCode               *string `json:"theme_code,omitempty"`
	SenderName              *string `json:"sender_name,omitempty"`
	SenderEmail             *string `json:"sender_email,omitempty"`
}

// UpdateOrganizationRequest is the body for UpdateOrganization. Nil fields
// are omitted and left unchanged.
type UpdateOrganizationRequest struct {
	Name                    *string  `json:"name,omitempty"`
	Handle                  *string  `json:"handle,omitempty"`
	ExternalID              *string  `json:"external_id,omitempty"`
	IsAutoMembershipEnabled *bool    `json:"is_auto_membership_enabled,omitempty"`
	IsSuspended             *bool    `json:"is_suspended,omitempty"`
	AllowedDomains          []string `json:"allowed_domains,omitempty"`
	BackgroundColor         *string  `json:"background_color,omitempty"`
	BackgroundColorDark     *string  `json:"background_color_dark,omitempty"`
	ButtonColor             *string  `json:"button_color,omitempty"`
	ButtonColorDark         *string  `json:"button_color_dark,omitempty"`
	ButtonTextColor         *string  `json:"button_text_color,omitempty"`
	ButtonTextColorDark     *string  `json:"button_text_color_dark,omitempty"`
	LinkColor               *string  `json:"link_color,omitempty"`
	LinkColorDark           *string  `json:"link_color_dark,omitempty"`
	ThemeCode               *string  `json:"theme_code,omitempty"`
	SenderName              *string  `json:"sender_name,omitempty"`
	SenderEmail             *string  `json:"sender_email,omitempty"`
}

// CreateOrganization creates an organization and returns its code.
func (c *Client) CreateOrganization(ctx context.Context, req CreateOrganizationRequest) (string, error) {
	var env struct {
		Organization *struct {
			Code string `json:"code"`
		} `json:"organization"`
	}
	if err := c.do(ctx, http.MethodPost, "/api/v1/organization", nil, req, &env); err != nil {
		return "", err
	}
	if env.Organization == nil || env.Organization.Code == "" {
		return "", errMissingEntity("organization")
	}
	return env.Organization.Code, nil
}

// GetOrganization fetches an organization by code.
func (c *Client) GetOrganization(ctx context.Context, code string) (*Organization, error) {
	var org Organization
	q := url.Values{"code": {code}}
	if err := c.do(ctx, http.MethodGet, "/api/v1/organization", q, nil, &org); err != nil {
		return nil, err
	}
	return &org, nil
}

// UpdateOrganization updates an organization.
func (c *Client) UpdateOrganization(ctx context.Context, code string, req UpdateOrganizationRequest) error {
	return c.do(ctx, http.MethodPatch, "/api/v1/organization/"+code, nil, req, nil)
}

// DeleteOrganization deletes an organization.
func (c *Client) DeleteOrganization(ctx context.Context, code string) error {
	return c.do(ctx, http.MethodDelete, "/api/v1/organization/"+code, nil, nil, nil)
}

// OrganizationListItem is a single entry from ListOrganizations.
type OrganizationListItem struct {
	Code                    string  `json:"code"`
	Name                    string  `json:"name"`
	Handle                  *string `json:"handle,omitempty"`
	ExternalID              *string `json:"external_id,omitempty"`
	IsDefault               bool    `json:"is_default"`
	IsAutoMembershipEnabled bool    `json:"is_auto_membership_enabled"`
}

// ListOrganizations returns all organizations, following pagination.
func (c *Client) ListOrganizations(ctx context.Context) ([]OrganizationListItem, error) {
	type page struct {
		Organizations []OrganizationListItem `json:"organizations"`
		NextToken     string                 `json:"next_token"`
	}
	var out []OrganizationListItem
	err := paginate(ctx, c, "/api/v1/organizations", func(p *page) string {
		out = append(out, p.Organizations...)
		return p.NextToken
	})
	return out, err
}
