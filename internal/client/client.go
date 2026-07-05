// Package client is a minimal hand-written client for the Kinde Management
// API (https://docs.kinde.com/kinde-apis/management/), covering the endpoints
// used by the Terraform provider.
package client

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"golang.org/x/oauth2/clientcredentials"
)

// ErrNotFound is returned when the requested entity does not exist.
var ErrNotFound = errors.New("not found")

// Config holds the settings needed to construct a Client.
type Config struct {
	// Domain is the Kinde business domain, e.g. https://mybusiness.kinde.com.
	Domain string
	// ClientID and ClientSecret identify a machine-to-machine application
	// that has been authorized for the Kinde Management API.
	ClientID     string
	ClientSecret string
	// Audience is the management API audience. Defaults to Domain + "/api".
	Audience string
	// UserAgent is sent with every request.
	UserAgent string
}

// Client is a Kinde Management API client.
type Client struct {
	baseURL    string
	userAgent  string
	httpClient *http.Client
}

// New validates cfg and returns a Client that authenticates with the OAuth2
// client credentials flow, caching and refreshing tokens as needed.
func New(cfg Config) (*Client, error) {
	if cfg.Domain == "" {
		return nil, errors.New("kinde: domain is required")
	}
	if cfg.ClientID == "" || cfg.ClientSecret == "" {
		return nil, errors.New("kinde: client_id and client_secret are required")
	}
	domain := strings.TrimSuffix(cfg.Domain, "/")
	if !strings.HasPrefix(domain, "http://") && !strings.HasPrefix(domain, "https://") {
		domain = "https://" + domain
	}
	audience := cfg.Audience
	if audience == "" {
		audience = domain + "/api"
	}

	oauth := &clientcredentials.Config{
		ClientID:     cfg.ClientID,
		ClientSecret: cfg.ClientSecret,
		TokenURL:     domain + "/oauth2/token",
		EndpointParams: url.Values{
			"audience": {audience},
		},
	}

	return &Client{
		baseURL:    domain,
		userAgent:  cfg.UserAgent,
		httpClient: oauth.Client(context.Background()),
	}, nil
}

// APIError is an error response from the Kinde Management API.
type APIError struct {
	StatusCode int
	Errors     []ErrorDetail
	Raw        string
}

// ErrorDetail is a single error entry in an API error response.
type ErrorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (e *APIError) Error() string {
	if len(e.Errors) > 0 {
		parts := make([]string, 0, len(e.Errors))
		for _, d := range e.Errors {
			parts = append(parts, fmt.Sprintf("%s: %s", d.Code, d.Message))
		}
		return fmt.Sprintf("kinde API error (HTTP %d): %s", e.StatusCode, strings.Join(parts, "; "))
	}
	return fmt.Sprintf("kinde API error (HTTP %d): %s", e.StatusCode, e.Raw)
}

// do performs an authenticated request. Query may be nil, body and out may be
// nil. When out is non-nil the response body is JSON-decoded into it.
func (c *Client) do(ctx context.Context, method, path string, query url.Values, body, out any) error {
	u := c.baseURL + path
	if len(query) > 0 {
		u += "?" + query.Encode()
	}

	var reqBody io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("encoding request body: %w", err)
		}
		reqBody = bytes.NewReader(data)
	}

	req, err := http.NewRequestWithContext(ctx, method, u, reqBody)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.userAgent != "" {
		req.Header.Set("User-Agent", c.userAgent)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("reading response body: %w", err)
	}

	if resp.StatusCode == http.StatusNotFound {
		return fmt.Errorf("%s %s: %w", method, path, ErrNotFound)
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return parseAPIError(resp.StatusCode, data)
	}

	if out != nil && len(data) > 0 {
		if err := json.Unmarshal(data, out); err != nil {
			return fmt.Errorf("decoding response body: %w", err)
		}
	}
	return nil
}

// maxPages caps pagination loops as a defence against a server that never
// stops returning a next token.
const maxPages = 1000

// paginate repeatedly GETs path, decoding each page into a fresh P and
// passing it to handle. handle returns the next page token, or "" when done.
func paginate[P any](ctx context.Context, c *Client, path string, handle func(*P) string) error {
	token := ""
	for range maxPages {
		q := url.Values{}
		if token != "" {
			q.Set("next_token", token)
		}
		var p P
		if err := c.do(ctx, http.MethodGet, path, q, nil, &p); err != nil {
			return err
		}
		next := handle(&p)
		if next == "" || next == token {
			return nil
		}
		token = next
	}
	return fmt.Errorf("pagination on %s exceeded %d pages", path, maxPages)
}

// errMissingEntity reports a 2xx response whose expected entity is absent.
func errMissingEntity(name string) error {
	return fmt.Errorf("kinde API response did not include the expected %q object", name)
}

func parseAPIError(status int, data []byte) error {
	apiErr := &APIError{StatusCode: status, Raw: strings.TrimSpace(string(data))}

	// The errors field is documented as a list but is an object on some
	// endpoints, so try both.
	var asList struct {
		Errors []ErrorDetail `json:"errors"`
	}
	if err := json.Unmarshal(data, &asList); err == nil && len(asList.Errors) > 0 {
		apiErr.Errors = asList.Errors
		return apiErr
	}
	var asObject struct {
		Errors ErrorDetail `json:"errors"`
	}
	if err := json.Unmarshal(data, &asObject); err == nil && asObject.Errors != (ErrorDetail{}) {
		apiErr.Errors = []ErrorDetail{asObject.Errors}
	}
	return apiErr
}
