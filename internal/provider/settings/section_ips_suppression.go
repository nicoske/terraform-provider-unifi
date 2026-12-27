package settings

import (
	"context"

	"github.com/filipowm/go-unifi/unifi"

	"github.com/filipowm/terraform-provider-unifi/internal/provider/base"
)

// ipsSuppressionSection replaces the suppression field of the ips section,
// which recent controllers accept but ignore.
type ipsSuppressionSection struct {
	Alerts    []unifi.SettingIpsAlerts    `json:"alerts"`
	Whitelist []unifi.SettingIpsWhitelist `json:"whitelist"`
}

func getSettingIps(ctx context.Context, client *base.Client, site string) (*unifi.SettingIps, error) {
	ips, err := client.GetSettingIps(ctx, site)
	if err != nil {
		return nil, err
	}
	var section ipsSuppressionSection
	found, err := readSection(ctx, client, site, sectionIpsSuppression, &section)
	if err != nil {
		return nil, err
	}
	if found {
		ips.Suppression = unifi.SettingIpsSuppression{Alerts: section.Alerts, Whitelist: section.Whitelist}
	}
	return ips, nil
}

func updateSettingIps(ctx context.Context, client *base.Client, site string, body *unifi.SettingIps) (*unifi.SettingIps, error) {
	ips, err := client.UpdateSettingIps(ctx, site, body)
	if err != nil {
		return nil, err
	}
	// Both lists are nil when suppression is not managed.
	if body.Suppression.Alerts == nil && body.Suppression.Whitelist == nil {
		return ips, nil
	}
	found, err := readSection(ctx, client, site, sectionIpsSuppression, &ipsSuppressionSection{})
	if err != nil || !found {
		return ips, err
	}
	return ips, writeSection(ctx, client, site, sectionIpsSuppression, ipsSuppressionSection{
		Alerts:    body.Suppression.Alerts,
		Whitelist: body.Suppression.Whitelist,
	})
}
