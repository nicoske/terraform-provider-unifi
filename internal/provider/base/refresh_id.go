package base

import "github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

// RefreshID stores the ID returned by the controller: Network 11 replaces every ID.
func RefreshID(d *schema.ResourceData, id string) {
	if id != "" {
		d.SetId(id)
	}
}
