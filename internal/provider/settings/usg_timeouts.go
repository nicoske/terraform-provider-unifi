package settings

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const (
	timeoutsAuto   = "auto"
	timeoutsManual = "manual"
)

type usgTimeout struct {
	path      path.Path
	automatic int64
}

// usgTimeouts lists the values the controller applies in "auto" mode.
var usgTimeouts = []usgTimeout{
	{path.Root("icmp_timeout"), 30},
	{path.Root("other_timeout"), 600},
	{path.Root("udp_other_timeout"), 30},
	{path.Root("udp_stream_timeout"), 180},
	{path.Root("tcp_timeouts").AtName("close_timeout"), 10},
	{path.Root("tcp_timeouts").AtName("close_wait_timeout"), 60},
	{path.Root("tcp_timeouts").AtName("established_timeout"), 7440},
	{path.Root("tcp_timeouts").AtName("fin_wait_timeout"), 120},
	{path.Root("tcp_timeouts").AtName("last_ack_timeout"), 30},
	{path.Root("tcp_timeouts").AtName("syn_recv_timeout"), 60},
	{path.Root("tcp_timeouts").AtName("syn_sent_timeout"), 120},
	{path.Root("tcp_timeouts").AtName("time_wait_timeout"), 120},
}

// planTimeouts plans "manual" when a custom timeout is configured without a
// preference, and rejects a custom timeout configured with "auto".
func planTimeouts(ctx context.Context, config tfsdk.Config, state tfsdk.State, plan *tfsdk.Plan) diag.Diagnostics {
	if plan.Raw.IsNull() {
		return nil
	}
	preferencePath := path.Root("timeout_setting_preference")
	var preference types.String
	diags := config.GetAttribute(ctx, preferencePath, &preference)
	if diags.HasError() || preference.IsUnknown() || preference.ValueString() == timeoutsManual {
		return diags
	}

	custom := false
	for _, timeout := range usgTimeouts {
		var value types.Int64
		diags.Append(config.GetAttribute(ctx, timeout.path, &value)...)
		if value.IsNull() || value.ValueInt64() == timeout.automatic {
			continue
		}
		custom = true
		if preference.ValueString() == timeoutsAuto && !value.IsUnknown() {
			diags.AddAttributeError(timeout.path, "Timeout ignored by the controller", fmt.Sprintf(
				"This controller always uses %d for %s while timeout_setting_preference is \"auto\". Set timeout_setting_preference to \"manual\", or remove %s.",
				timeout.automatic, timeout.path, timeout.path))
		}
	}
	if diags.HasError() {
		return diags
	}
	if preference.IsNull() {
		if custom {
			diags.Append(plan.SetAttribute(ctx, preferencePath, timeoutsManual)...)
		}
		return diags
	}
	return append(diags, planAutomaticTimeouts(ctx, state, plan)...)
}

// planAutomaticTimeouts plans the values the controller resets when leaving "manual".
func planAutomaticTimeouts(ctx context.Context, state tfsdk.State, plan *tfsdk.Plan) diag.Diagnostics {
	if state.Raw.IsNull() {
		return nil
	}
	var prior types.String
	diags := state.GetAttribute(ctx, path.Root("timeout_setting_preference"), &prior)
	if diags.HasError() || prior.ValueString() != timeoutsManual {
		return diags
	}
	for _, timeout := range usgTimeouts {
		diags.Append(plan.SetAttribute(ctx, timeout.path, timeout.automatic)...)
	}
	return diags
}
