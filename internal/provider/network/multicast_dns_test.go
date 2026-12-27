package network

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/filipowm/go-unifi/unifi"
	"github.com/hashicorp/go-cty/cty"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/filipowm/terraform-provider-unifi/internal/provider/base"
)

// fakeSiteConfigClient serves the site network config and derives a network's
// multicast DNS flag from it.
type fakeSiteConfigClient struct {
	unifi.Client
	config map[string]any
	getErr error
	path   string
	puts   int
}

func (f *fakeSiteConfigClient) Get(_ context.Context, apiPath string, _, respBody any) error {
	f.path = apiPath
	if f.getErr != nil {
		return f.getErr
	}
	body, err := json.Marshal(f.config)
	if err != nil {
		return err
	}
	return json.Unmarshal(body, respBody)
}

func (f *fakeSiteConfigClient) Put(_ context.Context, _ string, reqBody, _ any) error {
	f.puts++
	body, err := json.Marshal(reqBody)
	if err != nil {
		return err
	}
	f.config = nil
	return json.Unmarshal(body, &f.config)
}

func (f *fakeSiteConfigClient) GetNetwork(_ context.Context, _, id string) (*unifi.Network, error) {
	ids, _ := f.config["mdns_enabled_for_network_ids"].([]any)
	n := &unifi.Network{ID: id}
	for _, v := range ids {
		n.MdnsEnabled = n.MdnsEnabled || v == id
	}
	return n, nil
}

func multicastDNSConfig(v cty.Value) cty.Value {
	return cty.ObjectVal(map[string]cty.Value{"multicast_dns": v})
}

func TestApplyMulticastDNS(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		mode    string
		ids     []any
		enable  bool
		wantFor string
		wantIDs []any
	}{
		"disable when enabled for all":       {mode: "all", ids: []any{"a", "b"}, wantFor: "some", wantIDs: []any{"b"}},
		"disable when enabled for some":      {mode: "some", ids: []any{"b", "a"}, wantFor: "some", wantIDs: []any{"b"}},
		"disable the last network":           {mode: "some", ids: []any{"a"}, wantFor: "none", wantIDs: []any{}},
		"enable when enabled for some":       {mode: "some", ids: []any{"b"}, enable: true, wantFor: "some", wantIDs: []any{"b", "a"}},
		"enable when enabled for no network": {mode: "none", ids: []any{}, enable: true, wantFor: "some", wantIDs: []any{"a"}},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			fake := &fakeSiteConfigClient{config: map[string]any{
				"mdns_enabled_for": tt.mode, "mdns_enabled_for_network_ids": tt.ids, "igmp_snooping_for": "none",
			}}
			resp := &unifi.Network{ID: "a", MdnsEnabled: !tt.enable}
			err := applyMulticastDNS(context.Background(), &base.Client{Client: fake}, "site1", multicastDNSConfig(cty.BoolVal(tt.enable)), resp)
			require.NoError(t, err)
			assert.Equal(t, "../v2/api/site/site1/global/config/network", fake.path)
			assert.Equal(t, map[string]any{
				"mdns_enabled_for": tt.wantFor, "mdns_enabled_for_network_ids": tt.wantIDs, "igmp_snooping_for": "none",
			}, fake.config)
			assert.Equal(t, tt.enable, resp.MdnsEnabled)
		})
	}
}

func TestApplyMulticastDNS_NotNeeded(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		raw     cty.Value
		current bool
	}{
		"omitted":         {raw: multicastDNSConfig(cty.NullVal(cty.Bool)), current: true},
		"already applied": {raw: multicastDNSConfig(cty.True), current: true},
		"no config":       {raw: cty.NullVal(cty.DynamicPseudoType)},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			fake := &fakeSiteConfigClient{}
			resp := &unifi.Network{ID: "a", MdnsEnabled: tt.current}
			require.NoError(t, applyMulticastDNS(context.Background(), &base.Client{Client: fake}, "site1", tt.raw, resp))
			assert.Empty(t, fake.path)
			assert.Equal(t, tt.current, resp.MdnsEnabled)
		})
	}
}

func TestApplyMulticastDNS_ControllerWithoutSiteConfig(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		getErr  error
		wantErr bool
	}{
		"html page":      {getErr: &json.SyntaxError{}},
		"not found":      {getErr: &unifi.ServerError{StatusCode: http.StatusNotFound}},
		"no mdns fields": {},
		"server error":   {getErr: &unifi.ServerError{StatusCode: http.StatusInternalServerError}, wantErr: true},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			fake := &fakeSiteConfigClient{getErr: tt.getErr, config: map[string]any{"igmp_snooping_for": "none"}}
			err := applyMulticastDNS(context.Background(), &base.Client{Client: fake}, "site1", multicastDNSConfig(cty.True), &unifi.Network{ID: "a"})
			assert.Equal(t, tt.wantErr, err != nil)
			assert.Zero(t, fake.puts)
		})
	}
}
