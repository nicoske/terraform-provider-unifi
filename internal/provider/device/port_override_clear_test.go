package device

import (
	"context"
	"testing"

	"github.com/filipowm/go-unifi/unifi"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/filipowm/terraform-provider-unifi/internal/provider/base"
)

type fakeNetworkLister struct {
	fakeDeviceAPI
}

func (f *fakeNetworkLister) ListNetwork(context.Context, string) ([]unifi.Network, error) {
	return []unifi.Network{{ID: "other"}, {ID: "lan", HiddenID: "LAN"}}, nil
}

func TestClearPortOverrides(t *testing.T) {
	t.Parallel()
	req := &unifi.Device{ID: "dev-1"}

	t.Run("already empty", func(t *testing.T) {
		t.Parallel()
		api := &fakeDeviceAPI{device: map[string]any{"_id": "dev-1"}}
		_, err := clearPortOverrides(context.Background(), &base.Client{Client: api}, "default", req, &unifi.Device{})
		require.NoError(t, err)
		assert.Empty(t, api.putPath)
	})

	t.Run("empty list ignored", func(t *testing.T) {
		t.Parallel()
		api := &fakeDeviceAPI{device: map[string]any{"_id": "dev-1", "port_overrides": []any{
			map[string]any{"port_idx": 2, "name": "x"}, map[string]any{"port_idx": 3, "name": "y"},
		}}}
		_, err := clearPortOverrides(context.Background(), &base.Client{Client: api}, "default", req, &unifi.Device{})
		require.NoError(t, err)
		assert.Equal(t, []any{map[string]any{"port_idx": float64(2)}}, api.putBody["port_overrides"])
	})
}

func TestHideDefaultPortOverrides(t *testing.T) {
	t.Parallel()
	d := schema.TestResourceDataRaw(t, ResourceDevice().Schema, deviceConfig(map[string]interface{}{"number": 1}))
	resp := &unifi.Device{PortOverrides: []unifi.DevicePortOverrides{
		{PortIDX: 1, Forward: "all", NATiveNetworkID: "lan"},
		{PortIDX: 2, Forward: "all", NATiveNetworkID: "lan"},
		{PortIDX: 3, Forward: "all", NATiveNetworkID: "other"},
		{PortIDX: 4, Forward: "native", NATiveNetworkID: "lan"},
		{PortIDX: 5, Forward: "all", NATiveNetworkID: "lan", Name: "uplink"},
		{PortIDX: 6},
	}}
	require.NoError(t, hideDefaultPortOverrides(context.Background(), &base.Client{Client: &fakeNetworkLister{}}, "default", resp, d))

	ports := make([]int, 0, len(resp.PortOverrides))
	for _, po := range resp.PortOverrides {
		ports = append(ports, po.PortIDX)
	}
	assert.Equal(t, []int{1, 3, 4, 5}, ports)
}
