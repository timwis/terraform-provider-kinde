package provider

import (
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
)

// The generated schema files must not be edited by hand, so plan modifiers
// are attached here after the fact.

// requiresReplace adds a RequiresReplace plan modifier to the named
// attributes. Panics on unknown attributes or unsupported types so that a
// schema regeneration that drops an attribute fails loudly in tests.
func requiresReplace(attrs map[string]schema.Attribute, names ...string) {
	for _, name := range names {
		switch a := mustAttr(attrs, name).(type) {
		case schema.StringAttribute:
			a.PlanModifiers = append(a.PlanModifiers, stringplanmodifier.RequiresReplace())
			attrs[name] = a
		case schema.BoolAttribute:
			a.PlanModifiers = append(a.PlanModifiers, boolplanmodifier.RequiresReplace())
			attrs[name] = a
		case schema.ListAttribute:
			a.PlanModifiers = append(a.PlanModifiers, listplanmodifier.RequiresReplace())
			attrs[name] = a
		default:
			panic(fmt.Sprintf("requiresReplace: unsupported attribute type %T for %q", a, name))
		}
	}
}

// useStateForUnknown adds a UseStateForUnknown plan modifier to the named
// attributes.
func useStateForUnknown(attrs map[string]schema.Attribute, names ...string) {
	for _, name := range names {
		switch a := mustAttr(attrs, name).(type) {
		case schema.StringAttribute:
			a.PlanModifiers = append(a.PlanModifiers, stringplanmodifier.UseStateForUnknown())
			attrs[name] = a
		case schema.BoolAttribute:
			a.PlanModifiers = append(a.PlanModifiers, boolplanmodifier.UseStateForUnknown())
			attrs[name] = a
		case schema.ListAttribute:
			a.PlanModifiers = append(a.PlanModifiers, listplanmodifier.UseStateForUnknown())
			attrs[name] = a
		default:
			panic(fmt.Sprintf("useStateForUnknown: unsupported attribute type %T for %q", a, name))
		}
	}
}

func mustAttr(attrs map[string]schema.Attribute, name string) schema.Attribute {
	a, ok := attrs[name]
	if !ok {
		panic(fmt.Sprintf("schema has no attribute %q; was the generated code regenerated with different mappings?", name))
	}
	return a
}
