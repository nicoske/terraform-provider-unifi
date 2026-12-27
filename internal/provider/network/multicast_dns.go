package network

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"sync"

	"github.com/filipowm/go-unifi/unifi"
	"github.com/hashicorp/go-cty/cty"

	"github.com/filipowm/terraform-provider-unifi/internal/provider/base"
	"github.com/filipowm/terraform-provider-unifi/internal/provider/utils"
)

const (
	multicastDNSNone = "none"
	multicastDNSSome = "some"
	multicastDNSAll  = "all"
)

// siteNetworkConfigLock keeps network creation out of a read-modify-write of
// the site network config, which would leave the created network out.
var siteNetworkConfigLock sync.RWMutex

func createNetwork(ctx context.Context, c *base.Client, site string, n *unifi.Network) (*unifi.Network, error) {
	siteNetworkConfigLock.RLock()
	defer siteNetworkConfigLock.RUnlock()
	return c.CreateNetwork(ctx, site, n)
}

// applyMulticastDNS enables or disables multicast DNS in the site network
// config when the controller did not take it from the network itself.
func applyMulticastDNS(ctx context.Context, c *base.Client, site string, raw cty.Value, resp *unifi.Network) error {
	enabled, configured := configuredMulticastDNS(raw)
	if !configured || resp.MdnsEnabled == enabled {
		return nil
	}

	siteNetworkConfigLock.Lock()
	defer siteNetworkConfigLock.Unlock()

	// The client resolves relative paths from the v1 API root.
	endpoint := fmt.Sprintf("../v2/api/site/%s/global/config/network", site)
	config := map[string]json.RawMessage{}
	if err := c.Get(ctx, endpoint, nil, &config); err != nil {
		if isMissingEndpoint(err) {
			return nil
		}
		return fmt.Errorf("reading the site network config: %w", err)
	}
	if _, ok := config["mdns_enabled_for"]; !ok {
		return nil
	}
	if err := setMulticastDNS(config, resp.ID, enabled); err != nil {
		return err
	}
	if err := c.Put(ctx, endpoint, config, nil); err != nil {
		return fmt.Errorf("updating multicast DNS in the site network config: %w", err)
	}

	updated, err := c.GetNetwork(ctx, site, resp.ID)
	if err != nil {
		return err
	}
	resp.MdnsEnabled = updated.MdnsEnabled
	return nil
}

func configuredMulticastDNS(raw cty.Value) (enabled, configured bool) {
	if raw.IsNull() || !raw.Type().HasAttribute("multicast_dns") {
		return false, false
	}
	v := raw.GetAttr("multicast_dns")
	if v.IsNull() || !v.IsKnown() {
		return false, false
	}
	return v.True(), true
}

// isMissingEndpoint also matches the HTML 404 page go-unifi fails to decode.
func isMissingEndpoint(err error) bool {
	var syntaxErr *json.SyntaxError
	return errors.As(err, &syntaxErr) || utils.IsServerErrorStatusCode(err, http.StatusNotFound)
}

// setMulticastDNS switches one network and keeps the others as they are.
func setMulticastDNS(config map[string]json.RawMessage, networkID string, enabled bool) error {
	var mode string
	if err := json.Unmarshal(config["mdns_enabled_for"], &mode); err != nil {
		return fmt.Errorf("decoding mdns_enabled_for: %w", err)
	}
	// With "all", the list holds every network of the site.
	ids := []string{}
	if raw, ok := config["mdns_enabled_for_network_ids"]; ok && mode != multicastDNSNone {
		if err := json.Unmarshal(raw, &ids); err != nil {
			return fmt.Errorf("decoding mdns_enabled_for_network_ids: %w", err)
		}
	}

	if mode == multicastDNSAll && enabled {
		return nil
	}
	ids = slices.DeleteFunc(ids, func(id string) bool { return id == networkID })
	if enabled {
		ids = append(ids, networkID)
	}
	mode = multicastDNSSome
	if len(ids) == 0 {
		ids, mode = []string{}, multicastDNSNone
	}

	var err error
	if config["mdns_enabled_for"], err = json.Marshal(mode); err != nil {
		return err
	}
	config["mdns_enabled_for_network_ids"], err = json.Marshal(ids)
	return err
}
