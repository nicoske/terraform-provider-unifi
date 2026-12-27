package firewall

import (
	"context"
	"testing"

	"github.com/filipowm/go-unifi/unifi"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/filipowm/terraform-provider-unifi/internal/provider/base"
)

type fakeFirewallRuleClient struct {
	unifi.Client
	id string
}

func (f fakeFirewallRuleClient) CreateFirewallRule(_ context.Context, _ string, r *unifi.FirewallRule) (*unifi.FirewallRule, error) {
	created := *r
	created.ID = f.id
	return &created, nil
}

func TestFirewallRuleCreate(t *testing.T) {
	t.Parallel()
	create := func(t *testing.T, id string) (*schema.ResourceData, string) {
		t.Helper()
		d := schema.TestResourceDataRaw(t, ResourceFirewallRule().Schema, map[string]any{
			"name": "test", "action": "accept", "ruleset": "LAN_IN", "rule_index": 2010, "protocol": "all",
		})
		diags := resourceFirewallRuleCreate(context.Background(), d, &base.Client{Client: fakeFirewallRuleClient{id: id}, Site: "default"})
		if !diags.HasError() {
			return d, ""
		}
		return d, diags[0].Summary
	}

	t.Run("stored", func(t *testing.T) {
		t.Parallel()
		d, err := create(t, "rule-id")
		require.Empty(t, err)
		assert.Equal(t, "rule-id", d.Id())
	})

	t.Run("not stored", func(t *testing.T) {
		t.Parallel()
		d, err := create(t, "")
		assert.Contains(t, err, "unifi_firewall_zone_policy")
		assert.Empty(t, d.Id())
	})
}
