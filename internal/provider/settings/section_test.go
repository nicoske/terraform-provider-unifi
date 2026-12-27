package settings

import (
	"context"
	"encoding/json"
	"path"
	"testing"

	"github.com/filipowm/go-unifi/unifi"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/filipowm/terraform-provider-unifi/internal/provider/base"
)

// fakeSections serves raw settings sections and records the ones written.
type fakeSections struct {
	unifi.Client
	sections []string
	written  map[string]string
}

func (f *fakeSections) Get(_ context.Context, _ string, _, respBody any) error {
	data := make([]json.RawMessage, 0, len(f.sections))
	for _, s := range f.sections {
		data = append(data, json.RawMessage(s))
	}
	body, err := json.Marshal(map[string]any{"data": data})
	if err != nil {
		return err
	}
	return json.Unmarshal(body, respBody)
}

func (f *fakeSections) Put(_ context.Context, apiPath string, reqBody, _ any) error {
	body, err := json.Marshal(reqBody)
	if err != nil {
		return err
	}
	if f.written == nil {
		f.written = map[string]string{}
	}
	f.written[path.Base(apiPath)] = string(body)
	return nil
}

func (f *fakeSections) GetSettingUsg(context.Context, string) (*unifi.SettingUsg, error) {
	return &unifi.SettingUsg{GeoIPFilteringEnabled: true, GeoIPFilteringCountries: "FR"}, nil
}

func (f *fakeSections) UpdateSettingUsg(_ context.Context, _ string, s *unifi.SettingUsg) (*unifi.SettingUsg, error) {
	return s, nil
}

func (f *fakeSections) GetSettingIps(context.Context, string) (*unifi.SettingIps, error) {
	return &unifi.SettingIps{Suppression: unifi.SettingIpsSuppression{Whitelist: []unifi.SettingIpsWhitelist{{Value: "192.0.2.1"}}}}, nil
}

func (f *fakeSections) UpdateSettingIps(_ context.Context, _ string, s *unifi.SettingIps) (*unifi.SettingIps, error) {
	return s, nil
}

func TestGetSettingUsg_GeoIPFiltering(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		sections []string
		want     unifi.SettingUsg
	}{
		"without section": {
			sections: []string{`{"key":"usg"}`},
			want:     unifi.SettingUsg{GeoIPFilteringEnabled: true, GeoIPFilteringCountries: "FR"},
		},
		"with section": {
			sections: []string{`{"key":"usg"}`, `{"key":"usg_geo","ip_filtering":{"enabled":true,"action":"allow","countries":"US,CA","traffic_direction":"ingress"}}`},
			want:     unifi.SettingUsg{GeoIPFilteringEnabled: true, GeoIPFilteringBlock: "allow", GeoIPFilteringCountries: "US,CA", GeoIPFilteringTrafficDirection: "ingress"},
		},
		"with disabled section": {
			sections: []string{`{"key":"usg_geo","ip_filtering":{"enabled":false}}`},
			want:     unifi.SettingUsg{},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			got, err := getSettingUsg(context.Background(), &base.Client{Client: &fakeSections{sections: tt.sections}}, "default")
			require.NoError(t, err)
			assert.Equal(t, tt.want, *got)
		})
	}
}

func TestUpdateSettingUsg_GeoIPFiltering(t *testing.T) {
	t.Parallel()
	enabled := unifi.SettingUsg{GeoIPFilteringEnabled: true, GeoIPFilteringBlock: "block", GeoIPFilteringCountries: "RU,CN", GeoIPFilteringTrafficDirection: "both"}
	tests := map[string]struct {
		section string
		body    unifi.SettingUsg
		want    string
	}{
		"without section": {section: `{"key":"usg"}`, body: enabled},
		"enable": {
			section: `{"key":"usg_geo","ip_filtering":{"enabled":false}}`, body: enabled,
			want: `{"ip_filtering":{"enabled":true,"action":"block","countries":"RU,CN","traffic_direction":"both"}}`,
		},
		"unchanged": {
			section: `{"key":"usg_geo","ip_filtering":{"enabled":true,"action":"block","countries":"RU,CN","traffic_direction":"both"}}`, body: enabled,
		},
		"disable": {
			section: `{"key":"usg_geo","ip_filtering":{"enabled":true,"action":"block","countries":"RU"}}`,
			want:    `{"ip_filtering":{"enabled":false,"countries":""}}`,
		},
		"already disabled": {section: `{"key":"usg_geo","ip_filtering":{"enabled":false}}`},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			client := &fakeSections{sections: []string{tt.section}}
			_, err := updateSettingUsg(context.Background(), &base.Client{Client: client}, "default", &tt.body)
			require.NoError(t, err)
			if tt.want == "" {
				assert.Empty(t, client.written)
				return
			}
			assert.JSONEq(t, tt.want, client.written[sectionUsgGeo])
		})
	}
}

func TestSettingIps_Suppression(t *testing.T) {
	t.Parallel()
	const section = `{"key":"ips_suppression","alerts":[{"id":1,"gid":1,"category":"emerging-dos","signature":"s","type":"all"}],"whitelist":[]}`

	t.Run("reads the section", func(t *testing.T) {
		t.Parallel()
		got, err := getSettingIps(context.Background(), &base.Client{Client: &fakeSections{sections: []string{section}}}, "default")
		require.NoError(t, err)
		require.Len(t, got.Suppression.Alerts, 1)
		assert.Equal(t, "emerging-dos", got.Suppression.Alerts[0].Category)
		assert.Empty(t, got.Suppression.Whitelist)
	})

	t.Run("reads the ips field without section", func(t *testing.T) {
		t.Parallel()
		got, err := getSettingIps(context.Background(), &base.Client{Client: &fakeSections{}}, "default")
		require.NoError(t, err)
		assert.Len(t, got.Suppression.Whitelist, 1)
	})

	configured := &unifi.SettingIps{Suppression: unifi.SettingIpsSuppression{
		Alerts:    []unifi.SettingIpsAlerts{},
		Whitelist: []unifi.SettingIpsWhitelist{{Direction: "src", Mode: "ip", Value: "192.0.2.1"}},
	}}

	t.Run("writes the section", func(t *testing.T) {
		t.Parallel()
		client := &fakeSections{sections: []string{section}}
		_, err := updateSettingIps(context.Background(), &base.Client{Client: client}, "default", configured)
		require.NoError(t, err)
		assert.JSONEq(t, `{"alerts":[],"whitelist":[{"direction":"src","mode":"ip","value":"192.0.2.1"}]}`, client.written[sectionIpsSuppression])
	})

	t.Run("writes nothing without section", func(t *testing.T) {
		t.Parallel()
		client := &fakeSections{}
		_, err := updateSettingIps(context.Background(), &base.Client{Client: client}, "default", configured)
		require.NoError(t, err)
		assert.Empty(t, client.written)
	})

	t.Run("keeps the section when unconfigured", func(t *testing.T) {
		t.Parallel()
		body, diags := (&ipsModel{Suppression: types.ObjectUnknown((&SuppressionModel{}).AttributeTypes())}).AsUnifiModel(context.Background())
		require.False(t, diags.HasError())
		ips, ok := body.(*unifi.SettingIps)
		require.True(t, ok)
		client := &fakeSections{sections: []string{section}}
		_, err := updateSettingIps(context.Background(), &base.Client{Client: client}, "default", ips)
		require.NoError(t, err)
		assert.Empty(t, client.written)
	})
}
