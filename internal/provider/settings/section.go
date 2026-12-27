package settings

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/filipowm/terraform-provider-unifi/internal/provider/base"
)

const (
	sectionUsgGeo         = "usg_geo"
	sectionIpsSuppression = "ips_suppression"
)

// readSection decodes a settings section go-unifi does not model. It reports
// false, leaving out untouched, when the controller does not have the section.
func readSection(ctx context.Context, client *base.Client, site, key string, out any) (bool, error) {
	var resp struct {
		Data []json.RawMessage `json:"data"`
	}
	if err := client.Get(ctx, fmt.Sprintf("s/%s/get/setting", site), nil, &resp); err != nil {
		return false, fmt.Errorf("reading setting %s: %w", key, err)
	}
	for _, raw := range resp.Data {
		var section struct {
			Key string `json:"key"`
		}
		if err := json.Unmarshal(raw, &section); err != nil {
			return false, fmt.Errorf("decoding setting %s: %w", key, err)
		}
		if section.Key != key {
			continue
		}
		if err := json.Unmarshal(raw, out); err != nil {
			return false, fmt.Errorf("decoding setting %s: %w", key, err)
		}
		return true, nil
	}
	return false, nil
}

func writeSection(ctx context.Context, client *base.Client, site, key string, body any) error {
	if err := client.Put(ctx, fmt.Sprintf("s/%s/set/setting/%s", site, key), body, nil); err != nil {
		return fmt.Errorf("updating setting %s: %w", key, err)
	}
	return nil
}
