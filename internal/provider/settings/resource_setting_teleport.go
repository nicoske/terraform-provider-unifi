package settings

import (
	"context"
	"fmt"

	ut "github.com/filipowm/terraform-provider-unifi/internal/provider/types"

	"github.com/filipowm/go-unifi/unifi"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/filipowm/terraform-provider-unifi/internal/provider/base"
	"github.com/filipowm/terraform-provider-unifi/internal/provider/validators"
)

type teleportModel struct {
	base.Model
	Enabled types.Bool   `tfsdk:"enabled"`
	Subnet  types.String `tfsdk:"subnet"`
}

func (d *teleportModel) AsUnifiModel(_ context.Context) (interface{}, diag.Diagnostics) {
	diags := diag.Diagnostics{}

	model := &unifi.SettingTeleport{
		ID:         d.ID.ValueString(),
		Enabled:    d.Enabled.ValueBool(),
		SubnetCidr: d.Subnet.ValueString(),
	}

	return model, diags
}

// teleportRequestBody returns the request body for a teleport write. An empty
// subnet is left out of the request, so the controller keeps its value: once
// subnet_cidr is stored empty, the controller's network validation fails on it
// (SubnetUtils "Could not parse []") and every corporate network creation
// answers HTTP 500, permanently on controllers 7.2 and 7.3.
func teleportRequestBody(s *unifi.SettingTeleport) interface{} {
	if s.SubnetCidr != "" {
		return s
	}
	body := map[string]interface{}{
		"key":     unifi.SettingTeleportKey,
		"enabled": s.Enabled,
	}
	if s.ID != "" {
		body["_id"] = s.ID
	}
	return body
}

func updateTeleport(ctx context.Context, client *base.Client, site string, s *unifi.SettingTeleport) (interface{}, error) {
	body := teleportRequestBody(s)
	if setting, ok := body.(*unifi.SettingTeleport); ok {
		return client.UpdateSettingTeleport(ctx, site, setting)
	}
	var resp struct {
		Data []unifi.SettingTeleport `json:"data"`
	}
	if err := client.Put(ctx, fmt.Sprintf("s/%s/set/setting/%s", site, unifi.SettingTeleportKey), body, &resp); err != nil {
		return nil, err
	}
	if len(resp.Data) == 0 {
		return nil, unifi.ErrNotFound
	}
	return &resp.Data[0], nil
}

func (d *teleportModel) Merge(_ context.Context, other interface{}) diag.Diagnostics {
	diags := diag.Diagnostics{}

	model, ok := other.(*unifi.SettingTeleport)
	if !ok {
		diags.AddError("Cannot merge", "Cannot merge type that is not *unifi.SettingTeleport")
		return diags
	}

	d.ID = types.StringValue(model.ID)
	d.Enabled = types.BoolValue(model.Enabled)
	d.Subnet = types.StringValue(model.SubnetCidr)

	return diags
}

var (
	_ base.ResourceModel               = &teleportModel{}
	_ resource.Resource                = &teleportResource{}
	_ resource.ResourceWithConfigure   = &teleportResource{}
	_ resource.ResourceWithImportState = &teleportResource{}
	_ resource.ResourceWithModifyPlan  = &teleportResource{}
)

type teleportResource struct {
	*base.GenericResource[*teleportModel]
}

func (r *teleportResource) ModifyPlan(_ context.Context, _ resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	resp.Diagnostics.Append(r.RequireMinVersion("7.2")...)
}

func (r *teleportResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages Teleport settings for a UniFi site. Teleport is a secure remote access technology that allows authorized users to connect to UniFi devices from anywhere.",
		Attributes: map[string]schema.Attribute{
			"id":   ut.ID(),
			"site": ut.SiteAttribute(),
			"enabled": schema.BoolAttribute{
				MarkdownDescription: "Whether Teleport is enabled.",
				Required:            true,
			},
			"subnet": schema.StringAttribute{
				MarkdownDescription: "The subnet CIDR for Teleport (e.g., `192.168.1.0/24`). When unset, the controller keeps its current value. " +
					"An empty value is not accepted: the controller then fails every network creation.",
				Optional: true,
				Computed: true,
				Validators: []validator.String{
					validators.CIDR(),
				},
			},
		},
	}
}

func NewTeleportResource() resource.Resource {
	r := &teleportResource{}
	r.GenericResource = NewSettingResource(
		"unifi_setting_teleport",
		func() *teleportModel { return &teleportModel{} },
		func(ctx context.Context, client *base.Client, site string) (interface{}, error) {
			return client.GetSettingTeleport(ctx, site)
		},
		func(ctx context.Context, client *base.Client, site string, body interface{}) (interface{}, error) {
			b, _ := body.(*unifi.SettingTeleport)
			return updateTeleport(ctx, client, site, b)
		},
	)
	return r
}
