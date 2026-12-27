package firewall

import (
	"testing"

	"github.com/filipowm/go-unifi/unifi/features"
	"github.com/stretchr/testify/assert"

	"github.com/filipowm/terraform-provider-unifi/internal/provider/base"
)

func TestZoneFirewallFeatures(t *testing.T) {
	t.Parallel()
	both := []string{features.ZoneBasedFirewall, features.ZoneBasedFirewallMigration}
	assert.Equal(t, both, zoneFirewallFeatures(&base.Client{}))
	assert.Equal(t, both, zoneFirewallFeatures(&base.Client{Version: base.AsVersion("10.6.101")}))
	assert.Equal(t, []string{features.ZoneBasedFirewall}, zoneFirewallFeatures(&base.Client{Version: base.AsVersion("11.1.65")}))
}
