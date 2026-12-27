package settings

import (
	"context"

	"github.com/filipowm/go-unifi/unifi"

	"github.com/filipowm/terraform-provider-unifi/internal/provider/base"
)

// usgGeoSection replaces the geo_ip_filtering_* fields of the usg section,
// which recent controllers accept but ignore.
type usgGeoSection struct {
	IPFiltering usgGeoIPFiltering `json:"ip_filtering"`
}

type usgGeoIPFiltering struct {
	Enabled          bool   `json:"enabled"`
	Action           string `json:"action,omitempty"`
	Countries        string `json:"countries"`
	TrafficDirection string `json:"traffic_direction,omitempty"`
}

func getSettingUsg(ctx context.Context, client *base.Client, site string) (*unifi.SettingUsg, error) {
	usg, err := client.GetSettingUsg(ctx, site)
	if err != nil {
		return nil, err
	}
	var geo usgGeoSection
	found, err := readSection(ctx, client, site, sectionUsgGeo, &geo)
	if err != nil {
		return nil, err
	}
	if found {
		usg.GeoIPFilteringEnabled = geo.IPFiltering.Enabled
		usg.GeoIPFilteringBlock = geo.IPFiltering.Action
		usg.GeoIPFilteringCountries = geo.IPFiltering.Countries
		usg.GeoIPFilteringTrafficDirection = geo.IPFiltering.TrafficDirection
	}
	return usg, nil
}

func updateSettingUsg(ctx context.Context, client *base.Client, site string, body *unifi.SettingUsg) (*unifi.SettingUsg, error) {
	usg, err := client.UpdateSettingUsg(ctx, site, body)
	if err != nil {
		return nil, err
	}
	var current usgGeoSection
	found, err := readSection(ctx, client, site, sectionUsgGeo, &current)
	if err != nil || !found {
		return usg, err
	}
	desired := usgGeoSection{IPFiltering: usgGeoIPFiltering{
		Enabled:          body.GeoIPFilteringEnabled,
		Action:           body.GeoIPFilteringBlock,
		Countries:        body.GeoIPFilteringCountries,
		TrafficDirection: body.GeoIPFilteringTrafficDirection,
	}}
	if current == desired || (!current.IPFiltering.Enabled && !desired.IPFiltering.Enabled) {
		return usg, nil
	}
	return usg, writeSection(ctx, client, site, sectionUsgGeo, desired)
}
