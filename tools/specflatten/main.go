// Command specflatten post-processes the provider code spec produced by
// tfplugingen-openapi for the Kinde Management API.
//
// The Kinde API wraps single-entity responses in an envelope such as
// {code, message, application: {...}}. tfplugingen-openapi maps that envelope
// verbatim, which would surface awkward nested attributes in the Terraform
// schema. This tool:
//
//   - hoists entity envelope attributes to the top level,
//   - drops residual envelope fields (e.g. message),
//   - forces resource IDs to be computed,
//   - adds a computed id for resources whose create response has no ID,
//   - marks secrets as sensitive,
//   - promotes attributes that are settable via update endpoints (but absent
//     from the create request) from computed to optional+computed,
//   - demotes write-only request attributes from optional+computed to plain
//     optional (a computed attribute the API never echoes back sits null in
//     state, and the framework then plans it as unknown on every change,
//     which turns plan modifiers like RequiresReplace into forced
//     replacements), and
//   - overrides descriptions that the merge picked up from the wrong schema
//     (e.g. an entity attribute that collides with an envelope field).
//
// Usage: specflatten -input provider_code_spec.json -output provider_code_spec.json
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"log"
	"os"
)

// rules describes the adjustments for a single resource or data source.
type rules struct {
	envelope      string            // single_nested attribute to hoist, "" for none
	drop          []string          // top-level attributes to remove
	addComputedID bool              // add a computed string "id" if missing
	sensitive     []string          // attributes to mark sensitive
	promote       []string          // attributes to switch to computed_optional
	writeOnly     []string          // attributes to switch to plain optional
	descriptions  map[string]string // attribute description overrides
}

var resourceRules = map[string]rules{
	"api": {
		envelope: "api",
	},
	"application": {
		envelope:  "application",
		sensitive: []string{"client_secret"},
		promote:   []string{"login_uri", "homepage_uri"},
		// org_code is accepted at create but never returned by any read
		// endpoint, so it must not be computed.
		writeOnly: []string{"org_code"},
	},
	"environment_variable": {
		envelope: "environment_variable",
	},
	"organization": {
		drop:    []string{"message", "organization"},
		promote: []string{"is_suspended", "allowed_domains"},
		// The read response's "code" (the org identifier) collides with the
		// create response's "code" (the HTTP status string), and the merge
		// keeps the latter's description.
		descriptions: map[string]string{
			"code": "The unique identifier for the organization.",
		},
	},
	"permission": {
		addComputedID: true,
	},
	"role": {
		envelope: "role",
		// assignment_permission_id is accepted on create/update but never
		// returned by the read endpoint.
		writeOnly: []string{"assignment_permission_id"},
	},
	"webhook": {
		envelope: "webhook",
	},
}

var datasourceRules = map[string]rules{
	"business": {
		envelope: "business",
	},
}

func main() {
	input := flag.String("input", "provider_code_spec.json", "path to provider code spec")
	output := flag.String("output", "provider_code_spec.json", "path to write transformed spec")
	flag.Parse()

	data, err := os.ReadFile(*input)
	if err != nil {
		log.Fatalf("reading %s: %v", *input, err)
	}
	out, err := Transform(data)
	if err != nil {
		log.Fatalf("transforming spec: %v", err)
	}
	if err := os.WriteFile(*output, out, 0o644); err != nil {
		log.Fatalf("writing %s: %v", *output, err)
	}
}

// Transform applies the Kinde-specific rules to a provider code spec document.
func Transform(data []byte) ([]byte, error) {
	var spec map[string]any
	if err := json.Unmarshal(data, &spec); err != nil {
		return nil, err
	}

	applyAll(spec, "resources", resourceRules, true)
	applyAll(spec, "datasources", datasourceRules, false)

	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetIndent("", "\t")
	enc.SetEscapeHTML(false)
	if err := enc.Encode(spec); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func applyAll(spec map[string]any, kind string, ruleSet map[string]rules, isResource bool) {
	items, _ := spec[kind].([]any)
	for _, item := range items {
		block, ok := item.(map[string]any)
		if !ok {
			continue
		}
		name, _ := block["name"].(string)
		r, known := ruleSet[name]
		if !known && !isResource {
			continue
		}
		schema, ok := block["schema"].(map[string]any)
		if !ok {
			continue
		}
		attrList, ok := schema["attributes"].([]any)
		if !ok {
			continue
		}
		attrList = apply(attrList, r, isResource && known)
		schema["attributes"] = attrList
	}
}

func apply(attrList []any, r rules, forceComputedID bool) []any {
	drop := map[string]bool{}
	for _, name := range r.drop {
		drop[name] = true
	}

	present := map[string]bool{}
	for _, item := range attrList {
		attr, ok := item.(map[string]any)
		if !ok {
			continue
		}
		name, _ := attr["name"].(string)
		present[name] = true
	}

	var out []any
	var hoisted []any
	for _, item := range attrList {
		attr, ok := item.(map[string]any)
		if !ok {
			out = append(out, item)
			continue
		}
		name, _ := attr["name"].(string)
		if drop[name] {
			continue
		}
		if r.envelope != "" && name == r.envelope {
			hoisted = append(hoisted, envelopeChildren(attr, present)...)
			continue
		}
		out = append(out, attr)
	}
	out = append(out, hoisted...)

	if r.addComputedID && !present["id"] {
		out = append(out, map[string]any{
			"name": "id",
			"string": map[string]any{
				"computed_optional_required": "computed",
				"description":                "The unique identifier of the resource.",
			},
		})
	}

	for _, item := range out {
		attr, ok := item.(map[string]any)
		if !ok {
			continue
		}
		name, _ := attr["name"].(string)
		_, body := attrType(attr)
		if body == nil {
			continue
		}
		if forceComputedID && name == "id" {
			body["computed_optional_required"] = "computed"
		}
		for _, s := range r.sensitive {
			if name == s {
				body["sensitive"] = true
			}
		}
		for _, p := range r.promote {
			if name == p {
				body["computed_optional_required"] = "computed_optional"
			}
		}
		for _, o := range r.writeOnly {
			if name == o {
				body["computed_optional_required"] = "optional"
			}
		}
		if desc, ok := r.descriptions[name]; ok {
			body["description"] = desc
		}
	}
	return out
}

// envelopeChildren returns the children of a single_nested envelope attribute
// that do not collide with an existing top-level attribute.
func envelopeChildren(attr map[string]any, present map[string]bool) []any {
	_, body := attrType(attr)
	if body == nil {
		return nil
	}
	children, _ := body["attributes"].([]any)
	var out []any
	for _, child := range children {
		childAttr, ok := child.(map[string]any)
		if !ok {
			continue
		}
		name, _ := childAttr["name"].(string)
		if present[name] {
			continue
		}
		out = append(out, childAttr)
	}
	return out
}

// attrType returns the type key (e.g. "string", "single_nested") and its body
// for a provider code spec attribute.
func attrType(attr map[string]any) (string, map[string]any) {
	for k, v := range attr {
		if k == "name" {
			continue
		}
		if body, ok := v.(map[string]any); ok {
			return k, body
		}
	}
	return "", nil
}
