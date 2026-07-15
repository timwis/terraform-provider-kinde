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
                {"name": "client_secret", "string": {"computed_optional_required": "computed"}},
                {"name": "login_uri", "string": {"computed_optional_required": "computed"}},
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
          {"name": "key", "string": {"computed_optional_required": "computed_optional"}}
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
          {"name": "is_suspended", "bool": {"computed_optional_required": "computed"}}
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
