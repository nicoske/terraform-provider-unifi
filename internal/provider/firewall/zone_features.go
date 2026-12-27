package firewall

import (
	"github.com/filipowm/go-unifi/unifi/features"

	"github.com/filipowm/terraform-provider-unifi/internal/provider/base"
)

// zoneFirewallFeatures lists the features the zone resources need. Network 11
// has no migration feature.
func zoneFirewallFeatures(c *base.Client) []string {
	if c.Version != nil && c.Version.GreaterThanOrEqual(base.AsVersion("11.0.0")) {
		return []string{features.ZoneBasedFirewall}
	}
	return []string{features.ZoneBasedFirewall, features.ZoneBasedFirewallMigration}
}
