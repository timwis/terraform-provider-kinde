package provider

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sort"
	"sync"
	"testing"
)

// fakeKinde is a stateful in-memory fake of the Kinde Management API used to
// run real Terraform acceptance tests hermetically.
type fakeKinde struct {
	*httptest.Server

	mu            sync.Mutex
	seq           int
	applications  map[string]map[string]any
	apis          map[string]map[string]any
	organizations map[string]map[string]any
	roles         map[string]map[string]any
	permissions   map[string]map[string]any
	webhooks      map[string]map[string]any
	envVars       map[string]map[string]any
}

func newFakeKinde(t *testing.T) *fakeKinde {
	t.Helper()
	f := &fakeKinde{
		applications:  map[string]map[string]any{},
		apis:          map[string]map[string]any{},
		organizations: map[string]map[string]any{},
		roles:         map[string]map[string]any{},
		permissions:   map[string]map[string]any{},
		webhooks:      map[string]map[string]any{},
		envVars:       map[string]map[string]any{},
	}

	mux := http.NewServeMux()
	mux.HandleFunc("POST /oauth2/token", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, map[string]any{"access_token": "acc-test-token", "token_type": "bearer", "expires_in": 3600})
	})

	// Applications
	mux.HandleFunc("POST /api/v1/applications", func(w http.ResponseWriter, r *http.Request) {
		body := readJSON(r)
		f.mu.Lock()
		defer f.mu.Unlock()
		id := f.nextID("app")
		app := map[string]any{
			"id":            id,
			"name":          body["name"],
			"type":          body["type"],
			"client_id":     id,
			"client_secret": "secret_" + id,
		}
		f.applications[id] = app
		writeJSON(w, 201, map[string]any{"code": "OK", "message": "Success", "application": map[string]any{
			"id": id, "client_id": id, "client_secret": "secret_" + id,
		}})
	})
	mux.HandleFunc("GET /api/v1/applications", func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		list := []map[string]any{}
		for _, a := range f.applications {
			list = append(list, map[string]any{"id": a["id"], "name": a["name"], "type": a["type"]})
		}
		writeJSON(w, 200, map[string]any{"code": "OK", "message": "Success", "applications": list})
	})
	mux.HandleFunc("GET /api/v1/applications/{id}", func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		app, ok := f.applications[r.PathValue("id")]
		if !ok {
			writeNotFound(w)
			return
		}
		// The live API returns the full client secret on read.
		writeJSON(w, 200, map[string]any{"code": "OK", "message": "Success", "application": cloneMap(app)})
	})
	mux.HandleFunc("PATCH /api/v1/applications/{id}", func(w http.ResponseWriter, r *http.Request) {
		body := readJSON(r)
		f.mu.Lock()
		defer f.mu.Unlock()
		app, ok := f.applications[r.PathValue("id")]
		if !ok {
			writeNotFound(w)
			return
		}
		mergeInto(app, body, "name", "login_uri", "homepage_uri")
		writeJSON(w, 200, map[string]any{"code": "OK", "message": "Success"})
	})
	mux.HandleFunc("DELETE /api/v1/applications/{id}", func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		if _, ok := f.applications[r.PathValue("id")]; !ok {
			writeNotFound(w)
			return
		}
		delete(f.applications, r.PathValue("id"))
		writeJSON(w, 200, map[string]any{"code": "OK", "message": "Success"})
	})

	// APIs
	mux.HandleFunc("POST /api/v1/apis", func(w http.ResponseWriter, r *http.Request) {
		body := readJSON(r)
		f.mu.Lock()
		defer f.mu.Unlock()
		id := f.nextID("api")
		f.apis[id] = map[string]any{
			"id": id, "name": body["name"], "audience": body["audience"], "is_management_api": false,
		}
		writeJSON(w, 200, map[string]any{"code": "OK", "message": "Success", "api": map[string]any{"id": id}})
	})
	mux.HandleFunc("GET /api/v1/apis", func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		list := []map[string]any{}
		for _, a := range f.apis {
			list = append(list, cloneMap(a))
		}
		writeJSON(w, 200, map[string]any{"code": "OK", "message": "Success", "apis": list})
	})
	mux.HandleFunc("GET /api/v1/apis/{id}", func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		api, ok := f.apis[r.PathValue("id")]
		if !ok {
			writeNotFound(w)
			return
		}
		writeJSON(w, 200, map[string]any{"code": "OK", "message": "Success", "api": cloneMap(api)})
	})
	mux.HandleFunc("DELETE /api/v1/apis/{id}", func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		if _, ok := f.apis[r.PathValue("id")]; !ok {
			writeNotFound(w)
			return
		}
		delete(f.apis, r.PathValue("id"))
		writeJSON(w, 200, map[string]any{"code": "OK", "message": "Success"})
	})

	// Organizations
	mux.HandleFunc("POST /api/v1/organization", func(w http.ResponseWriter, r *http.Request) {
		body := readJSON(r)
		f.mu.Lock()
		defer f.mu.Unlock()
		code := f.nextID("org")
		org := map[string]any{
			"code": code, "is_default": false, "is_suspended": false,
			"is_allow_registrations": true,
			"created_on":             "2024-01-01T00:00:00Z",
		}
		mergeInto(org, body,
			"name", "handle", "external_id", "is_auto_membership_enabled",
			"background_color", "background_color_dark", "button_color", "button_color_dark",
			"button_text_color", "button_text_color_dark", "link_color", "link_color_dark",
			"theme_code", "sender_name", "sender_email")
		f.organizations[code] = org
		writeJSON(w, 200, map[string]any{"code": "OK", "message": "Success", "organization": map[string]any{"code": code}})
	})
	mux.HandleFunc("GET /api/v1/organization", func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		org, ok := f.organizations[r.URL.Query().Get("code")]
		if !ok {
			writeNotFound(w)
			return
		}
		resp := cloneMap(org)
		// The read response represents colors as objects.
		for _, k := range []string{
			"background_color", "background_color_dark", "button_color", "button_color_dark",
			"button_text_color", "button_text_color_dark", "link_color", "link_color_dark",
		} {
			if s, ok := resp[k].(string); ok && s != "" {
				resp[k] = map[string]any{"raw": s, "hex": s, "hsl": s}
			}
		}
		writeJSON(w, 200, resp)
	})
	mux.HandleFunc("PATCH /api/v1/organization/{code}", func(w http.ResponseWriter, r *http.Request) {
		body := readJSON(r)
		f.mu.Lock()
		defer f.mu.Unlock()
		org, ok := f.organizations[r.PathValue("code")]
		if !ok {
			writeNotFound(w)
			return
		}
		mergeInto(org, body,
			"name", "handle", "external_id", "is_auto_membership_enabled", "is_suspended",
			"allowed_domains", "background_color", "background_color_dark", "button_color",
			"button_color_dark", "button_text_color", "button_text_color_dark", "link_color",
			"link_color_dark", "theme_code", "sender_name", "sender_email")
		writeJSON(w, 200, map[string]any{"code": "OK", "message": "Success"})
	})
	mux.HandleFunc("DELETE /api/v1/organization/{code}", func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		if _, ok := f.organizations[r.PathValue("code")]; !ok {
			writeNotFound(w)
			return
		}
		delete(f.organizations, r.PathValue("code"))
		writeJSON(w, 200, map[string]any{"message": "Success"})
	})
	mux.HandleFunc("GET /api/v1/organizations", func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		list := []map[string]any{}
		for _, o := range f.organizations {
			list = append(list, map[string]any{
				"code": o["code"], "name": o["name"], "handle": o["handle"],
				"external_id": o["external_id"], "is_default": o["is_default"],
				"is_auto_membership_enabled": o["is_auto_membership_enabled"] == true,
			})
		}
		writeJSON(w, 200, map[string]any{"code": "OK", "message": "Success", "organizations": list})
	})

	// Roles
	mux.HandleFunc("POST /api/v1/roles", func(w http.ResponseWriter, r *http.Request) {
		body := readJSON(r)
		f.mu.Lock()
		defer f.mu.Unlock()
		id := f.nextID("role")
		role := map[string]any{"id": id, "is_default_role": false}
		mergeInto(role, body, "name", "key", "description", "is_default_role")
		f.roles[id] = role
		writeJSON(w, 201, map[string]any{"code": "OK", "message": "Success", "role": map[string]any{"id": id}})
	})
	mux.HandleFunc("GET /api/v1/roles/{id}", func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		role, ok := f.roles[r.PathValue("id")]
		if !ok {
			writeNotFound(w)
			return
		}
		writeJSON(w, 200, map[string]any{"code": "OK", "message": "Success", "role": cloneMap(role)})
	})
	mux.HandleFunc("PATCH /api/v1/roles/{id}", func(w http.ResponseWriter, r *http.Request) {
		body := readJSON(r)
		f.mu.Lock()
		defer f.mu.Unlock()
		role, ok := f.roles[r.PathValue("id")]
		if !ok {
			writeNotFound(w)
			return
		}
		mergeInto(role, body, "name", "key", "description", "is_default_role")
		writeJSON(w, 201, map[string]any{"code": "OK", "message": "Success"})
	})
	mux.HandleFunc("DELETE /api/v1/roles/{id}", func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		if _, ok := f.roles[r.PathValue("id")]; !ok {
			writeNotFound(w)
			return
		}
		delete(f.roles, r.PathValue("id"))
		writeJSON(w, 200, map[string]any{"code": "OK", "message": "Success"})
	})

	// Permissions
	mux.HandleFunc("POST /api/v1/permissions", func(w http.ResponseWriter, r *http.Request) {
		body := readJSON(r)
		f.mu.Lock()
		defer f.mu.Unlock()
		id := f.nextID("perm")
		perm := map[string]any{"id": id, "description": ""}
		mergeInto(perm, body, "name", "key", "description")
		f.permissions[id] = perm
		writeJSON(w, 201, map[string]any{"code": "OK", "message": "Success"})
	})
	mux.HandleFunc("GET /api/v1/permissions", func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		list := []map[string]any{}
		for _, p := range f.permissions {
			list = append(list, cloneMap(p))
		}
		writeJSON(w, 200, map[string]any{"code": "OK", "message": "Success", "permissions": list})
	})
	mux.HandleFunc("PATCH /api/v1/permissions/{id}", func(w http.ResponseWriter, r *http.Request) {
		body := readJSON(r)
		f.mu.Lock()
		defer f.mu.Unlock()
		perm, ok := f.permissions[r.PathValue("id")]
		if !ok {
			writeNotFound(w)
			return
		}
		mergeInto(perm, body, "name", "key", "description")
		writeJSON(w, 200, map[string]any{"code": "OK", "message": "Success"})
	})
	mux.HandleFunc("DELETE /api/v1/permissions/{id}", func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		if _, ok := f.permissions[r.PathValue("id")]; !ok {
			writeNotFound(w)
			return
		}
		delete(f.permissions, r.PathValue("id"))
		writeJSON(w, 200, map[string]any{"code": "OK", "message": "Success"})
	})

	// Webhooks
	mux.HandleFunc("POST /api/v1/webhooks", func(w http.ResponseWriter, r *http.Request) {
		body := readJSON(r)
		f.mu.Lock()
		defer f.mu.Unlock()
		id := f.nextID("wh")
		hook := map[string]any{"id": id, "created_on": "2024-01-01T00:00:00Z"}
		mergeInto(hook, body, "name", "endpoint", "description", "event_types")
		sortEventTypes(hook)
		f.webhooks[id] = hook
		writeJSON(w, 200, map[string]any{"code": "OK", "message": "Success", "webhook": map[string]any{
			"id": id, "endpoint": body["endpoint"],
		}})
	})
	mux.HandleFunc("GET /api/v1/webhooks", func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		list := []map[string]any{}
		for _, h := range f.webhooks {
			list = append(list, cloneMap(h))
		}
		writeJSON(w, 200, map[string]any{"code": "OK", "message": "Success", "webhooks": list})
	})
	mux.HandleFunc("PATCH /api/v1/webhooks/{id}", func(w http.ResponseWriter, r *http.Request) {
		body := readJSON(r)
		f.mu.Lock()
		defer f.mu.Unlock()
		hook, ok := f.webhooks[r.PathValue("id")]
		if !ok {
			writeNotFound(w)
			return
		}
		mergeInto(hook, body, "name", "description", "event_types")
		sortEventTypes(hook)
		writeJSON(w, 200, map[string]any{"code": "OK", "message": "Success", "webhook": map[string]any{"id": hook["id"]}})
	})
	mux.HandleFunc("DELETE /api/v1/webhooks/{id}", func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		if _, ok := f.webhooks[r.PathValue("id")]; !ok {
			writeNotFound(w)
			return
		}
		delete(f.webhooks, r.PathValue("id"))
		writeJSON(w, 200, map[string]any{"code": "OK", "message": "Success"})
	})

	// Environment variables
	mux.HandleFunc("POST /api/v1/environment_variables", func(w http.ResponseWriter, r *http.Request) {
		body := readJSON(r)
		f.mu.Lock()
		defer f.mu.Unlock()
		id := f.nextID("env_var")
		v := map[string]any{"id": id, "is_secret": false, "created_on": "2024-01-01T00:00:00Z"}
		mergeInto(v, body, "key", "value", "is_secret")
		f.envVars[id] = v
		writeJSON(w, 201, map[string]any{"code": "VARIABLE_CREATED", "message": "ok", "environment_variable": map[string]any{"id": id}})
	})
	mux.HandleFunc("GET /api/v1/environment_variables/{id}", func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		v, ok := f.envVars[r.PathValue("id")]
		if !ok {
			writeNotFound(w)
			return
		}
		clone := cloneMap(v)
		// Secret values are write-only.
		if clone["is_secret"] == true {
			clone["value"] = nil
		}
		writeJSON(w, 200, map[string]any{"code": "OK", "message": "Success", "environment_variable": clone})
	})
	mux.HandleFunc("PATCH /api/v1/environment_variables/{id}", func(w http.ResponseWriter, r *http.Request) {
		body := readJSON(r)
		f.mu.Lock()
		defer f.mu.Unlock()
		v, ok := f.envVars[r.PathValue("id")]
		if !ok {
			writeNotFound(w)
			return
		}
		mergeInto(v, body, "key", "value", "is_secret")
		writeJSON(w, 200, map[string]any{"code": "ENVIRONMENT_VARIABLE_UPDATED", "message": "ok"})
	})
	mux.HandleFunc("DELETE /api/v1/environment_variables/{id}", func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		if _, ok := f.envVars[r.PathValue("id")]; !ok {
			writeNotFound(w)
			return
		}
		delete(f.envVars, r.PathValue("id"))
		writeJSON(w, 200, map[string]any{"code": "ENVIRONMENT_VARIABLE_DELETED", "message": "ok"})
	})

	// Business
	mux.HandleFunc("GET /api/v1/business", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, map[string]any{"code": "OK", "message": "Success", "business": map[string]any{
			"code": "bus_acctest", "name": "Acceptance Test Business",
			"email": "owner@example.com", "has_kinde_branding": true,
			"created_on": "2024-01-01T00:00:00Z",
		}})
	})

	f.Server = httptest.NewServer(mux)
	t.Cleanup(f.Server.Close)
	return f
}

func (f *fakeKinde) nextID(prefix string) string {
	f.seq++
	return fmt.Sprintf("%s_%06d", prefix, f.seq)
}

// providerConfig renders a provider block pointing at the fake server.
func (f *fakeKinde) providerConfig() string {
	return fmt.Sprintf(`
provider "kinde" {
  domain        = %q
  client_id     = "acc-test-client"
  client_secret = "acc-test-secret"
}
`, f.URL)
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func writeNotFound(w http.ResponseWriter) {
	writeJSON(w, 404, map[string]any{"errors": []map[string]string{{"code": "NOT_FOUND", "message": "not found"}}})
}

func readJSON(r *http.Request) map[string]any {
	body := map[string]any{}
	_ = json.NewDecoder(r.Body).Decode(&body)
	return body
}

func cloneMap(m map[string]any) map[string]any {
	out := make(map[string]any, len(m))
	for k, v := range m {
		out[k] = v
	}
	return out
}

func mergeInto(dst, src map[string]any, keys ...string) {
	for _, k := range keys {
		if v, ok := src[k]; ok {
			dst[k] = v
		}
	}
}

// sortEventTypes mimics the live API, which returns webhook event types
// sorted alphabetically regardless of the order they were sent in.
func sortEventTypes(hook map[string]any) {
	list, ok := hook["event_types"].([]any)
	if !ok {
		return
	}
	sort.Slice(list, func(i, j int) bool {
		a, _ := list[i].(string)
		b, _ := list[j].(string)
		return a < b
	})
}
