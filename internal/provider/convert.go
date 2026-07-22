package provider

import (
	"context"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// stringsFromList converts a framework list of strings into a Go slice. Null
// and unknown lists yield a nil slice.
func stringsFromList(ctx context.Context, l types.List) ([]string, diag.Diagnostics) {
	if l.IsNull() || l.IsUnknown() {
		return nil, nil
	}
	var out []string
	diags := l.ElementsAs(ctx, &out, false)
	return out, diags
}

// listFromStrings converts a Go slice into a framework list of strings. A nil
// slice yields a null list.
func listFromStrings(ctx context.Context, s []string) (types.List, diag.Diagnostics) {
	if s == nil {
		return types.ListNull(types.StringType), nil
	}
	return types.ListValueFrom(ctx, types.StringType, s)
}

// stringsFromSet converts a framework set of strings into a Go slice. Null
// and unknown sets yield a nil slice.
func stringsFromSet(ctx context.Context, s types.Set) ([]string, diag.Diagnostics) {
	if s.IsNull() || s.IsUnknown() {
		return nil, nil
	}
	var out []string
	diags := s.ElementsAs(ctx, &out, false)
	return out, diags
}

// setFromStrings converts a Go slice into a framework set of strings. A nil
// slice yields a null set.
func setFromStrings(ctx context.Context, s []string) (types.Set, diag.Diagnostics) {
	if s == nil {
		return types.SetNull(types.StringType), nil
	}
	return types.SetValueFrom(ctx, types.StringType, s)
}

// strPtr returns a pointer to the string value, or nil when the value is
// null or unknown. Unlike ValueStringPointer, unknown values (typical for
// optional+computed attributes with no configuration) become nil so they are
// omitted from API requests instead of being sent as "".
func strPtr(v types.String) *string {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}
	s := v.ValueString()
	return &s
}

// boolPtr is the bool counterpart of strPtr.
func boolPtr(v types.Bool) *bool {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}
	b := v.ValueBool()
	return &b
}

// diagsError renders diagnostics as a single error string for contexts where
// only an error can be returned.
func diagsError(diags diag.Diagnostics) string {
	var parts []string
	for _, d := range diags.Errors() {
		parts = append(parts, d.Summary()+": "+d.Detail())
	}
	return strings.Join(parts, "; ")
}
