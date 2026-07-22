package main

import (
	"encoding/json"
	"testing"
)

const inputSpec = `{
  "provider": {"name": "kinde"},
  "resources": [
    {
      "name": "application",
      "schema": {
        "attributes": [
          {"name": "name", "string": {"computed_optional_required": "required"}},
          {"name": "type", "string": {"computed_optional_required": "required"}},
          {"name": "org_code", "string": {"computed_optional_required": "computed_optional"}},
          {
            "name": "application",
            "single_nested": {
              "computed_optional_required": "computed",
              "attributes": [
                {"name": "id", "string": {"computed_optional_required": "computed"}},
                {"name": "client_id", "string": {"computed_optional_required": "computed"}},
                {"name": "client_secret", "string": {"computed_optional_required": "computed"}},
                {"name": "login_uri", "string": {"computed_optional_required": "computed"}},
                {"name": "homepage_uri", "string": {"computed_optional_required": "computed"}},
                {"name": "has_cancel_button", "bool": {"computed_optional_required": "computed"}},
                {"name": "name", "string": {"computed_optional_required": "computed"}}
              ]
            }
          },
          {"name": "id", "string": {"computed_optional_required": "computed_optional"}}
        ]
      }
    },
    {
      "name": "permission",
      "schema": {
        "attributes": [
          {"name": "name", "string": {"computed_optional_required": "computed_optional"}},
          {"name": "key", "string": {"computed_optional_required": "computed_optional"}},
          {"name": "description", "string": {"computed_optional_required": "computed_optional"}}
        ]
      }
    },
    {
      "name": "organization",
      "schema": {
        "attributes": [
          {"name": "name", "string": {"computed_optional_required": "required"}},
          {"name": "code", "string": {"computed_optional_required": "computed", "description": "Response code."}},
          {"name": "message", "string": {"computed_optional_required": "computed"}},
          {"name": "organization", "single_nested": {"computed_optional_required": "computed", "attributes": []}},
          {"name": "is_suspended", "bool": {"computed_optional_required": "computed"}},
          {"name": "created_on", "string": {"computed_optional_required": "computed"}},
          {"name": "handle", "string": {"computed_optional_required": "computed_optional"}},
          {"name": "external_id", "string": {"computed_optional_required": "computed_optional"}},
          {"name": "is_default", "bool": {"computed_optional_required": "computed"}},
          {"name": "is_auto_membership_enabled", "bool": {"computed_optional_required": "computed_optional"}},
          {"name": "allowed_domains", "list": {"computed_optional_required": "computed", "element_type": {"string": {}}}},
          {"name": "background_color", "string": {"computed_optional_required": "computed_optional"}},
          {"name": "background_color_dark", "string": {"computed_optional_required": "computed_optional"}},
          {"name": "button_color", "string": {"computed_optional_required": "computed_optional"}},
          {"name": "button_color_dark", "string": {"computed_optional_required": "computed_optional"}},
          {"name": "button_text_color", "string": {"computed_optional_required": "computed_optional"}},
          {"name": "button_text_color_dark", "string": {"computed_optional_required": "computed_optional"}},
          {"name": "link_color", "string": {"computed_optional_required": "computed_optional"}},
          {"name": "link_color_dark", "string": {"computed_optional_required": "computed_optional"}},
          {"name": "theme_code", "string": {"computed_optional_required": "computed_optional"}},
          {"name": "color_scheme", "string": {"computed_optional_required": "computed"}},
          {"name": "button_border_radius", "int64": {"computed_optional_required": "computed"}},
          {"name": "card_border_radius", "int64": {"computed_optional_required": "computed"}},
          {"name": "input_border_radius", "int64": {"computed_optional_required": "computed"}},
          {"name": "favicon_svg", "string": {"computed_optional_required": "computed"}},
          {"name": "favicon_fallback", "string": {"computed_optional_required": "computed"}},
          {"name": "logo", "string": {"computed_optional_required": "computed"}},
          {"name": "logo_dark", "string": {"computed_optional_required": "computed"}},
          {"name": "sender_name", "string": {"computed_optional_required": "computed_optional"}},
          {"name": "sender_email", "string": {"computed_optional_required": "computed_optional"}},
          {"name": "suspended_on", "string": {"computed_optional_required": "computed"}}
        ]
      }
    }
  ],
  "datasources": [
    {
      "name": "business",
      "schema": {
        "attributes": [
          {
            "name": "business",
            "single_nested": {
              "computed_optional_required": "computed",
              "attributes": [
                {"name": "code", "string": {"computed_optional_required": "computed"}}
              ]
            }
          }
        ]
      }
    }
  ]
}`

func transformed(t *testing.T) map[string]any {
	t.Helper()
	out, err := Transform([]byte(inputSpec))
	if err != nil {
		t.Fatalf("Transform returned error: %v", err)
	}
	var spec map[string]any
	if err := json.Unmarshal(out, &spec); err != nil {
		t.Fatalf("Transform output is not valid JSON: %v", err)
	}
	return spec
}

func findNamed(t *testing.T, spec map[string]any, kind, name string) map[string]any {
	t.Helper()
	list, ok := spec[kind].([]any)
	if !ok {
		t.Fatalf("spec has no %q list", kind)
	}
	for _, item := range list {
		m := item.(map[string]any)
		if m["name"] == name {
			return m
		}
	}
	t.Fatalf("%s %q not found", kind, name)
	return nil
}

func attrs(t *testing.T, block map[string]any) map[string]map[string]any {
	t.Helper()
	schema := block["schema"].(map[string]any)
	raw := schema["attributes"].([]any)
	out := map[string]map[string]any{}
	for _, item := range raw {
		m := item.(map[string]any)
		out[m["name"].(string)] = m
	}
	return out
}

func testAttrType(attr map[string]any) (string, map[string]any) {
	for k, v := range attr {
		if k == "name" {
			continue
		}
		return k, v.(map[string]any)
	}
	return "", nil
}

func TestEnvelopeIsHoisted(t *testing.T) {
	spec := transformed(t)
	app := attrs(t, findNamed(t, spec, "resources", "application"))

	if _, exists := app["application"]; exists {
		t.Error("envelope attribute 'application' should have been removed")
	}
	if _, exists := app["client_secret"]; !exists {
		t.Error("nested 'client_secret' should have been hoisted to top level")
	}
	// A hoisted child must not clobber an existing top-level attribute.
	_, nameBody := testAttrType(app["name"])
	if got := nameBody["computed_optional_required"]; got != "required" {
		t.Errorf("top-level 'name' should stay required, got %v", got)
	}
}

func TestIDForcedToComputed(t *testing.T) {
	spec := transformed(t)
	app := attrs(t, findNamed(t, spec, "resources", "application"))
	_, idBody := testAttrType(app["id"])
	if got := idBody["computed_optional_required"]; got != "computed" {
		t.Errorf("'id' should be computed, got %v", got)
	}
}

func TestClientSecretMarkedSensitive(t *testing.T) {
	spec := transformed(t)
	app := attrs(t, findNamed(t, spec, "resources", "application"))
	_, body := testAttrType(app["client_secret"])
	if body["sensitive"] != true {
		t.Error("'client_secret' should be marked sensitive")
	}
}

func TestPromotedAttributesBecomeComputedOptional(t *testing.T) {
	spec := transformed(t)

	app := attrs(t, findNamed(t, spec, "resources", "application"))
	_, loginURI := testAttrType(app["login_uri"])
	if got := loginURI["computed_optional_required"]; got != "computed_optional" {
		t.Errorf("'login_uri' should be computed_optional, got %v", got)
	}

	org := attrs(t, findNamed(t, spec, "resources", "organization"))
	_, suspended := testAttrType(org["is_suspended"])
	if got := suspended["computed_optional_required"]; got != "computed_optional" {
		t.Errorf("'is_suspended' should be computed_optional, got %v", got)
	}
}

func TestPermissionGainsComputedID(t *testing.T) {
	spec := transformed(t)
	perm := attrs(t, findNamed(t, spec, "resources", "permission"))
	idAttr, exists := perm["id"]
	if !exists {
		t.Fatal("permission should have an 'id' attribute added")
	}
	typ, body := testAttrType(idAttr)
	if typ != "string" {
		t.Errorf("added 'id' should be a string, got %s", typ)
	}
	if got := body["computed_optional_required"]; got != "computed" {
		t.Errorf("added 'id' should be computed, got %v", got)
	}
}

func TestOrganizationEnvelopeAndMessageDropped(t *testing.T) {
	spec := transformed(t)
	org := attrs(t, findNamed(t, spec, "resources", "organization"))
	if _, exists := org["message"]; exists {
		t.Error("'message' should have been dropped from organization")
	}
	if _, exists := org["organization"]; exists {
		t.Error("nested 'organization' envelope should have been dropped")
	}
}

// A computed attribute the API never returns would sit null in state and be
// planned as unknown on every change, so write-only request fields must be
// plain optional.
func TestWriteOnlyAttributesBecomeOptional(t *testing.T) {
	spec := transformed(t)
	app := attrs(t, findNamed(t, spec, "resources", "application"))
	_, body := testAttrType(app["org_code"])
	if got := body["computed_optional_required"]; got != "optional" {
		t.Errorf("'org_code' should be optional, got %v", got)
	}
}

func TestOrganizationCodeDescriptionOverridden(t *testing.T) {
	spec := transformed(t)
	org := attrs(t, findNamed(t, spec, "resources", "organization"))
	_, body := testAttrType(org["code"])
	if got := body["description"]; got != "The unique identifier for the organization." {
		t.Errorf("'code' description should be overridden, got %v", got)
	}
}

func TestBusinessDatasourceHoisted(t *testing.T) {
	spec := transformed(t)
	biz := attrs(t, findNamed(t, spec, "datasources", "business"))
	if _, exists := biz["business"]; exists {
		t.Error("envelope attribute 'business' should have been removed")
	}
	if _, exists := biz["code"]; !exists {
		t.Error("nested 'code' should have been hoisted")
	}
}

func TestUnknownResourcesPassThrough(t *testing.T) {
	in := `{"provider":{"name":"kinde"},"resources":[{"name":"mystery","schema":{"attributes":[{"name":"x","string":{"computed_optional_required":"required"}}]}}]}`
	out, err := Transform([]byte(in))
	if err != nil {
		t.Fatalf("Transform returned error: %v", err)
	}
	var spec map[string]any
	if err := json.Unmarshal(out, &spec); err != nil {
		t.Fatal(err)
	}
	m := attrs(t, findNamed(t, spec, "resources", "mystery"))
	if _, exists := m["x"]; !exists {
		t.Error("unknown resource attributes should pass through untouched")
	}
}

// planModifierDefs returns the schema_definition strings of an attribute's
// plan modifiers.
func planModifierDefs(t *testing.T, attr map[string]any) []string {
	t.Helper()
	_, body := testAttrType(attr)
	raw, _ := body["plan_modifiers"].([]any)
	var defs []string
	for _, item := range raw {
		mod := item.(map[string]any)
		custom := mod["custom"].(map[string]any)
		defs = append(defs, custom["schema_definition"].(string))
	}
	return defs
}

func TestPlanModifiersInjected(t *testing.T) {
	spec := transformed(t)

	app := attrs(t, findNamed(t, spec, "resources", "application"))
	if got := planModifierDefs(t, app["type"]); len(got) != 1 || got[0] != "stringplanmodifier.RequiresReplace()" {
		t.Errorf("'type' should get RequiresReplace, got %v", got)
	}
	if got := planModifierDefs(t, app["client_secret"]); len(got) != 1 || got[0] != "stringplanmodifier.UseStateForUnknown()" {
		t.Errorf("'client_secret' should get UseStateForUnknown, got %v", got)
	}
	if got := planModifierDefs(t, app["has_cancel_button"]); len(got) != 1 || got[0] != "planmodifiers.KeepStateForUnknown()" {
		t.Errorf("'has_cancel_button' should get KeepStateForUnknown, got %v", got)
	}

	org := attrs(t, findNamed(t, spec, "resources", "organization"))
	if got := planModifierDefs(t, org["color_scheme"]); len(got) != 1 || got[0] != `planmodifiers.KeepStateForUnknownUnless("theme_code")` {
		t.Errorf("'color_scheme' should get KeepStateForUnknownUnless(theme_code), got %v", got)
	}
	// The modifier package must follow the attribute type.
	if got := planModifierDefs(t, org["button_border_radius"]); len(got) != 1 || got[0] != "planmodifiers.KeepStateForUnknown()" {
		t.Errorf("'button_border_radius' should get KeepStateForUnknown, got %v", got)
	}
}

// Transforming the tool's own output must be a no-op: the Makefile writes the
// transformed spec back to the same file, and modifiers must not duplicate.
func TestTransformIsIdempotent(t *testing.T) {
	once, err := Transform([]byte(inputSpec))
	if err != nil {
		t.Fatalf("first Transform: %v", err)
	}
	twice, err := Transform(once)
	if err != nil {
		t.Fatalf("second Transform: %v", err)
	}
	if string(once) != string(twice) {
		t.Error("Transform is not idempotent over its own output")
	}
}

// A rule naming an attribute that does not exist must fail the build, so a
// Kinde API change that drops or renames an attribute is caught at
// generation time.
func TestUnmatchedRuleTargetFails(t *testing.T) {
	attrList := []any{
		map[string]any{"name": "present", "string": map[string]any{"computed_optional_required": "computed"}},
	}
	_, err := apply(attrList, rules{keepState: []string{"missing_attribute"}}, false)
	if err == nil {
		t.Fatal("apply should fail when a rule references a missing attribute")
	}
}
