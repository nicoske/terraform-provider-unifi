package settings

import (
	"context"
	"testing"

	"github.com/filipowm/go-unifi/unifi"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTeleportRequestBody(t *testing.T) {
	t.Parallel()

	t.Run("subnet is sent", func(t *testing.T) {
		t.Parallel()
		s := &unifi.SettingTeleport{ID: "id", Enabled: true, SubnetCidr: "192.168.100.0/24"}
		assert.Same(t, s, teleportRequestBody(s))
	})

	t.Run("empty subnet is left out", func(t *testing.T) {
		t.Parallel()
		s := &unifi.SettingTeleport{ID: "id", Enabled: true}
		assert.Equal(t, map[string]interface{}{"key": "teleport", "enabled": true, "_id": "id"}, teleportRequestBody(s))
	})

	t.Run("empty subnet without id", func(t *testing.T) {
		t.Parallel()
		s := &unifi.SettingTeleport{Enabled: false}
		assert.Equal(t, map[string]interface{}{"key": "teleport", "enabled": false}, teleportRequestBody(s))
	})
}

func TestTeleportSubnetRejectsEmpty(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	resp := &resource.SchemaResponse{}
	NewTeleportResource().Schema(ctx, resource.SchemaRequest{}, resp)
	attr, ok := resp.Schema.Attributes["subnet"].(schema.StringAttribute)
	require.True(t, ok)
	require.NotEmpty(t, attr.Validators)

	res := &validator.StringResponse{}
	for _, v := range attr.Validators {
		v.ValidateString(ctx, validator.StringRequest{Path: path.Root("subnet"), ConfigValue: types.StringValue("")}, res)
	}
	assert.True(t, res.Diagnostics.HasError())
}
