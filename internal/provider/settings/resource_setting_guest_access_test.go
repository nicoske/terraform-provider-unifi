package settings

import (
	"context"
	"testing"

	"github.com/filipowm/go-unifi/unifi"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/filipowm/terraform-provider-unifi/internal/provider/base"
)

func guestAccessWithPortal(t *testing.T, pc portalCustomizationModel) *unifi.SettingGuestAccess {
	t.Helper()
	ctx := context.Background()
	pc.Languages = types.ListValueMust(types.StringType, []attr.Value{types.StringValue("en")})
	portal, diags := types.ObjectValueFrom(ctx, (&portalCustomizationModel{}).AttributeTypes(), pc)
	require.False(t, diags.HasError(), diags)

	model := guestAccessModel{PortalCustomization: portal}
	out, diags := model.AsUnifiModel(ctx)
	require.False(t, diags.HasError(), diags)
	ga, ok := out.(*unifi.SettingGuestAccess)
	require.True(t, ok)
	return ga
}

func TestGuestAccessModel_AsUnifiModel_LogoEnabled(t *testing.T) {
	t.Parallel()

	withLogo := guestAccessWithPortal(t, portalCustomizationModel{LogoFileID: types.StringValue("logo-file-id")})
	assert.True(t, withLogo.PortalCustomizedLogoEnabled)
	assert.Equal(t, "logo-file-id", withLogo.PortalCustomizedLogoFilename)

	withoutLogo := guestAccessWithPortal(t, portalCustomizationModel{LogoFileID: types.StringValue("")})
	assert.False(t, withoutLogo.PortalCustomizedLogoEnabled)
}

func TestGuestAccessModel_AsUnifiModel_BgImageEnabled(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name    string
		bgType  string
		fileID  string
		enabled bool
	}{
		{"image with a file", "image", "bg-file-id", true},
		{"image without a file", "image", "", false},
		{"color with a file", "color", "bg-file-id", false},
		{"gallery with a file", "gallery", "bg-file-id", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			got := guestAccessWithPortal(t, portalCustomizationModel{
				BgType:        types.StringValue(c.bgType),
				BgImageFileID: types.StringValue(c.fileID),
			})
			assert.Equal(t, c.enabled, got.PortalCustomizedBgImageEnabled)
		})
	}
}

func portalAfterMerge(t *testing.T, api *unifi.SettingGuestAccess) portalCustomizationModel {
	t.Helper()
	ctx := context.Background()
	api.PortalCustomizedLanguages = []string{"en"}
	var model guestAccessModel
	diags := model.Merge(ctx, api)
	require.False(t, diags.HasError(), diags)

	var pc portalCustomizationModel
	diags = model.PortalCustomization.As(ctx, &pc, basetypes.ObjectAsOptions{})
	require.False(t, diags.HasError(), diags)
	return pc
}

func TestGuestAccessModel_Merge_LogoFileIDFollowsFlag(t *testing.T) {
	t.Parallel()

	shown := portalAfterMerge(t, &unifi.SettingGuestAccess{
		PortalCustomizedLogoFilename: "logo-file-id",
		PortalCustomizedLogoEnabled:  true,
	})
	assert.Equal(t, "logo-file-id", shown.LogoFileID.ValueString())

	// Left off by older provider versions or outside Terraform: reads back as no logo, so a configured
	// logo_file_id plans an update that turns it on.
	hidden := portalAfterMerge(t, &unifi.SettingGuestAccess{
		PortalCustomizedLogoFilename: "logo-file-id",
		PortalCustomizedLogoEnabled:  false,
	})
	assert.Equal(t, "", hidden.LogoFileID.ValueString())
}

func TestGuestAccessModel_Merge_BgImageFileIDFollowsFlag(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name    string
		bgType  string
		enabled bool
		want    string
	}{
		{"image shown", "image", true, "bg-file-id"},
		{"image not shown", "image", false, ""},
		{"color keeps its file", "color", false, "bg-file-id"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			got := portalAfterMerge(t, &unifi.SettingGuestAccess{
				PortalCustomizedBgType:          c.bgType,
				PortalCustomizedBgImageFilename: "bg-file-id",
				PortalCustomizedBgImageEnabled:  c.enabled,
			})
			assert.Equal(t, c.want, got.BgImageFileID.ValueString())
		})
	}
}

func TestGuestAccessModifyPlan_RemovedSettings(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	schemaResp := &resource.SchemaResponse{}
	(&guestAccessResource{}).Schema(ctx, resource.SchemaRequest{}, schemaResp)
	s := schemaResp.Schema

	tests := map[string]struct {
		version   string
		attribute string
		value     string
		wantErr   string
	}{
		"template_engine before its removal": {version: "10.1.89", attribute: "template_engine", value: "angular"},
		"template_engine after its removal":  {version: "10.3.58", attribute: "template_engine", value: "angular", wantErr: "template_engine is not supported"},
		"facebook_wifi before its removal":   {version: "10.3.58", attribute: "auth", value: "facebook_wifi"},
		"facebook_wifi after its removal":    {version: "10.4.57", attribute: "auth", value: "facebook_wifi", wantErr: "auth \"facebook_wifi\" is not supported"},
		"another auth":                       {version: "11.1.65", attribute: "auth", value: "hotspot"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := &guestAccessResource{GenericResource: &base.GenericResource[*guestAccessModel]{}}
			r.SetVersionValidator(base.NewControllerVersionValidator(&base.Client{Version: base.AsVersion(tt.version)}))
			st := tfsdk.State{Schema: s, Raw: tftypes.NewValue(s.Type().TerraformType(ctx), nil)}
			require.False(t, st.SetAttribute(ctx, path.Root(tt.attribute), tt.value).HasError())

			resp := &resource.ModifyPlanResponse{}
			r.ModifyPlan(ctx, resource.ModifyPlanRequest{Config: tfsdk.Config{Schema: s, Raw: st.Raw}}, resp)
			if tt.wantErr == "" {
				require.False(t, resp.Diagnostics.HasError(), "%v", resp.Diagnostics)
				return
			}
			require.Len(t, resp.Diagnostics.Errors(), 1)
			assert.Contains(t, resp.Diagnostics.Errors()[0].Detail(), tt.wantErr)
		})
	}
}
