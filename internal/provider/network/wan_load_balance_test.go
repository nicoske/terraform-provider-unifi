package network

import (
	"context"
	"testing"

	"github.com/filipowm/go-unifi/unifi"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/stretchr/testify/assert"

	"github.com/filipowm/terraform-provider-unifi/internal/provider/base"
)

type createNetworkClient struct {
	unifi.Client
	req *unifi.Network
}

func (f *createNetworkClient) CreateNetwork(_ context.Context, _ string, n *unifi.Network) (*unifi.Network, error) {
	f.req = n
	created := *n
	created.ID = "net1"
	return &created, nil
}

func TestResourceNetworkCreate_wanLoadBalanceType(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ version, purpose, want string }{
		{"10.6.101", "wan", ""},
		{"11.1.65", "wan", "failover-only"},
		{"11.1.65", "vlan-only", ""},
	} {
		t.Run(tc.version+" "+tc.purpose, func(t *testing.T) {
			t.Parallel()
			fake := &createNetworkClient{}
			d := schema.TestResourceDataRaw(t, ResourceNetwork().Schema, map[string]any{"name": "test", "purpose": tc.purpose})
			diags := resourceNetworkCreate(context.Background(), d, &base.Client{Client: fake, Site: "default", Version: base.AsVersion(tc.version)})
			assert.False(t, diags.HasError(), "%v", diags)
			assert.Equal(t, tc.want, fake.req.WANLoadBalanceType)
		})
	}
}
