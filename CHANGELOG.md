# Changelog

All notable changes to this project are documented in this file. Entries are derived from
[GitHub Releases](https://github.com/nicoske/terraform-provider-unifi/releases) notes, generated from conventional commits;
internal and maintenance changes are not listed.
## [v1.3.3](https://github.com/nicoske/terraform-provider-unifi/releases/tag/v1.3.3) (2026-12-29)

### 🔧 Bug Fixes

* fix(device): clear the last port overrides on Network 11
* fix(device): wait for a firmware upgrade on update
* fix(firewall): manage zones on Network 11
* fix(firewall_rule): report rules the controller does not store
* fix(network): send the WAN load balance type required by Network 11
* fix(network): write multicast_dns to the site network config
* fix(setting_guest_access): reject settings removed from the controller
* fix(setting_usg): set manual preference for custom timeouts
* fix(settings): write geo IP filtering and IPS suppression to their own sections

## [v1.3.2](https://github.com/nicoske/terraform-provider-unifi/releases/tag/v1.3.2) (2026-12-27)

### 🔧 Bug Fixes

* fix(provider): refresh resource IDs on read

## [v1.3.1](https://github.com/nicoske/terraform-provider-unifi/releases/tag/v1.3.1) (2026-12-26)

### 🔧 Bug Fixes

* fix(user): read clients with a device type override on UniFi Network 11
* fix(apgroup): read an AP group on controllers that refuse single-group requests

### 🔒 Security

* build(deps): update dependencies with known vulnerabilities

## [v1.3.0](https://github.com/nicoske/terraform-provider-unifi/releases/tag/v1.3.0) (2026-12-23)

### 🔧 Bug Fixes

* fix(teleport): never store an empty subnet

## [v1.2.1](https://github.com/nicoske/terraform-provider-unifi/releases/tag/v1.2.1) (2026-12-22)

### 🔧 Bug Fixes

* fix(network): read PPPoE credentials back on controllers before 8.0

## [v1.2.0](https://github.com/nicoske/terraform-provider-unifi/releases/tag/v1.2.0) (2026-12-19)

### ✨ New Features

* feat(port_forward): support the "all" interface and destination_ips
* feat(user): add virtual_network_override_id

### 🔧 Bug Fixes

* fix(device): detect edits and drift on port_override blocks
* fix(device): preserve unmodeled port override settings on update
* fix(device): read the raw port overrides from the device list
* fix(firewall): convert app ids between int and string in zone policy
* fix(firewall): read back connection_states when connection_state_type is CUSTOM
* fix(firewall_zone_policy): accept subnets in ips
* fix(guest_access): enable the portal background image when its file is set
* fix(guest_access): enable the portal logo when logo_file_id is set
* fix(guest_access): read a hidden logo or background image back as unset
* fix(network): enable PPPoE credentials when wan_username/x_wan_password are set
* fix(network): keep the gateway address in subnet on write and read
* fix(network): preserve unmodeled settings on unifi_network update
* fix(setting_rsyslogd): allow logging to this controller only
* fix(setting_rsyslogd): defer the contents check while log_all_contents is unknown
* fix(settings): keep unset IPS categories stable and report rejected ones
* fix(settings): model unifi_setting_ips enabled_categories as a set, don't echo state
* fix(user): do not call the controller when only provider flags change
* fix(user): send a disabled VLAN override when the configuration sets it to ""
* fix(user): turn the VLAN override off with "" and keep it on takeover
* fix(wlan): require both minimum data rates together at plan time

### Other

* Merge build(deps): bump actions/checkout from 7.0.0 to 7.0.1 (filipowm#182)
* Merge build(deps): bump actions/setup-go from 6.5.0 to 7.0.0 (filipowm#181)
* Merge docs(wlan): describe schedule blocks as the times the SSID is off (filipowm#209 by @hadavies)
* Merge fix(device): detect edits and drift on port_override blocks
* Merge fix(device): preserve unmodeled port override settings on update (filipowm#211 by @andreiz)
* Merge fix(firewall): convert app ids between int and string in zone policy (filipowm#216 by @xbufu)
* Merge fix(firewall): read back connection_states when connection_state_type is CUSTOM (filipowm#208 by @hadavies)
* Merge fix(guest_access): enable the portal logo when logo_file_id is set (filipowm#221 by @mhradek)
* Merge fix(network): enable PPPoE credentials when set (filipowm#207 by @thegleich)
* Merge fix(network): keep the gateway address in subnet on write and read (filipowm#219 by @xbufu)
* Merge fix(network): preserve unmodeled settings on unifi_network update (filipowm#203 by @auzroz)
* Merge fix(settings): model unifi_setting_ips enabled_categories as a set, don't echo state (filipowm#215 by @tmilnthorp)
* Merge fix(user): do not call the controller when only provider flags change (filipowm#212 by @rossmckelvie)
* Merge fix(wlan): require both minimum data rates together at plan time (filipowm#210 by @hadavies)
* Merge the pending upstream fixes and detect port_override edits (#1)
