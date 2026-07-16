package provider

// A sweep of the "adopt an existing object" workflow across every importable
// resource that supports in-place updates: seed the fake with an object the
// provider did not create, import it, then plan a config that changes one
// updatable attribute. The plan must never require replacement.
//
// This guards the whole class behind the org_code bug: an attribute the API
// accepts but never returns sits null in imported state, and any modeling
// mistake (computed where it shouldn't be, RequiresReplace on an unreadable
// value, a representation mismatch between config and read) surfaces here as
// a RequiresReplace path.
//
// kinde_api is intentionally absent: it has no update endpoint, so every
// configurable change is a replacement by design.

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func str(v string) tftypes.Value { return tftypes.NewValue(tftypes.String, v) }

func strList(vs ...string) tftypes.Value {
	elems := make([]tftypes.Value, len(vs))
	for i, v := range vs {
		elems[i] = str(v)
	}
	return tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, elems)
}

func TestResourceImportThenUpdatePlansInPlace(t *testing.T) {
	cases := []struct {
		typeName string
		importID string
		seed     func(f *fakeKinde)
		// config after import, with exactly one updatable attribute changed
		// from the seeded values
		config map[string]tftypes.Value
		// attributes the server derives from other attributes, which may
		// legitimately plan as "(known after apply)"
		allowUnknown []string
	}{
		{
			typeName: "kinde_application",
			importID: "app_sw1",
			seed: func(f *fakeKinde) {
				f.applications["app_sw1"] = map[string]any{
					"id": "app_sw1", "name": "My app", "type": "reg",
					"client_id": "app_sw1", "client_secret": "secret_app_sw1",
				}
			},
			config: map[string]tftypes.Value{
				"name": str("My app renamed"),
				"type": str("reg"),
			},
		},
		{
			typeName: "kinde_organization",
			importID: "org_sw1",
			seed: func(f *fakeKinde) {
				f.organizations["org_sw1"] = map[string]any{
					"code": "org_sw1", "name": "Acme", "is_default": false,
					"is_suspended": false, "created_on": "2024-01-01T00:00:00Z",
				}
			},
			config: map[string]tftypes.Value{
				"name": str("Acme renamed"),
			},
			allowUnknown: []string{"suspended_on", "color_scheme"},
		},
		{
			typeName: "kinde_role",
			importID: "role_sw1",
			seed: func(f *fakeKinde) {
				f.roles["role_sw1"] = map[string]any{
					"id": "role_sw1", "name": "Administrator", "key": "admin",
					"description": "Full access", "is_default_role": false,
				}
			},
			config: map[string]tftypes.Value{
				"name":        str("Administrator renamed"),
				"key":         str("admin"),
				"description": str("Full access"),
			},
		},
		{
			typeName: "kinde_permission",
			importID: "perm_sw1",
			seed: func(f *fakeKinde) {
				f.permissions["perm_sw1"] = map[string]any{
					"id": "perm_sw1", "name": "Read reports", "key": "read:reports", "description": "",
				}
			},
			config: map[string]tftypes.Value{
				"name": str("Read reports renamed"),
				"key":  str("read:reports"),
			},
		},
		{
			typeName: "kinde_webhook",
			importID: "wh_sw1",
			seed: func(f *fakeKinde) {
				f.webhooks["wh_sw1"] = map[string]any{
					"id": "wh_sw1", "name": "Hook", "endpoint": "https://example.com/hook",
					"event_types": []any{"user.created"}, "created_on": "2024-01-01T00:00:00Z",
				}
			},
			config: map[string]tftypes.Value{
				"name":        str("Hook renamed"),
				"endpoint":    str("https://example.com/hook"),
				"event_types": strList("user.created"),
			},
		},
		{
			typeName: "kinde_environment_variable",
			importID: "env_var_sw1",
			seed: func(f *fakeKinde) {
				f.envVars["env_var_sw1"] = map[string]any{
					"id": "env_var_sw1", "key": "MY_VAR", "value": "old",
					"is_secret": false, "created_on": "2024-01-01T00:00:00Z",
				}
			},
			config: map[string]tftypes.Value{
				"key":   str("MY_VAR"),
				"value": str("new"),
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.typeName, func(t *testing.T) {
			f := newFakeKinde(t)
			f.mu.Lock()
			tc.seed(f)
			f.mu.Unlock()

			planned, replace := importAndPlanChange(t, f, tc.typeName, tc.importID, tc.config)
			if len(replace) > 0 {
				t.Fatalf("changing an updatable attribute of an imported %s must plan an in-place update, got RequiresReplace: %v", tc.typeName, replace)
			}

			// The plan must also be quiet: attributes the user did not touch
			// must not churn to "(known after apply)".
			allowed := map[string]bool{}
			for _, name := range tc.allowUnknown {
				allowed[name] = true
			}
			var plannedVals map[string]tftypes.Value
			if err := planned.As(&plannedVals); err != nil {
				t.Fatal(err)
			}
			for name, v := range plannedVals {
				if !v.IsFullyKnown() && !allowed[name] {
					t.Errorf("%s: attribute %q planned as unknown (\"known after apply\") on an unrelated change", tc.typeName, name)
				}
			}
		})
	}
}
