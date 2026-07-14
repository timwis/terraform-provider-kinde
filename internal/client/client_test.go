package client

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

// fakeKinde is a minimal fake of the Kinde management API for client tests.
type fakeKinde struct {
	*httptest.Server
	tokenRequests atomic.Int64
	lastAuth      string
	lastAudience  string
	mux           *http.ServeMux
}

func newFakeKinde(t *testing.T) *fakeKinde {
	t.Helper()
	f := &fakeKinde{mux: http.NewServeMux()}
	f.mux.HandleFunc("POST /oauth2/token", func(w http.ResponseWriter, r *http.Request) {
		f.tokenRequests.Add(1)
		if err := r.ParseForm(); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		f.lastAudience = r.Form.Get("audience")
		if got := r.Form.Get("grant_type"); got != "client_credentials" {
			http.Error(w, "wrong grant_type: "+got, http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"access_token": "test-token",
			"token_type":   "bearer",
			"expires_in":   3600,
		})
	})
	f.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/oauth2/token" {
			f.lastAuth = r.Header.Get("Authorization")
		}
		f.mux.ServeHTTP(w, r)
	}))
	t.Cleanup(f.Server.Close)
	return f
}

func (f *fakeKinde) client(t *testing.T) *Client {
	t.Helper()
	c, err := New(Config{
		Domain:       f.URL,
		ClientID:     "cid",
		ClientSecret: "csecret",
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return c
}

func respond(t *testing.T, w http.ResponseWriter, status int, body any) {
	t.Helper()
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if body != nil {
		if err := json.NewEncoder(w).Encode(body); err != nil {
			t.Errorf("encoding response: %v", err)
		}
	}
}

func decodeBody(t *testing.T, r *http.Request, into any) {
	t.Helper()
	if err := json.NewDecoder(r.Body).Decode(into); err != nil {
		t.Fatalf("decoding request body: %v", err)
	}
}

func TestNewRequiresConfig(t *testing.T) {
	if _, err := New(Config{}); err == nil {
		t.Fatal("expected error for empty config")
	}
	if _, err := New(Config{Domain: "https://x.kinde.com"}); err == nil {
		t.Fatal("expected error for missing credentials")
	}
}

func TestTokenRequestedOnceAndBearerSent(t *testing.T) {
	f := newFakeKinde(t)
	f.mux.HandleFunc("GET /api/v1/business", func(w http.ResponseWriter, r *http.Request) {
		respond(t, w, 200, map[string]any{
			"code": "OK", "message": "Success",
			"business": map[string]any{"code": "bus_1", "name": "Acme"},
		})
	})
	c := f.client(t)

	for range 2 {
		if _, err := c.GetBusiness(t.Context()); err != nil {
			t.Fatalf("GetBusiness: %v", err)
		}
	}
	if got := f.tokenRequests.Load(); got != 1 {
		t.Errorf("token endpoint hit %d times, want 1 (token should be cached)", got)
	}
	if f.lastAuth != "Bearer test-token" {
		t.Errorf("Authorization header = %q, want Bearer test-token", f.lastAuth)
	}
	if f.lastAudience != f.URL+"/api" {
		t.Errorf("audience = %q, want %q", f.lastAudience, f.URL+"/api")
	}
}

func TestAPIErrorParsing(t *testing.T) {
	f := newFakeKinde(t)
	f.mux.HandleFunc("GET /api/v1/apis/bad", func(w http.ResponseWriter, r *http.Request) {
		respond(t, w, 400, map[string]any{
			"errors": []map[string]string{{"code": "INVALID_ID", "message": "ID format is invalid"}},
		})
	})
	c := f.client(t)

	_, err := c.GetAPI(t.Context(), "bad")
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %T: %v", err, err)
	}
	if apiErr.StatusCode != 400 {
		t.Errorf("StatusCode = %d, want 400", apiErr.StatusCode)
	}
	if want := "INVALID_ID"; !strings.Contains(apiErr.Error(), want) {
		t.Errorf("error %q should contain %q", apiErr.Error(), want)
	}
}

func TestNotFound(t *testing.T) {
	f := newFakeKinde(t)
	f.mux.HandleFunc("GET /api/v1/apis/missing", func(w http.ResponseWriter, r *http.Request) {
		respond(t, w, 404, map[string]any{
			"errors": map[string]string{"code": "NOT_FOUND", "message": "not found"},
		})
	})
	c := f.client(t)

	_, err := c.GetAPI(t.Context(), "missing")
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestApplicationCRUD(t *testing.T) {
	f := newFakeKinde(t)
	f.mux.HandleFunc("POST /api/v1/applications", func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		decodeBody(t, r, &body)
		if body["name"] != "My app" || body["type"] != "reg" {
			t.Errorf("unexpected create body: %v", body)
		}
		if _, present := body["org_code"]; present {
			t.Error("org_code should be omitted when empty")
		}
		respond(t, w, 201, map[string]any{
			"code": "OK", "message": "Success",
			"application": map[string]any{"id": "app_1", "client_id": "cid_1", "client_secret": "sec_1"},
		})
	})
	f.mux.HandleFunc("GET /api/v1/applications/app_1", func(w http.ResponseWriter, r *http.Request) {
		respond(t, w, 200, map[string]any{
			"code": "OK", "message": "Success",
			"application": map[string]any{
				"id": "app_1", "name": "My app", "type": "reg",
				"client_id": "cid_1", "client_secret": "sec_1",
				"login_uri": "https://example.com/login",
			},
		})
	})
	f.mux.HandleFunc("PATCH /api/v1/applications/app_1", func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		decodeBody(t, r, &body)
		if body["name"] != "Renamed" {
			t.Errorf("unexpected update body: %v", body)
		}
		respond(t, w, 200, nil)
	})
	f.mux.HandleFunc("DELETE /api/v1/applications/app_1", func(w http.ResponseWriter, r *http.Request) {
		respond(t, w, 200, map[string]any{"code": "OK", "message": "Success"})
	})
	c := f.client(t)
	ctx := t.Context()

	created, err := c.CreateApplication(ctx, CreateApplicationRequest{Name: "My app", Type: "reg"})
	if err != nil {
		t.Fatalf("CreateApplication: %v", err)
	}
	if created.ID != "app_1" || created.ClientSecret == nil || *created.ClientSecret != "sec_1" {
		t.Errorf("unexpected created application: %+v", created)
	}

	app, err := c.GetApplication(ctx, "app_1")
	if err != nil {
		t.Fatalf("GetApplication: %v", err)
	}
	if app.Name == nil || *app.Name != "My app" || app.LoginURI == nil || *app.LoginURI != "https://example.com/login" {
		t.Errorf("unexpected application: %+v", app)
	}

	name := "Renamed"
	if err := c.UpdateApplication(ctx, "app_1", UpdateApplicationRequest{Name: &name}); err != nil {
		t.Fatalf("UpdateApplication: %v", err)
	}
	if err := c.DeleteApplication(ctx, "app_1"); err != nil {
		t.Fatalf("DeleteApplication: %v", err)
	}
}

// Kinde returns application types as display names in some responses; reads
// must normalise them to the reg/spa/m2m/device codes used everywhere else.
func TestApplicationTypeNormalisedOnRead(t *testing.T) {
	f := newFakeKinde(t)
	f.mux.HandleFunc("GET /api/v1/applications/app_1", func(w http.ResponseWriter, r *http.Request) {
		respond(t, w, 200, map[string]any{
			"code": "OK", "message": "Success",
			"application": map[string]any{"id": "app_1", "name": "My app", "type": "Back-end web"},
		})
	})
	f.mux.HandleFunc("GET /api/v1/applications", func(w http.ResponseWriter, r *http.Request) {
		respond(t, w, 200, map[string]any{
			"code": "OK", "message": "Success",
			"applications": []map[string]any{
				{"id": "app_1", "name": "My app", "type": "Machine to machine (M2M)"},
				{"id": "app_2", "name": "Other app", "type": "spa"},
			},
		})
	})
	c := f.client(t)
	ctx := t.Context()

	app, err := c.GetApplication(ctx, "app_1")
	if err != nil {
		t.Fatalf("GetApplication: %v", err)
	}
	if app.Type == nil || *app.Type != "reg" {
		t.Errorf("expected type %q to normalise to \"reg\", got %+v", "Back-end web", app.Type)
	}

	apps, err := c.ListApplications(ctx)
	if err != nil {
		t.Fatalf("ListApplications: %v", err)
	}
	if len(apps) != 2 || apps[0].Type != "m2m" || apps[1].Type != "spa" {
		t.Errorf("unexpected normalised list: %+v", apps)
	}
}

func TestAPICRUD(t *testing.T) {
	f := newFakeKinde(t)
	f.mux.HandleFunc("POST /api/v1/apis", func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		decodeBody(t, r, &body)
		if body["name"] != "Example API" || body["audience"] != "https://api.example.com" {
			t.Errorf("unexpected create body: %v", body)
		}
		respond(t, w, 200, map[string]any{
			"code": "OK", "message": "Success",
			"api": map[string]any{"id": "api_1"},
		})
	})
	f.mux.HandleFunc("GET /api/v1/apis/api_1", func(w http.ResponseWriter, r *http.Request) {
		respond(t, w, 200, map[string]any{
			"code": "OK", "message": "Success",
			"api": map[string]any{
				"id": "api_1", "name": "Example API",
				"audience": "https://api.example.com", "is_management_api": false,
			},
		})
	})
	f.mux.HandleFunc("DELETE /api/v1/apis/api_1", func(w http.ResponseWriter, r *http.Request) {
		respond(t, w, 200, map[string]any{"code": "OK", "message": "Success"})
	})
	c := f.client(t)
	ctx := t.Context()

	created, err := c.CreateAPI(ctx, CreateAPIRequest{Name: "Example API", Audience: "https://api.example.com"})
	if err != nil {
		t.Fatalf("CreateAPI: %v", err)
	}
	if created.ID != "api_1" {
		t.Errorf("created.ID = %q, want api_1", created.ID)
	}

	api, err := c.GetAPI(ctx, "api_1")
	if err != nil {
		t.Fatalf("GetAPI: %v", err)
	}
	if api.Audience == nil || *api.Audience != "https://api.example.com" {
		t.Errorf("unexpected api: %+v", api)
	}
	if err := c.DeleteAPI(ctx, "api_1"); err != nil {
		t.Fatalf("DeleteAPI: %v", err)
	}
}

func TestOrganizationCRUD(t *testing.T) {
	f := newFakeKinde(t)
	f.mux.HandleFunc("POST /api/v1/organization", func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		decodeBody(t, r, &body)
		if body["name"] != "Acme Corp" {
			t.Errorf("unexpected create body: %v", body)
		}
		respond(t, w, 200, map[string]any{
			"code": "OK", "message": "Success",
			"organization": map[string]any{"code": "org_123"},
		})
	})
	f.mux.HandleFunc("GET /api/v1/organization", func(w http.ResponseWriter, r *http.Request) {
		if got := r.URL.Query().Get("code"); got != "org_123" {
			t.Errorf("code query = %q, want org_123", got)
		}
		respond(t, w, 200, map[string]any{
			"code": "org_123", "name": "Acme Corp", "handle": "acme",
			"is_default": false, "is_suspended": false,
			"allowed_domains": []string{"https://acme.com"},
			// Colors are objects in the read response even though they are
			// plain strings in create/update requests.
			"background_color": map[string]string{"raw": "#ffffff", "hex": "#ffffff", "hsl": "hsl(0, 0%, 100%)"},
			"link_color":       nil,
		})
	})
	f.mux.HandleFunc("PATCH /api/v1/organization/org_123", func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		decodeBody(t, r, &body)
		if body["name"] != "Acme Corp Renamed" {
			t.Errorf("unexpected update body: %v", body)
		}
		respond(t, w, 200, map[string]any{"code": "OK", "message": "Success"})
	})
	f.mux.HandleFunc("DELETE /api/v1/organization/org_123", func(w http.ResponseWriter, r *http.Request) {
		respond(t, w, 200, map[string]any{"message": "Success"})
	})
	c := f.client(t)
	ctx := t.Context()

	code, err := c.CreateOrganization(ctx, CreateOrganizationRequest{Name: "Acme Corp"})
	if err != nil {
		t.Fatalf("CreateOrganization: %v", err)
	}
	if code != "org_123" {
		t.Errorf("code = %q, want org_123", code)
	}

	org, err := c.GetOrganization(ctx, "org_123")
	if err != nil {
		t.Fatalf("GetOrganization: %v", err)
	}
	if org.Code != "org_123" || org.Name == nil || *org.Name != "Acme Corp" {
		t.Errorf("unexpected org: %+v", org)
	}
	if len(org.AllowedDomains) != 1 || org.AllowedDomains[0] != "https://acme.com" {
		t.Errorf("unexpected allowed_domains: %v", org.AllowedDomains)
	}
	if org.BackgroundColor == nil || org.BackgroundColor.Raw != "#ffffff" {
		t.Errorf("unexpected background_color: %+v", org.BackgroundColor)
	}
	if org.LinkColor != nil {
		t.Errorf("link_color should be nil, got %+v", org.LinkColor)
	}

	name := "Acme Corp Renamed"
	if err := c.UpdateOrganization(ctx, "org_123", UpdateOrganizationRequest{Name: &name}); err != nil {
		t.Fatalf("UpdateOrganization: %v", err)
	}
	if err := c.DeleteOrganization(ctx, "org_123"); err != nil {
		t.Fatalf("DeleteOrganization: %v", err)
	}
}

func TestRoleCRUD(t *testing.T) {
	f := newFakeKinde(t)
	f.mux.HandleFunc("POST /api/v1/roles", func(w http.ResponseWriter, r *http.Request) {
		respond(t, w, 201, map[string]any{
			"code": "OK", "message": "Success",
			"role": map[string]any{"id": "role_1"},
		})
	})
	f.mux.HandleFunc("GET /api/v1/roles/role_1", func(w http.ResponseWriter, r *http.Request) {
		respond(t, w, 200, map[string]any{
			"code": "OK", "message": "Success",
			"role": map[string]any{
				"id": "role_1", "key": "admin", "name": "Administrator",
				"description": "Full access", "is_default_role": true,
			},
		})
	})
	f.mux.HandleFunc("PATCH /api/v1/roles/role_1", func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		decodeBody(t, r, &body)
		if body["name"] != "Administrator" || body["key"] != "admin" {
			t.Errorf("update body must include required name and key: %v", body)
		}
		respond(t, w, 201, map[string]any{"code": "OK", "message": "Success"})
	})
	f.mux.HandleFunc("DELETE /api/v1/roles/role_1", func(w http.ResponseWriter, r *http.Request) {
		respond(t, w, 200, map[string]any{"code": "OK", "message": "Success"})
	})
	c := f.client(t)
	ctx := t.Context()

	created, err := c.CreateRole(ctx, CreateRoleRequest{Name: "Administrator", Key: "admin"})
	if err != nil {
		t.Fatalf("CreateRole: %v", err)
	}
	if created.ID != "role_1" {
		t.Errorf("created.ID = %q, want role_1", created.ID)
	}

	role, err := c.GetRole(ctx, "role_1")
	if err != nil {
		t.Fatalf("GetRole: %v", err)
	}
	if role.Key == nil || *role.Key != "admin" || role.IsDefaultRole == nil || !*role.IsDefaultRole {
		t.Errorf("unexpected role: %+v", role)
	}

	if err := c.UpdateRole(ctx, "role_1", UpdateRoleRequest{Name: "Administrator", Key: "admin"}); err != nil {
		t.Fatalf("UpdateRole: %v", err)
	}
	if err := c.DeleteRole(ctx, "role_1"); err != nil {
		t.Fatalf("DeleteRole: %v", err)
	}
}

func TestPermissionLifecycleViaList(t *testing.T) {
	f := newFakeKinde(t)
	f.mux.HandleFunc("POST /api/v1/permissions", func(w http.ResponseWriter, r *http.Request) {
		respond(t, w, 201, map[string]any{"code": "OK", "message": "Success"})
	})
	deleted := false
	f.mux.HandleFunc("GET /api/v1/permissions", func(w http.ResponseWriter, r *http.Request) {
		// Two pages: the target permission is on the second page (until it
		// has been deleted).
		switch r.URL.Query().Get("next_token") {
		case "":
			respond(t, w, 200, map[string]any{
				"code": "OK", "message": "Success",
				"permissions": []map[string]any{
					{"id": "perm_0", "key": "other", "name": "Other", "description": ""},
				},
				"next_token": "page2",
			})
		case "page2":
			perms := []map[string]any{}
			if !deleted {
				perms = append(perms, map[string]any{
					"id": "perm_1", "key": "read:things", "name": "Read things", "description": "Allows reading",
				})
			}
			respond(t, w, 200, map[string]any{
				"code": "OK", "message": "Success",
				"permissions": perms,
			})
		default:
			t.Errorf("unexpected next_token %q", r.URL.Query().Get("next_token"))
		}
	})
	f.mux.HandleFunc("PATCH /api/v1/permissions/perm_1", func(w http.ResponseWriter, r *http.Request) {
		respond(t, w, 200, map[string]any{"code": "OK", "message": "Success"})
	})
	f.mux.HandleFunc("DELETE /api/v1/permissions/perm_1", func(w http.ResponseWriter, r *http.Request) {
		deleted = true
		respond(t, w, 200, map[string]any{"code": "OK", "message": "Success"})
	})
	c := f.client(t)
	ctx := t.Context()

	if err := c.CreatePermission(ctx, PermissionRequest{Name: "Read things", Key: "read:things"}); err != nil {
		t.Fatalf("CreatePermission: %v", err)
	}

	perm, err := c.FindPermissionByKey(ctx, "read:things")
	if err != nil {
		t.Fatalf("FindPermissionByKey: %v", err)
	}
	if perm.ID != "perm_1" || perm.Name != "Read things" {
		t.Errorf("unexpected permission: %+v", perm)
	}

	if _, err := c.FindPermissionByKey(ctx, "does-not-exist"); !errors.Is(err, ErrNotFound) {
		t.Errorf("expected ErrNotFound for missing key, got %v", err)
	}

	if err := c.UpdatePermission(ctx, "perm_1", PermissionRequest{Name: "Read things", Key: "read:things"}); err != nil {
		t.Fatalf("UpdatePermission: %v", err)
	}
	if err := c.DeletePermission(ctx, "perm_1"); err != nil {
		t.Fatalf("DeletePermission: %v", err)
	}

	if _, err := c.FindPermissionByID(ctx, "perm_1"); !errors.Is(err, ErrNotFound) {
		t.Errorf("expected ErrNotFound after delete, got %v", err)
	}
}

func TestWebhookLifecycle(t *testing.T) {
	f := newFakeKinde(t)
	f.mux.HandleFunc("POST /api/v1/webhooks", func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		decodeBody(t, r, &body)
		if body["endpoint"] != "https://example.com/hook" {
			t.Errorf("unexpected create body: %v", body)
		}
		respond(t, w, 200, map[string]any{
			"code": "OK", "message": "Success",
			"webhook": map[string]any{"id": "wh_1", "endpoint": "https://example.com/hook"},
		})
	})
	f.mux.HandleFunc("GET /api/v1/webhooks", func(w http.ResponseWriter, r *http.Request) {
		respond(t, w, 200, map[string]any{
			"code": "OK", "message": "Success",
			"webhooks": []map[string]any{
				{
					"id": "wh_1", "name": "My hook", "endpoint": "https://example.com/hook",
					"description": "d", "event_types": []string{"user.created"},
					"created_on": "2024-01-01T00:00:00Z",
				},
			},
		})
	})
	f.mux.HandleFunc("PATCH /api/v1/webhooks/wh_1", func(w http.ResponseWriter, r *http.Request) {
		respond(t, w, 200, map[string]any{"code": "OK", "message": "Success"})
	})
	f.mux.HandleFunc("DELETE /api/v1/webhooks/wh_1", func(w http.ResponseWriter, r *http.Request) {
		respond(t, w, 200, map[string]any{"code": "OK", "message": "Success"})
	})
	c := f.client(t)
	ctx := t.Context()

	created, err := c.CreateWebhook(ctx, CreateWebhookRequest{
		Name: "My hook", Endpoint: "https://example.com/hook", EventTypes: []string{"user.created"},
	})
	if err != nil {
		t.Fatalf("CreateWebhook: %v", err)
	}
	if created.ID != "wh_1" {
		t.Errorf("created.ID = %q, want wh_1", created.ID)
	}

	hook, err := c.GetWebhook(ctx, "wh_1")
	if err != nil {
		t.Fatalf("GetWebhook: %v", err)
	}
	if hook.Name != "My hook" || len(hook.EventTypes) != 1 {
		t.Errorf("unexpected webhook: %+v", hook)
	}

	if _, err := c.GetWebhook(ctx, "wh_missing"); !errors.Is(err, ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}

	if err := c.UpdateWebhook(ctx, "wh_1", UpdateWebhookRequest{Name: "My hook", EventTypes: []string{"user.created"}}); err != nil {
		t.Fatalf("UpdateWebhook: %v", err)
	}
	if err := c.DeleteWebhook(ctx, "wh_1"); err != nil {
		t.Fatalf("DeleteWebhook: %v", err)
	}
}

func TestEnvironmentVariableCRUD(t *testing.T) {
	f := newFakeKinde(t)
	f.mux.HandleFunc("POST /api/v1/environment_variables", func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		decodeBody(t, r, &body)
		if body["key"] != "MY_KEY" || body["value"] != "v1" {
			t.Errorf("unexpected create body: %v", body)
		}
		respond(t, w, 201, map[string]any{
			"code": "VARIABLE_CREATED", "message": "ok",
			"environment_variable": map[string]any{"id": "env_var_1"},
		})
	})
	f.mux.HandleFunc("GET /api/v1/environment_variables/env_var_1", func(w http.ResponseWriter, r *http.Request) {
		respond(t, w, 200, map[string]any{
			"code": "OK", "message": "Success",
			"environment_variable": map[string]any{
				"id": "env_var_1", "key": "MY_KEY", "value": "v1",
				"is_secret": false, "created_on": "2024-01-01T00:00:00Z",
			},
		})
	})
	f.mux.HandleFunc("PATCH /api/v1/environment_variables/env_var_1", func(w http.ResponseWriter, r *http.Request) {
		respond(t, w, 200, map[string]any{"code": "ENVIRONMENT_VARIABLE_UPDATED", "message": "ok"})
	})
	f.mux.HandleFunc("DELETE /api/v1/environment_variables/env_var_1", func(w http.ResponseWriter, r *http.Request) {
		respond(t, w, 200, map[string]any{"code": "ENVIRONMENT_VARIABLE_DELETED", "message": "ok"})
	})
	c := f.client(t)
	ctx := t.Context()

	created, err := c.CreateEnvironmentVariable(ctx, CreateEnvironmentVariableRequest{Key: "MY_KEY", Value: "v1"})
	if err != nil {
		t.Fatalf("CreateEnvironmentVariable: %v", err)
	}
	if created.ID != "env_var_1" {
		t.Errorf("created.ID = %q, want env_var_1", created.ID)
	}

	v, err := c.GetEnvironmentVariable(ctx, "env_var_1")
	if err != nil {
		t.Fatalf("GetEnvironmentVariable: %v", err)
	}
	if v.Key != "MY_KEY" || v.Value == nil || *v.Value != "v1" {
		t.Errorf("unexpected variable: %+v", v)
	}

	value := "v2"
	if err := c.UpdateEnvironmentVariable(ctx, "env_var_1", UpdateEnvironmentVariableRequest{Value: &value}); err != nil {
		t.Fatalf("UpdateEnvironmentVariable: %v", err)
	}
	if err := c.DeleteEnvironmentVariable(ctx, "env_var_1"); err != nil {
		t.Fatalf("DeleteEnvironmentVariable: %v", err)
	}
}

func TestListsPaginate(t *testing.T) {
	f := newFakeKinde(t)
	f.mux.HandleFunc("GET /api/v1/organizations", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("next_token") == "" {
			respond(t, w, 200, map[string]any{
				"code": "OK", "message": "Success",
				"organizations": []map[string]any{{"code": "org_1", "name": "One"}},
				"next_token":    "t2",
			})
			return
		}
		respond(t, w, 200, map[string]any{
			"code": "OK", "message": "Success",
			"organizations": []map[string]any{{"code": "org_2", "name": "Two"}},
		})
	})
	f.mux.HandleFunc("GET /api/v1/applications", func(w http.ResponseWriter, r *http.Request) {
		respond(t, w, 200, map[string]any{
			"code": "OK", "message": "Success",
			"applications": []map[string]any{{"id": "app_1", "name": "A", "type": "reg"}},
		})
	})
	f.mux.HandleFunc("GET /api/v1/apis", func(w http.ResponseWriter, r *http.Request) {
		respond(t, w, 200, map[string]any{
			"code": "OK", "message": "Success",
			"apis": []map[string]any{{"id": "api_1", "name": "A", "audience": "aud", "is_management_api": false}},
		})
	})
	c := f.client(t)
	ctx := t.Context()

	orgs, err := c.ListOrganizations(ctx)
	if err != nil {
		t.Fatalf("ListOrganizations: %v", err)
	}
	if len(orgs) != 2 || orgs[0].Code != "org_1" || orgs[1].Code != "org_2" {
		t.Errorf("unexpected orgs: %+v", orgs)
	}

	apps, err := c.ListApplications(ctx)
	if err != nil {
		t.Fatalf("ListApplications: %v", err)
	}
	if len(apps) != 1 || apps[0].ID != "app_1" {
		t.Errorf("unexpected apps: %+v", apps)
	}

	apis, err := c.ListAPIs(ctx)
	if err != nil {
		t.Fatalf("ListAPIs: %v", err)
	}
	if len(apis) != 1 || apis[0].ID != "api_1" {
		t.Errorf("unexpected apis: %+v", apis)
	}
}
