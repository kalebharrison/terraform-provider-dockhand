package provider

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func TestValidateAgentTokenConfig(t *testing.T) {
	agent := types.StringValue("agent")
	token := types.StringValue("token-a")
	one := types.Int64Value(1)
	cases := map[string]struct {
		config environmentModel
		valid  bool
	}{
		"write-only":      {environmentModel{ConnectionType: agent, AgentTokenWO: token, AgentTokenWOVersion: one}, true},
		"unknown token":   {environmentModel{ConnectionType: agent, AgentTokenWO: types.StringUnknown(), AgentTokenWOVersion: one}, true},
		"plain token":     {environmentModel{ConnectionType: agent, AgentToken: token}, true},
		"no token":        {environmentModel{ConnectionType: agent}, true},
		"both tokens":     {environmentModel{ConnectionType: agent, AgentToken: token, AgentTokenWO: token, AgentTokenWOVersion: one}, false},
		"missing version": {environmentModel{ConnectionType: agent, AgentTokenWO: token}, false},
		"missing token":   {environmentModel{ConnectionType: agent, AgentTokenWOVersion: one}, false},
		"empty token":     {environmentModel{ConnectionType: agent, AgentTokenWO: types.StringValue(" "), AgentTokenWOVersion: one}, false},
		"not an agent":    {environmentModel{ConnectionType: types.StringValue("direct"), AgentTokenWO: token, AgentTokenWOVersion: one}, false},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			diags := validateAgentTokenConfig(tc.config)
			if diags.HasError() == tc.valid {
				t.Fatalf("valid = %v, diagnostics = %v", tc.valid, diags)
			}
		})
	}
}

func TestShouldProvisionWriteOnlyAgentToken(t *testing.T) {
	model := func(connectionType string, version types.Int64) environmentModel {
		return environmentModel{ConnectionType: types.StringValue(connectionType), AgentTokenWOVersion: version}
	}
	one, two := types.Int64Value(1), types.Int64Value(2)
	cases := map[string]struct {
		plan, prior environmentModel
		want        bool
	}{
		"create":            {model("agent", one), environmentModel{}, true},
		"same version":      {model("agent", one), model("agent", one), false},
		"new version":       {model("agent", two), model("agent", one), true},
		"after import":      {model("agent", one), model("agent", types.Int64Null()), true},
		"switched to agent": {model("agent", one), model("direct", one), true},
		"not used":          {model("agent", types.Int64Null()), model("agent", one), false},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			if got := shouldProvisionWriteOnlyAgentToken(tc.plan, tc.prior); got != tc.want {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}

// Moving from agent_token must drop the old token from both the request and the state.
func TestWriteOnlyAgentTokenLeavesNoTokenBehind(t *testing.T) {
	plan := environmentModel{
		Name:                types.StringValue("edge"),
		ConnectionType:      types.StringValue("agent"),
		AgentToken:          types.StringUnknown(),
		AgentTokenWOVersion: types.Int64Value(1),
	}
	prior := environmentModel{ConnectionType: types.StringValue("agent"), AgentToken: types.StringValue("old-token")}

	payload, err := buildEnvironmentPayload(plan, prior)
	if err != nil {
		t.Fatal(err)
	}
	if payload.HawserToken != nil {
		t.Fatal("hawserToken must not be sent with the environment")
	}

	returned := "token-from-api"
	out := modelFromEnvironmentResponse(plan, &environmentResponse{ID: 7, ConnectionType: "hawser-edge", HawserToken: &returned})
	if !out.AgentToken.IsNull() || !out.AgentTokenWO.IsNull() {
		t.Fatal("state must not hold a token")
	}
	if out.AgentTokenWOVersion.ValueInt64() != 1 {
		t.Fatal("state must keep the version")
	}
}

func TestApplyWriteOnlyAgentToken(t *testing.T) {
	ctx := context.Background()
	var schemaResp resource.SchemaResponse
	(&environmentResource{}).Schema(ctx, resource.SchemaRequest{}, &schemaResp)
	config := environmentTestConfig(ctx, t, schemaResp.Schema, map[string]tftypes.Value{
		"agent_token_wo": tftypes.NewValue(tftypes.String, "raw-token"),
	})

	current := environmentModel{ID: types.StringValue("7"), Name: types.StringValue("edge"), AgentTokenWOVersion: types.Int64Value(2)}
	plan := environmentModel{ConnectionType: types.StringValue("agent"), AgentTokenWOVersion: types.Int64Value(2)}
	prior := environmentModel{ConnectionType: types.StringValue("agent"), AgentTokenWOVersion: types.Int64Value(1)}

	for name, tc := range map[string]struct {
		status      int
		wantVersion int64
	}{
		"accepted": {http.StatusOK, 2},
		"refused":  {http.StatusForbidden, 1},
	} {
		t.Run(name, func(t *testing.T) {
			var sent hawserTokenPayload
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/api/hawser/tokens" {
					http.NotFound(w, r)
					return
				}
				_ = json.NewDecoder(r.Body).Decode(&sent)
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(`{"token":"raw-token","tokenId":1}`))
			}))
			defer server.Close()
			client, err := NewClient(server.URL, "", "Bearer test", "1", true)
			if err != nil {
				t.Fatal(err)
			}

			var diags diag.Diagnostics
			got := (&environmentResource{client: client}).applyWriteOnlyAgentToken(ctx, current, plan, prior, config, &diags)

			if sent.RawToken == nil || *sent.RawToken != "raw-token" || sent.EnvironmentID != 7 {
				t.Fatal("the configured token was not sent for environment 7")
			}
			if got.AgentTokenWOVersion.ValueInt64() != tc.wantVersion {
				t.Fatalf("version = %d, want %d", got.AgentTokenWOVersion.ValueInt64(), tc.wantVersion)
			}
			if diags.HasError() != (tc.status != http.StatusOK) {
				t.Fatalf("unexpected diagnostics: %v", diags)
			}
			if !got.AgentToken.IsNull() || !got.AgentTokenWO.IsNull() {
				t.Fatal("state must not hold a token")
			}
		})
	}
}

func environmentTestConfig(ctx context.Context, t *testing.T, s schema.Schema, set map[string]tftypes.Value) tfsdk.Config {
	t.Helper()
	object, ok := s.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatal("schema is not an object")
	}
	values := map[string]tftypes.Value{}
	for name, attributeType := range object.AttributeTypes {
		values[name] = tftypes.NewValue(attributeType, nil)
	}
	for name, value := range set {
		values[name] = value
	}
	return tfsdk.Config{Schema: s, Raw: tftypes.NewValue(object, values)}
}
