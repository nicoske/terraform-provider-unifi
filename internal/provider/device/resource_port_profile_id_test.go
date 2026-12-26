package device

import (
	"context"
	"testing"

	"github.com/filipowm/terraform-provider-unifi/internal/provider/base"

	"github.com/filipowm/go-unifi/unifi"
)

type renamedIDClient struct {
	unifi.Client
	id string
}

func (c renamedIDClient) GetPortProfile(context.Context, string, string) (*unifi.PortProfile, error) {
	return &unifi.PortProfile{ID: c.id, Name: "test"}, nil
}

func TestPortProfileReadRefreshesID(t *testing.T) {
	const oldID = "6b304d47c5fdbf4e100f71c1"
	for name, tc := range map[string]struct{ returned, want string }{
		"new ID":   {"85e28dc5-e089-4839-8206-6b70e64b852d", "85e28dc5-e089-4839-8206-6b70e64b852d"},
		"same ID":  {oldID, oldID},
		"empty ID": {"", oldID},
	} {
		t.Run(name, func(t *testing.T) {
			d := ResourcePortProfile().TestResourceData()
			d.SetId(oldID)
			c := &base.Client{Client: renamedIDClient{id: tc.returned}, Site: "default"}
			if diags := resourcePortProfileRead(t.Context(), d, c); diags.HasError() {
				t.Fatal(diags)
			}
			if d.Id() != tc.want {
				t.Fatalf("got ID %q, want %q", d.Id(), tc.want)
			}
		})
	}
}
