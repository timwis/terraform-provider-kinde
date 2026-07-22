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
//     replacements),
//   - converts list attributes whose order the API does not preserve into
//     sets (e.g. webhook event_types come back sorted alphabetically),
//   - attaches plan modifiers: RequiresReplace for attributes the API cannot
//     change after creation, UseStateForUnknown for stable server-assigned
//     values, and the provider's KeepStateForUnknown for computed attributes
//     the server never changes on its own (so they do not show as
//     "(known after apply)" on every update), and
//   - overrides descriptions that the merge picked up from the wrong schema
//     (e.g. an entity attribute that collides with an envelope field).
//
// Every rule that names an attribute fails the build if that attribute is
// missing from the spec, so a Kinde API change that drops or renames an
// attribute surfaces here instead of silently losing behaviour.
//
// Usage: specflatten -input provider_code_spec.json -output provider_code_spec.json
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"sort"
	"strings"
)

// rules describes the adjustments for a single resource or data source.
type rules struct {
	envelope      string   // single_nested attribute to hoist, "" for none
	drop          []string // top-level attributes to remove
	addComputedID bool     // add a computed string "id" if missing
	sensitive     []string // attributes to mark sensitive
	promote       []string // attributes to switch to computed_optional
	writeOnly     []string // attributes to switch to plain optional
	toSet         []string // list attributes to convert to sets

	// requiresReplace attributes get a RequiresReplace plan modifier: the
	// API has no way to change them after creation.
	requiresReplace []string
	// useStateForUnknown attributes get a UseStateForUnknown plan modifier:
	// stable server-assigned values that are never null in state.
	useStateForUnknown []string
	// keepState attributes get the provider's KeepStateForUnknown plan
	// modifier: computed attributes (possibly null in state) that the server
	// never changes on its own.
	keepState []string
	// keepStateUnless maps a derived attribute to the attributes that drive
	// it: the state value is kept only while every driver is unchanged.
	keepStateUnless map[string][]string

	descriptions map[string]string // attribute description overrides
}

var resourceRules = map[string]rules{
	"api": {
		envelope: "api",
		// There is no update endpoint for APIs, so every change replaces.
		requiresReplace:    []string{"name", "audience"},
		useStateForUnknown: []string{"id", "is_management_api"},
	},
	"application": {
		envelope:  "application",
		sensitive: []string{"client_secret"},
		promote:   []string{"login_uri", "homepage_uri"},
		// org_code is accepted at create but never returned by any read
		// endpoint, so it must not be computed.
		writeOnly: []string{"org_code"},
		// The API has no way to change these after creation.
		requiresReplace:    []string{"type", "org_code"},
		useStateForUnknown: []string{"id", "client_id", "client_secret"},
		// These may legitimately be null in state, which UseStateForUnknown
		// cannot preserve. The server never changes them behind our back.
		keepState: []string{"has_cancel_button", "login_uri", "homepage_uri"},
	},
	"environment_variable": {
		envelope: "environment_variable",
		// The value may hold a secret (and is write-only when is_secret is
		// set), so never print it in plan output.
		sensitive:          []string{"value"},
		useStateForUnknown: []string{"id", "created_on"},
		keepState:          []string{"is_secret"},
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
		useStateForUnknown: []string{"code", "created_on"},
		// Everything the server does not change on its own keeps its state
		// value in plans instead of showing "(known after apply)" on every
		// update.
		keepState: []string{
			"handle", "external_id", "is_default", "is_auto_membership_enabled",
			"is_suspended", "allowed_domains",
			"background_color", "background_color_dark",
			"button_color", "button_color_dark",
			"button_text_color", "button_text_color_dark",
			"link_color", "link_color_dark", "theme_code",
			"button_border_radius", "card_border_radius", "input_border_radius",
			"favicon_svg", "favicon_fallback", "logo", "logo_dark",
			"sender_name", "sender_email",
		},
		// Derived attributes: the server recomputes these when their driver
		// changes, so only keep state while the driver is unchanged.
		keepStateUnless: map[string][]string{
			"color_scheme": {"theme_code"},
			"suspended_on": {"is_suspended"},
		},
	},
	"permission": {
		addComputedID:      true,
		useStateForUnknown: []string{"id"},
		keepState:          []string{"name", "key", "description"},
	},
	"role": {
		envelope: "role",
		// assignment_permission_id is accepted on create/update but never
		// returned by the read endpoint.
		writeOnly:          []string{"assignment_permission_id"},
		useStateForUnknown: []string{"id"},
		keepState:          []string{"name", "key", "description", "is_default_role"},
	},
	"webhook": {
		envelope: "webhook",
		// The API returns event types sorted alphabetically regardless of
		// the order they were sent in, so model them as an unordered set.
		toSet: []string{"event_types"},
		// The update endpoint does not accept a new endpoint URL.
		requiresReplace:    []string{"endpoint"},
		useStateForUnknown: []string{"id"},
		keepState:          []string{"description"},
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

	if err := applyAll(spec, "resources", resourceRules, true); err != nil {
		return nil, err
	}
	if err := applyAll(spec, "datasources", datasourceRules, false); err != nil {
		return nil, err
	}

	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetIndent("", "\t")
	enc.SetEscapeHTML(false)
	if err := enc.Encode(spec); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func applyAll(spec map[string]any, kind string, ruleSet map[string]rules, isResource bool) error {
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
		attrList, err := apply(attrList, r, isResource && known)
		if err != nil {
			return fmt.Errorf("%s %q: %w", strings.TrimSuffix(kind, "s"), name, err)
		}
		schema["attributes"] = attrList
	}
	return nil
}

func apply(attrList []any, r rules, forceComputedID bool) ([]any, error) {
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
		for _, s := range r.toSet {
			if name == s {
				if list, ok := attr["list"]; ok {
					delete(attr, "list")
					attr["set"] = list
				}
			}
		}

		// Plan modifiers go last so they see the final attribute type (e.g.
		// after a list was converted to a set).
		typ, body := attrType(attr)
		for _, n := range r.requiresReplace {
			if name == n {
				addPlanModifier(body, frameworkPlanModifier(typ, "RequiresReplace()"))
			}
		}
		for _, n := range r.useStateForUnknown {
			if name == n {
				addPlanModifier(body, frameworkPlanModifier(typ, "UseStateForUnknown()"))
			}
		}
		for _, n := range r.keepState {
			if name == n {
				addPlanModifier(body, keepStatePlanModifier("planmodifiers.KeepStateForUnknown()"))
			}
		}
		if drivers, ok := r.keepStateUnless[name]; ok {
			quoted := make([]string, len(drivers))
			for i, d := range drivers {
				quoted[i] = fmt.Sprintf("%q", d)
			}
			addPlanModifier(body, keepStatePlanModifier(
				fmt.Sprintf("planmodifiers.KeepStateForUnknownUnless(%s)", strings.Join(quoted, ", "))))
		}

		if desc, ok := r.descriptions[name]; ok {
			body["description"] = desc
		}
	}

	if err := checkRuleTargets(out, r); err != nil {
		return nil, err
	}
	return out, nil
}

// planModifierPackages maps a provider code spec attribute type key to the
// terraform-plugin-framework plan modifier package for that type.
var planModifierPackages = map[string]string{
	"string": "stringplanmodifier",
	"bool":   "boolplanmodifier",
	"int64":  "int64planmodifier",
	"list":   "listplanmodifier",
	"set":    "setplanmodifier",
}

// frameworkPlanModifier builds the spec representation of a built-in plan
// modifier (e.g. stringplanmodifier.RequiresReplace()) for an attribute of
// the given spec type key.
func frameworkPlanModifier(typ, call string) map[string]any {
	pkg, ok := planModifierPackages[typ]
	if !ok {
		panic(fmt.Sprintf("no plan modifier package known for attribute type %q", typ))
	}
	return customPlanModifier(
		"github.com/hashicorp/terraform-plugin-framework/resource/schema/"+pkg,
		pkg+"."+call,
	)
}

// keepStatePlanModifier builds the spec representation of one of the
// provider's own plan modifiers.
func keepStatePlanModifier(definition string) map[string]any {
	return customPlanModifier(
		"github.com/timwis/terraform-provider-kinde/internal/planmodifiers",
		definition,
	)
}

func customPlanModifier(importPath, definition string) map[string]any {
	return map[string]any{
		"custom": map[string]any{
			"imports":           []any{map[string]any{"path": importPath}},
			"schema_definition": definition,
		},
	}
}

// addPlanModifier appends a plan modifier to the attribute body unless an
// identical one is already present, so re-running the tool over its own
// output stays idempotent.
func addPlanModifier(body map[string]any, mod map[string]any) {
	def := mod["custom"].(map[string]any)["schema_definition"]
	list, _ := body["plan_modifiers"].([]any)
	for _, existing := range list {
		em, ok := existing.(map[string]any)
		if !ok {
			continue
		}
		if c, ok := em["custom"].(map[string]any); ok && c["schema_definition"] == def {
			return
		}
	}
	body["plan_modifiers"] = append(list, mod)
}

// checkRuleTargets fails when a rule names an attribute that does not exist
// in the final attribute list, so a Kinde API change that drops or renames an
// attribute is caught at generation time instead of silently losing the
// intended behaviour.
func checkRuleTargets(attrList []any, r rules) error {
	present := map[string]bool{}
	for _, item := range attrList {
		if attr, ok := item.(map[string]any); ok {
			if name, _ := attr["name"].(string); name != "" {
				present[name] = true
			}
		}
	}

	missing := map[string]bool{}
	requireAll := func(names []string) {
		for _, n := range names {
			if !present[n] {
				missing[n] = true
			}
		}
	}
	requireAll(r.sensitive)
	requireAll(r.promote)
	requireAll(r.writeOnly)
	requireAll(r.toSet)
	requireAll(r.requiresReplace)
	requireAll(r.useStateForUnknown)
	requireAll(r.keepState)
	for name := range r.keepStateUnless {
		requireAll([]string{name})
	}
	for name := range r.descriptions {
		requireAll([]string{name})
	}

	if len(missing) == 0 {
		return nil
	}
	names := make([]string, 0, len(missing))
	for n := range missing {
		names = append(names, n)
	}
	sort.Strings(names)
	return fmt.Errorf("rules reference attributes that do not exist in the spec: %s", strings.Join(names, ", "))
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
