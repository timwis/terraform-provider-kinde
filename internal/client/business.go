package client

import (
	"context"
	"net/http"
)

// Business holds details of the Kinde business.
type Business struct {
	Code             string  `json:"code"`
	Name             string  `json:"name"`
	Phone            *string `json:"phone,omitempty"`
	Email            *string `json:"email,omitempty"`
	Industry         *string `json:"industry,omitempty"`
	Timezone         *string `json:"timezone,omitempty"`
	PrivacyURL       *string `json:"privacy_url,omitempty"`
	TermsURL         *string `json:"terms_url,omitempty"`
	HasClickwrap     *bool   `json:"has_clickwrap,omitempty"`
	HasKindeBranding *bool   `json:"has_kinde_branding,omitempty"`
	CreatedOn        *string `json:"created_on,omitempty"`
}

// GetBusiness fetches details of the Kinde business.
func (c *Client) GetBusiness(ctx context.Context) (*Business, error) {
	var env struct {
		Business *Business `json:"business"`
	}
	if err := c.do(ctx, http.MethodGet, "/api/v1/business", nil, nil, &env); err != nil {
		return nil, err
	}
	if env.Business == nil {
		return nil, errMissingEntity("business")
	}
	return env.Business, nil
}
