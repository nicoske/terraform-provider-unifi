package settings

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPlanTimeouts(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	schemaResp := &resource.SchemaResponse{}
	(&usgResource{}).Schema(ctx, resource.SchemaRequest{}, schemaResp)
	s := schemaResp.Schema
	null := tftypes.NewValue(s.Type().TerraformType(ctx), nil)
	preference := path.Root("timeout_setting_preference")
	udp := path.Root("udp_stream_timeout")
	established := path.Root("tcp_timeouts").AtName("established_timeout")

	build := func(t *testing.T, values map[string]any) tftypes.Value {
		t.Helper()
		st := tfsdk.State{Schema: s, Raw: null}
		require.False(t, st.SetAttribute(ctx, path.Root("site"), "default").HasError())
		for _, p := range []path.Path{preference, udp, established} {
			if v, ok := values[p.String()]; ok {
				require.False(t, st.SetAttribute(ctx, p, v).HasError())
			}
		}
		return st.Raw
	}

	tests := map[string]struct {
		config         map[string]any
		state          map[string]any
		wantErr        string
		wantPreference types.String
		wantUDP        types.Int64
	}{
		"custom timeout without preference": {
			config:         map[string]any{udp.String(): 120},
			wantPreference: types.StringValue("manual"), wantUDP: types.Int64Value(120),
		},
		"custom nested timeout without preference": {
			config:         map[string]any{established.String(): 3600},
			wantPreference: types.StringValue("manual"), wantUDP: types.Int64Null(),
		},
		"automatic value without preference": {
			config:         map[string]any{udp.String(): 180},
			wantPreference: types.StringNull(), wantUDP: types.Int64Value(180),
		},
		"no timeout": {
			config:         map[string]any{},
			wantPreference: types.StringNull(), wantUDP: types.Int64Null(),
		},
		"custom timeout with manual": {
			config:         map[string]any{preference.String(): "manual", udp.String(): 120},
			wantPreference: types.StringValue("manual"), wantUDP: types.Int64Value(120),
		},
		"custom timeout with auto": {
			config:  map[string]any{preference.String(): "auto", udp.String(): 120},
			wantErr: "always uses 180 for udp_stream_timeout",
		},
		"custom nested timeout with auto": {
			config:  map[string]any{preference.String(): "auto", established.String(): 3600},
			wantErr: "always uses 7440 for tcp_timeouts.established_timeout",
		},
		"automatic value with auto": {
			config:         map[string]any{preference.String(): "auto", udp.String(): 180},
			wantPreference: types.StringValue("auto"), wantUDP: types.Int64Value(180),
		},
		"back from manual to auto": {
			config:         map[string]any{preference.String(): "auto"},
			state:          map[string]any{preference.String(): "manual", udp.String(): 120},
			wantPreference: types.StringValue("auto"), wantUDP: types.Int64Value(180),
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			config := build(t, tt.config)
			state := tfsdk.State{Schema: s, Raw: null}
			if tt.state != nil {
				state.Raw = build(t, tt.state)
			}
			plan := tfsdk.Plan{Schema: s, Raw: config}
			diags := planTimeouts(ctx, tfsdk.Config{Schema: s, Raw: config}, state, &plan)
			if tt.wantErr != "" {
				require.Len(t, diags.Errors(), 1)
				assert.Contains(t, diags.Errors()[0].Detail(), tt.wantErr)
				return
			}
			require.False(t, diags.HasError(), "%v", diags)
			var gotPreference types.String
			var gotUDP types.Int64
			require.False(t, plan.GetAttribute(ctx, preference, &gotPreference).HasError())
			require.False(t, plan.GetAttribute(ctx, udp, &gotUDP).HasError())
			assert.Equal(t, tt.wantPreference, gotPreference)
			assert.Equal(t, tt.wantUDP, gotUDP)
		})
	}
}
