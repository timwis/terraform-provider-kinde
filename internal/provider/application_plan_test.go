package provider

// Plan-level regression tests for kinde_application, driven through the same
// tfprotov6 calls Terraform core makes (ImportResourceState -> ReadResource ->
// PlanResourceChange) so they run under plain `go test` without a terraform
// binary.
//
// Regression: org_code used to be optional+computed with RequiresReplace.
// The API never returns it, so it sat null in state; on any config change the
// framework plans computed null-config attributes as unknown, and the
// RequiresReplace modifier then saw unknown != null and forced every imported
// (or renamed) application to be destroyed and recreated.

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func planProtoServer(t *testing.T, url string) tfprotov6.ProviderServer {
	t.Helper()
	ctx := context.Background()

	srv, err := providerserver.NewProtocol6WithError(New("test")())()
	if err != nil {
		t.Fatal(err)
	}

	schemaResp, err := srv.GetProviderSchema(ctx, &tfprotov6.GetProviderSchemaRequest{})
	if err != nil {
		t.Fatal(err)
	}
	provType := schemaResp.Provider.ValueType()
	cfg, err := tfprotov6.NewDynamicValue(provType, tftypes.NewValue(provType, map[string]tftypes.Value{
		"domain":        tftypes.NewValue(tftypes.String, url),
		"client_id":     tftypes.NewValue(tftypes.String, "acc-test-client"),
		"client_secret": tftypes.NewValue(tftypes.String, "acc-test-secret"),
		"audience":      tftypes.NewValue(tftypes.String, nil),
	}))
	if err != nil {
		t.Fatal(err)
	}
	confResp, err := srv.ConfigureProvider(ctx, &tfprotov6.ConfigureProviderRequest{Config: &cfg})
	if err != nil {
		t.Fatal(err)
	}
	failOnErrorDiags(t, "ConfigureProvider", confResp.Diagnostics)
	return srv
}

func failOnErrorDiags(t *testing.T, stage string, diags []*tfprotov6.Diagnostic) {
	t.Helper()
	for _, d := range diags {
		if d.Severity == tfprotov6.DiagnosticSeverityError {
			t.Fatalf("%s error: %s: %s", stage, d.Summary, d.Detail)
		}
	}
}

// resourceSchema returns a resource's object type and the set of computed
// attributes, read from the provider's own schema.
func resourceSchema(t *testing.T, srv tfprotov6.ProviderServer, typeName string) (tftypes.Object, map[string]bool) {
	t.Helper()
	schemaResp, err := srv.GetProviderSchema(context.Background(), &tfprotov6.GetProviderSchemaRequest{})
	if err != nil {
		t.Fatal(err)
	}
	rs, ok := schemaResp.ResourceSchemas[typeName]
	if !ok {
		t.Fatalf("provider has no %s schema", typeName)
	}
	computed := map[string]bool{}
	for _, a := range rs.Block.Attributes {
		if a.Computed {
			computed[a.Name] = true
		}
	}
	return rs.ValueType().(tftypes.Object), computed
}

// proposedNewState mirrors Terraform core's objchange.ProposedNew for a flat
// object schema: the config value wins when set, and a null config falls back
// to the prior value for computed attributes.
func proposedNewState(t *testing.T, objType tftypes.Object, prior, config tftypes.Value, computed map[string]bool) tftypes.Value {
	t.Helper()
	var priorVals, configVals map[string]tftypes.Value
	if err := prior.As(&priorVals); err != nil {
		t.Fatal(err)
	}
	if err := config.As(&configVals); err != nil {
		t.Fatal(err)
	}
	out := map[string]tftypes.Value{}
	for name := range objType.AttributeTypes {
		cv := configVals[name]
		if cv.IsNull() && computed[name] {
			out[name] = priorVals[name]
		} else {
			out[name] = cv
		}
	}
	return tftypes.NewValue(objType, out)
}

// nullConfigWith builds a config object value where every attribute is null
// except the given overrides.
func nullConfigWith(objType tftypes.Object, overrides map[string]tftypes.Value) tftypes.Value {
	vals := map[string]tftypes.Value{}
	for name, ty := range objType.AttributeTypes {
		if v, ok := overrides[name]; ok {
			vals[name] = v
		} else {
			vals[name] = tftypes.NewValue(ty, nil)
		}
	}
	return tftypes.NewValue(objType, vals)
}

// importAndPlanChange imports importID into typeName's state (with two reads,
// as Terraform performs after import and on plan refresh) and plans the given
// config, returning the planned state and the RequiresReplace paths of the
// resulting plan.
func importAndPlanChange(t *testing.T, f *fakeKinde, typeName, importID string, configOverrides map[string]tftypes.Value) (tftypes.Value, []*tftypes.AttributePath) {
	t.Helper()
	ctx := context.Background()

	srv := planProtoServer(t, f.URL)
	objType, computed := resourceSchema(t, srv, typeName)

	importResp, err := srv.ImportResourceState(ctx, &tfprotov6.ImportResourceStateRequest{
		TypeName: typeName,
		ID:       importID,
	})
	if err != nil {
		t.Fatal(err)
	}
	failOnErrorDiags(t, "ImportResourceState", importResp.Diagnostics)
	if len(importResp.ImportedResources) != 1 {
		t.Fatalf("expected 1 imported resource, got %d", len(importResp.ImportedResources))
	}

	// Terraform reads right after import, and again on plan (refresh).
	state := importResp.ImportedResources[0].State
	for _, stage := range []string{"ReadResource(import)", "ReadResource(refresh)"} {
		readResp, err := srv.ReadResource(ctx, &tfprotov6.ReadResourceRequest{
			TypeName:     typeName,
			CurrentState: state,
		})
		if err != nil {
			t.Fatal(err)
		}
		failOnErrorDiags(t, stage, readResp.Diagnostics)
		state = readResp.NewState
	}

	priorState, err := state.Unmarshal(objType)
	if err != nil {
		t.Fatal(err)
	}

	config := nullConfigWith(objType, configOverrides)
	configDV, err := tfprotov6.NewDynamicValue(objType, config)
	if err != nil {
		t.Fatal(err)
	}
	proposedDV, err := tfprotov6.NewDynamicValue(objType, proposedNewState(t, objType, priorState, config, computed))
	if err != nil {
		t.Fatal(err)
	}

	planResp, err := srv.PlanResourceChange(ctx, &tfprotov6.PlanResourceChangeRequest{
		TypeName:         typeName,
		PriorState:       state,
		Config:           &configDV,
		ProposedNewState: &proposedDV,
	})
	if err != nil {
		t.Fatal(err)
	}
	failOnErrorDiags(t, "PlanResourceChange", planResp.Diagnostics)

	planned, err := planResp.PlannedState.Unmarshal(objType)
	if err != nil {
		t.Fatal(err)
	}
	return planned, planResp.RequiresReplace
}

// importAndPlanRename covers the application-specific rename scenario.
func importAndPlanRename(t *testing.T, seed map[string]any) []*tftypes.AttributePath {
	t.Helper()
	f := newFakeKinde(t)
	f.mu.Lock()
	f.applications["app_pre1"] = seed
	f.mu.Unlock()

	_, replace := importAndPlanChange(t, f, "kinde_application", "app_pre1", map[string]tftypes.Value{
		"name": tftypes.NewValue(tftypes.String, "My app renamed"),
		"type": tftypes.NewValue(tftypes.String, "reg"),
	})
	return replace
}

func TestResourceApplicationImportRenamePlansUpdate(t *testing.T) {
	replace := importAndPlanRename(t, map[string]any{
		"id": "app_pre1", "name": "My app", "type": "reg",
		"client_id": "app_pre1", "client_secret": "secret_app_pre1",
	})
	if len(replace) > 0 {
		t.Fatalf("renaming an imported application must plan an in-place update, got RequiresReplace: %v", replace)
	}
}

// Some Kinde responses use display names for application types; the client
// normalises them, so the plan must still be an in-place update.
func TestResourceApplicationImportRenamePlansUpdate_DisplayNameType(t *testing.T) {
	replace := importAndPlanRename(t, map[string]any{
		"id": "app_pre1", "name": "My app", "type": "Back-end web",
		"client_id": "app_pre1", "client_secret": "secret_app_pre1",
	})
	if len(replace) > 0 {
		t.Fatalf("renaming an imported application must plan an in-place update, got RequiresReplace: %v", replace)
	}
}
