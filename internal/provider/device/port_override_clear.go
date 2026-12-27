package device

import (
	"context"
	"errors"

	"github.com/filipowm/go-unifi/unifi"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

	"github.com/filipowm/terraform-provider-unifi/internal/provider/base"
)

// clearPortOverrides resets the overrides left by a controller that ignores an
// empty `port_overrides` list. Its answer to the PUT does not show them, and
// sending one entry without settings drops the rest.
func clearPortOverrides(ctx context.Context, c *base.Client, site string, req, resp *unifi.Device) (*unifi.Device, error) {
	left, err := getRawPortOverrides(ctx, c, site, req.ID)
	if err != nil {
		return nil, err
	}
	if len(left) == 0 {
		return resp, nil
	}
	reset := []map[string]any{{"port_idx": left[0]["port_idx"]}}
	cleared, err := updateDeviceWithRawPortOverrides(ctx, c, site, req, reset)
	if errors.Is(err, unifi.ErrNotFound) {
		return c.GetDevice(ctx, site, req.ID)
	}
	return cleared, err
}

// hideDefaultPortOverrides drops the undeclared entries that only hold the
// defaults the controller fills in: forward all, on the default network.
func hideDefaultPortOverrides(ctx context.Context, c *base.Client, site string, resp *unifi.Device, d *schema.ResourceData) error {
	declared := map[int]bool{}
	if set, ok := d.Get("port_override").(*schema.Set); ok && set != nil {
		for _, item := range set.List() {
			m, _ := item.(map[string]any)
			number, _ := m["number"].(int)
			declared[number] = true
		}
	}

	defaultNetworkID := ""
	kept := make([]unifi.DevicePortOverrides, 0, len(resp.PortOverrides))
	for _, po := range resp.PortOverrides {
		if declared[po.PortIDX] || !onlyDefaultKeys(po) {
			kept = append(kept, po)
			continue
		}
		if po.NATiveNetworkID != "" && defaultNetworkID == "" {
			networks, err := c.ListNetwork(ctx, site)
			if err != nil {
				return err
			}
			for _, n := range networks {
				if n.HiddenID == "LAN" {
					defaultNetworkID = n.ID
				}
			}
		}
		if po.NATiveNetworkID != "" && po.NATiveNetworkID != defaultNetworkID {
			kept = append(kept, po)
		}
	}
	resp.PortOverrides = kept
	return nil
}

func onlyDefaultKeys(po unifi.DevicePortOverrides) bool {
	fields, err := structToMap(po)
	if err != nil {
		return false
	}
	for key, value := range fields {
		switch key {
		case "port_idx", "native_networkconf_id":
		case "forward":
			if value != "all" {
				return false
			}
		default:
			return false
		}
	}
	return true
}
