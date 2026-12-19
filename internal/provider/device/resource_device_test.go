package device

import (
	"context"
	"strings"
	"testing"

	"github.com/filipowm/go-unifi/unifi"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestToPortOverrideAggregateTranslation(t *testing.T) {
	t.Run("CountBecomesContiguousMemberRange", func(t *testing.T) {
		po, err := toPortOverride(map[string]interface{}{
			"number":              5,
			"name":                "lag uplink",
			"port_profile_id":     "",
			"op_mode":             "aggregate",
			"poe_mode":            "",
			"aggregate_num_ports": 3,
		})
		require.NoError(t, err)
		assert.Equal(t, []int{5, 6, 7}, po.AggregateMembers)
	})

	t.Run("UnsetLeavesMembersNil", func(t *testing.T) {
		po, err := toPortOverride(map[string]interface{}{
			"number":              1,
			"name":                "plain port",
			"port_profile_id":     "abc123",
			"op_mode":             "switch",
			"poe_mode":            "auto",
			"aggregate_num_ports": 0,
		})
		require.NoError(t, err)
		assert.Nil(t, po.AggregateMembers)
	})
}

func TestFromPortOverrideAggregateTranslation(t *testing.T) {
	t.Run("MemberListLengthBecomesCount", func(t *testing.T) {
		m := fromPortOverride(unifi.DevicePortOverrides{
			PortIDX:          5,
			OpMode:           "aggregate",
			AggregateMembers: []int{5, 6, 7},
		})
		assert.Equal(t, 3, m["aggregate_num_ports"])
	})

	t.Run("NilMembersReadBackAsZero", func(t *testing.T) {
		m := fromPortOverride(unifi.DevicePortOverrides{
			PortIDX: 1,
			OpMode:  "switch",
		})
		assert.Equal(t, 0, m["aggregate_num_ports"])
	})
}

func TestPortOverrideAggregateRoundTrip(t *testing.T) {
	in := map[string]interface{}{
		"number":              2,
		"name":                "lag",
		"port_profile_id":     "",
		"op_mode":             "aggregate",
		"poe_mode":            "",
		"aggregate_num_ports": 4,
	}
	po, err := toPortOverride(in)
	require.NoError(t, err)
	out := fromPortOverride(po)
	assert.Equal(t, in["aggregate_num_ports"], out["aggregate_num_ports"])
}

func stringSet(items ...string) *schema.Set {
	raw := make([]interface{}, len(items))
	for i, s := range items {
		raw[i] = s
	}
	return schema.NewSet(schema.HashString, raw)
}

// portOverrideData builds a complete port_override map (all schema keys present,
// as SDKv2 supplies them) so toPortOverride's type assertions don't panic.
func portOverrideData(overrides map[string]interface{}) map[string]interface{} {
	data := map[string]interface{}{
		"number":                1,
		"name":                  "",
		"port_profile_id":       "",
		"op_mode":               "switch",
		"poe_mode":              "",
		"aggregate_num_ports":   0,
		"native_networkconf_id": "",
		"tagged_vlan_mgmt":      "",
		"forward":               "",
		"excluded_network_ids":  stringSet(),
		"voice_networkconf_id":  "",
		"setting_preference":    "",
	}
	for k, v := range overrides {
		data[k] = v
	}
	return data
}

func TestToPortOverride_VLANFields(t *testing.T) {
	po, err := toPortOverride(portOverrideData(map[string]interface{}{
		"number":                10,
		"native_networkconf_id": "net-native",
		"tagged_vlan_mgmt":      "custom",
		"forward":               "customize",
		"excluded_network_ids":  stringSet("net-a", "net-b"),
		"voice_networkconf_id":  "net-voice",
		"setting_preference":    "manual",
	}))
	require.NoError(t, err)
	assert.Equal(t, "net-native", po.NATiveNetworkID)
	assert.Equal(t, "custom", po.TaggedVLANMgmt)
	assert.Equal(t, "customize", po.Forward)
	assert.Equal(t, "net-voice", po.VoiceNetworkID)
	assert.Equal(t, "manual", po.SettingPreference)
	// TypeSet -> unordered slice: assert membership, not order.
	assert.ElementsMatch(t, []string{"net-a", "net-b"}, po.ExcludedNetworkIDs)
}

// forward has NO default: a block that sets only poe_mode must leave Forward
// empty (so omitempty drops it from the PUT and never black-holes a trunk port).
func TestToPortOverride_ForwardNoDefault(t *testing.T) {
	po, err := toPortOverride(portOverrideData(map[string]interface{}{
		"number":   3,
		"poe_mode": "auto",
	}))
	require.NoError(t, err)
	assert.Equal(t, "", po.Forward)
	assert.Equal(t, "", po.NATiveNetworkID)
	assert.Equal(t, "", po.TaggedVLANMgmt)
	assert.Equal(t, "", po.SettingPreference)
	assert.Empty(t, po.ExcludedNetworkIDs)
}

func TestFromPortOverride_VLANFields(t *testing.T) {
	m := fromPortOverride(unifi.DevicePortOverrides{
		PortIDX:            10,
		NATiveNetworkID:    "net-native",
		TaggedVLANMgmt:     "custom",
		Forward:            "customize",
		ExcludedNetworkIDs: []string{"net-a", "net-b"},
		VoiceNetworkID:     "net-voice",
		SettingPreference:  "manual",
	})
	assert.Equal(t, "net-native", m["native_networkconf_id"])
	assert.Equal(t, "custom", m["tagged_vlan_mgmt"])
	assert.Equal(t, "customize", m["forward"])
	assert.Equal(t, "net-voice", m["voice_networkconf_id"])
	assert.Equal(t, "manual", m["setting_preference"])
	excluded, ok := m["excluded_network_ids"].(*schema.Set)
	require.True(t, ok)
	got := make([]string, 0, excluded.Len())
	for _, v := range excluded.List() {
		s, _ := v.(string)
		got = append(got, s)
	}
	assert.ElementsMatch(t, []string{"net-a", "net-b"}, got)
}

func TestPortOverride_VLANRoundTrip(t *testing.T) {
	in := portOverrideData(map[string]interface{}{
		"number":                7,
		"native_networkconf_id": "net-native",
		"tagged_vlan_mgmt":      "custom",
		"forward":               "customize",
		"excluded_network_ids":  stringSet("net-a", "net-b"),
		"voice_networkconf_id":  "net-voice",
		"setting_preference":    "manual",
	})
	po, err := toPortOverride(in)
	require.NoError(t, err)
	out := fromPortOverride(po)
	assert.Equal(t, in["native_networkconf_id"], out["native_networkconf_id"])
	assert.Equal(t, in["tagged_vlan_mgmt"], out["tagged_vlan_mgmt"])
	assert.Equal(t, in["forward"], out["forward"])
	assert.Equal(t, in["voice_networkconf_id"], out["voice_networkconf_id"])
	assert.Equal(t, in["setting_preference"], out["setting_preference"])
	inExcluded, _ := in["excluded_network_ids"].(*schema.Set)
	outExcluded, _ := out["excluded_network_ids"].(*schema.Set)
	assert.True(t, inExcluded.Equal(outExcluded))
}

// The StringInSlice validators are the only client-side guard (SDK validation is
// disabled in base/client.go), so verify they accept valid and reject invalid
// values for the constrained VLAN attributes.
func TestPortOverride_VLANValidators(t *testing.T) {
	elem, _ := ResourceDevice().Schema["port_override"].Elem.(*schema.Resource)

	cases := []struct {
		attr    string
		valid   []string
		invalid []string
	}{
		{"tagged_vlan_mgmt", []string{"auto", "block_all", "custom"}, []string{"bogus", "all"}},
		{"forward", []string{"all", "native", "customize", "disabled"}, []string{"bogus", "trunk"}},
		{"setting_preference", []string{"auto", "manual"}, []string{"bogus", "automatic"}},
	}
	for _, tc := range cases {
		t.Run(tc.attr, func(t *testing.T) {
			vf := elem.Schema[tc.attr].ValidateFunc
			require.NotNil(t, vf, "%s must have a ValidateFunc", tc.attr)
			for _, v := range tc.valid {
				_, errs := vf(v, tc.attr)
				assert.Empty(t, errs, "%q should be valid for %s", v, tc.attr)
			}
			for _, v := range tc.invalid {
				_, errs := vf(v, tc.attr)
				assert.NotEmpty(t, errs, "%q should be rejected for %s", v, tc.attr)
			}
		})
	}
}

// Attributes the controller echoes on ports where the user did not declare
// them must be plain Optional with no Default: they are kept out of state when
// unset (portOverridesForState), not absorbed as Computed values.
func TestPortOverrideUnmanagedWhenUnset_ArePlainOptional(t *testing.T) {
	elem, _ := ResourceDevice().Schema["port_override"].Elem.(*schema.Resource)
	require.Len(t, portOverrideUnmanagedWhenUnset, 7)
	for attr := range portOverrideUnmanagedWhenUnset {
		s := elem.Schema[attr]
		require.NotNil(t, s, "attribute %s must exist", attr)
		assert.True(t, s.Optional, "%s must be Optional", attr)
		assert.False(t, s.Computed, "%s must not be Computed", attr)
		assert.Nil(t, s.Default, "%s must not have a Default", attr)
	}
}

// The set hashes the whole element, so the same port number with a different
// attribute is a different element (issue #199).
func TestPortOverrideSet_HashesWholeElement(t *testing.T) {
	ps := ResourceDevice().Schema["port_override"]
	assert.Nil(t, ps.Set, "port_override must use the default whole-element hash")

	zero, ok := ps.ZeroValue().(*schema.Set)
	require.True(t, ok)
	hash := zero.F
	base := portOverrideData(map[string]interface{}{"number": 5, "name": "a"})
	same := portOverrideData(map[string]interface{}{"number": 5, "name": "a"})
	renamed := portOverrideData(map[string]interface{}{"number": 5, "name": "b"})
	assert.Equal(t, hash(base), hash(same))
	assert.NotEqual(t, hash(base), hash(renamed))
}

func TestPortOverrideAttrManaged(t *testing.T) {
	prior := portOverrideData(map[string]interface{}{
		"forward":              "all",
		"excluded_network_ids": stringSet("net-a"),
	})
	assert.True(t, portOverrideAttrManaged(prior, "forward"))
	assert.True(t, portOverrideAttrManaged(prior, "excluded_network_ids"))
	assert.False(t, portOverrideAttrManaged(prior, "poe_mode"), "empty string is unmanaged")
	assert.False(t, portOverrideAttrManaged(portOverrideData(nil), "excluded_network_ids"), "empty set is unmanaged")
	assert.False(t, portOverrideAttrManaged(map[string]interface{}{}, "forward"), "missing key is unmanaged")
}

func excludedIDs(t *testing.T, m map[string]interface{}) []string {
	t.Helper()
	set, ok := m["excluded_network_ids"].(*schema.Set)
	require.True(t, ok)
	out := make([]string, 0, set.Len())
	for _, v := range set.List() {
		s, _ := v.(string)
		out = append(out, s)
	}
	return out
}

func TestPortOverridesForState(t *testing.T) {
	echoed := unifi.DevicePortOverrides{
		PortIDX:            4,
		Name:               "from controller",
		PortProfileID:      "profile-x",
		PoeMode:            "auto",
		NATiveNetworkID:    "net-native",
		TaggedVLANMgmt:     "custom",
		Forward:            "customize",
		ExcludedNetworkIDs: []string{"net-a"},
		VoiceNetworkID:     "net-voice",
		SettingPreference:  "manual",
	}

	t.Run("UnmanagedAttributesAreStoredEmpty", func(t *testing.T) {
		prior := map[int]map[string]interface{}{4: portOverrideData(map[string]interface{}{"number": 4, "name": "old"})}
		got := portOverridesForState([]unifi.DevicePortOverrides{echoed}, prior)
		require.Len(t, got, 1)
		for attr := range portOverrideUnmanagedWhenUnset {
			if attr == "excluded_network_ids" {
				continue
			}
			assert.Equal(t, "", got[0][attr], "%s must not be stored", attr)
		}
		assert.Empty(t, excludedIDs(t, got[0]))
		// Always tracked, so drift on them is visible.
		assert.Equal(t, "from controller", got[0]["name"])
		assert.Equal(t, "profile-x", got[0]["port_profile_id"])
		assert.Equal(t, "switch", got[0]["op_mode"])
	})

	t.Run("ManagedAttributesComeFromController", func(t *testing.T) {
		prior := map[int]map[string]interface{}{4: portOverrideData(map[string]interface{}{
			"number":               4,
			"forward":              "all",
			"poe_mode":             "off",
			"excluded_network_ids": stringSet("net-old"),
		})}
		got := portOverridesForState([]unifi.DevicePortOverrides{echoed}, prior)
		require.Len(t, got, 1)
		assert.Equal(t, "customize", got[0]["forward"], "drift on a managed attribute is stored")
		assert.Equal(t, "auto", got[0]["poe_mode"])
		assert.Equal(t, []string{"net-a"}, excludedIDs(t, got[0]))
		assert.Equal(t, "", got[0]["native_networkconf_id"])
		assert.Equal(t, "", got[0]["setting_preference"])
	})

	t.Run("NoPriorEntryTakesEverything", func(t *testing.T) {
		prior := map[int]map[string]interface{}{9: portOverrideData(map[string]interface{}{"number": 9})}
		got := portOverridesForState([]unifi.DevicePortOverrides{echoed}, prior)
		require.Len(t, got, 1)
		assert.Equal(t, "auto", got[0]["poe_mode"])
		assert.Equal(t, "net-native", got[0]["native_networkconf_id"])
		assert.Equal(t, "custom", got[0]["tagged_vlan_mgmt"])
		assert.Equal(t, "customize", got[0]["forward"])
		assert.Equal(t, []string{"net-a"}, excludedIDs(t, got[0]))
		assert.Equal(t, "net-voice", got[0]["voice_networkconf_id"])
		assert.Equal(t, "manual", got[0]["setting_preference"])
	})
}

func TestFromPortOverride_EmptyOpModeReadsAsDefault(t *testing.T) {
	assert.Equal(t, "switch", fromPortOverride(unifi.DevicePortOverrides{PortIDX: 1})["op_mode"])
	assert.Equal(t, "mirror", fromPortOverride(unifi.DevicePortOverrides{PortIDX: 1, OpMode: "mirror"})["op_mode"])
}

const testDeviceMAC = "00:11:22:33:44:55"

func deviceConfig(portOverrides ...map[string]interface{}) map[string]interface{} {
	list := make([]interface{}, len(portOverrides))
	for i, po := range portOverrides {
		list[i] = po
	}
	return map[string]interface{}{"mac": testDeviceMAC, "port_override": list}
}

// deviceState builds the instance state left by applying cfg and then reading
// the given port overrides back from the controller, through the real read path.
func deviceState(t *testing.T, cfg map[string]interface{}, controller ...unifi.DevicePortOverrides) *terraform.InstanceState {
	t.Helper()
	d := schema.TestResourceDataRaw(t, ResourceDevice().Schema, cfg)
	d.SetId("dev-1")
	resp := &unifi.Device{MAC: testDeviceMAC, PortOverrides: controller}
	require.False(t, resourceDeviceSetResourceData(resp, d, "default").HasError())
	return d.State()
}

// devicePortOverrideDiff plans cfg against state and returns the port_override
// part of the diff.
func devicePortOverrideDiff(t *testing.T, state *terraform.InstanceState, cfg map[string]interface{}) map[string]*terraform.ResourceAttrDiff {
	t.Helper()
	diff, err := ResourceDevice().Diff(context.Background(), state, terraform.NewResourceConfigRaw(cfg), nil)
	require.NoError(t, err)
	out := map[string]*terraform.ResourceAttrDiff{}
	if diff == nil {
		return out
	}
	// A replacement diffs every attribute, which would hide what is under test.
	require.False(t, diff.RequiresNew(), "unexpected replacement: %v", diff)
	for k, v := range diff.Attributes {
		if strings.HasPrefix(k, "port_override.") {
			out[k] = v
		}
	}
	return out
}

// Issue #199: editing an attribute of an existing port_override block must
// plan as a change.
func TestDeviceDiff_PortOverrideEditIsDetected(t *testing.T) {
	applied := deviceConfig(map[string]interface{}{"number": 1, "name": "old name", "port_profile_id": "profile-a"})
	state := deviceState(t, applied, unifi.DevicePortOverrides{PortIDX: 1, Name: "old name", PortProfileID: "profile-a"})

	assert.Empty(t, devicePortOverrideDiff(t, state, applied), "identical config and state must not diff")

	for name, edited := range map[string]map[string]interface{}{
		"name":            {"number": 1, "name": "new name", "port_profile_id": "profile-a"},
		"port_profile_id": {"number": 1, "name": "old name", "port_profile_id": "profile-b"},
		"poe_mode":        {"number": 1, "name": "old name", "port_profile_id": "profile-a", "poe_mode": "off"},
		"forward":         {"number": 1, "name": "old name", "port_profile_id": "profile-a", "forward": "all"},
	} {
		t.Run(name, func(t *testing.T) {
			diff := devicePortOverrideDiff(t, state, deviceConfig(edited))
			require.NotEmpty(t, diff, "editing %s must be planned", name)
			changed := false
			for k, v := range diff {
				if strings.HasSuffix(k, "."+name) && v.New == edited[name] {
					changed = true
				}
			}
			assert.True(t, changed, "the diff must carry the new %s: %v", name, diff)
		})
	}
}

// A value the controller echoes for an attribute the config does not declare
// must not produce a diff.
func TestDeviceDiff_EchoedUndeclaredAttributeIsIgnored(t *testing.T) {
	cfg := deviceConfig(map[string]interface{}{"number": 3, "name": "printer"})
	echoed := unifi.DevicePortOverrides{
		PortIDX:            3,
		Name:               "printer",
		PoeMode:            "auto",
		Forward:            "all",
		NATiveNetworkID:    "net-default",
		SettingPreference:  "auto",
		ExcludedNetworkIDs: []string{"net-guest"},
	}

	state := deviceState(t, cfg, echoed)
	assert.Equal(t, "", state.Attributes[portOverrideAttrKey(t, state, "forward")])
	assert.Empty(t, devicePortOverrideDiff(t, state, cfg))

	// Control: with the echoed values in state the same config would diff.
	raw := schema.TestResourceDataRaw(t, ResourceDevice().Schema, cfg)
	raw.SetId("dev-1")
	require.NoError(t, raw.Set("port_override", portOverridesForState([]unifi.DevicePortOverrides{echoed}, nil)))
	assert.NotEmpty(t, devicePortOverrideDiff(t, raw.State(), cfg))
}

// portOverrideAttrKey returns the flatmap key of attr on the only
// port_override element in state.
func portOverrideAttrKey(t *testing.T, state *terraform.InstanceState, attr string) string {
	t.Helper()
	for k := range state.Attributes {
		if strings.HasPrefix(k, "port_override.") && strings.HasSuffix(k, "."+attr) {
			return k
		}
	}
	t.Fatalf("no port_override %s in state: %v", attr, state.Attributes)
	return ""
}

// Drift is planned back on attributes that are always tracked and on
// unmanaged-when-unset attributes the config declares.
func TestDeviceDiff_DriftIsDetected(t *testing.T) {
	cfg := deviceConfig(map[string]interface{}{"number": 3, "name": "printer", "forward": "native", "poe_mode": "auto"})
	inSync := unifi.DevicePortOverrides{PortIDX: 3, Name: "printer", Forward: "native", PoeMode: "auto", SettingPreference: "auto"}

	assert.Empty(t, devicePortOverrideDiff(t, deviceState(t, cfg, inSync), cfg))

	renamed := inSync
	renamed.Name = "renamed in the UI"
	assert.NotEmpty(t, devicePortOverrideDiff(t, deviceState(t, cfg, renamed), cfg), "name drift")

	forwarded := inSync
	forwarded.Forward = "all"
	assert.NotEmpty(t, devicePortOverrideDiff(t, deviceState(t, cfg, forwarded), cfg), "forward drift")
}

func radioSet(items ...map[string]interface{}) *schema.Set {
	raw := make([]interface{}, len(items))
	for i, m := range items {
		raw[i] = m
	}
	return schema.NewSet(radioSetHash, raw)
}

func radioByBand(rs []unifi.DeviceRadioTable, band string) (unifi.DeviceRadioTable, bool) {
	for _, r := range rs {
		if r.Radio == band {
			return r, true
		}
	}
	return unifi.DeviceRadioTable{}, false
}

// The core safety property: declaring one band must not wipe the others.
func TestMergeRadios_PreservesUndeclaredBands(t *testing.T) {
	current := []unifi.DeviceRadioTable{
		{Radio: "ng", Channel: "1", Ht: 20, TxPowerMode: "auto"},
		{Radio: "na", Channel: "36", Ht: 80, TxPowerMode: "high"},
		{Radio: "6e", Channel: "37", Ht: 160, TxPowerMode: "auto"},
	}
	got := mergeRadios(current, radioSet(map[string]interface{}{
		"name": "ng", "tx_power_mode": "disabled",
	}))
	if len(got) != 3 {
		t.Fatalf("expected all 3 bands preserved, got %d: %+v", len(got), got)
	}
	ng, _ := radioByBand(got, "ng")
	if ng.TxPowerMode != "disabled" {
		t.Errorf("ng tx_power_mode = %q, want disabled", ng.TxPowerMode)
	}
	if ng.Channel != "1" || ng.Ht != 20 {
		t.Errorf("ng channel/ht clobbered: got channel=%q ht=%d, want 1/20", ng.Channel, ng.Ht)
	}
	if na, _ := radioByBand(got, "na"); na.Channel != "36" || na.Ht != 80 || na.TxPowerMode != "high" {
		t.Errorf("na band modified: %+v", na)
	}
	if sixE, _ := radioByBand(got, "6e"); sixE.Channel != "37" || sixE.Ht != 160 {
		t.Errorf("6e band modified: %+v", sixE)
	}
}

// Only non-zero declared fields overlay; unset fields keep the controller value.
func TestMergeRadios_OverlaysOnlyNonZero(t *testing.T) {
	current := []unifi.DeviceRadioTable{{Radio: "ng", Channel: "6", Ht: 40, TxPowerMode: "medium"}}
	got := mergeRadios(current, radioSet(map[string]interface{}{
		"name": "ng", "channel": "11",
	}))
	ng, _ := radioByBand(got, "ng")
	if ng.Channel != "11" {
		t.Errorf("channel = %q, want 11", ng.Channel)
	}
	if ng.Ht != 40 || ng.TxPowerMode != "medium" {
		t.Errorf("unset fields clobbered: ht=%d tx_power_mode=%q, want 40/medium", ng.Ht, ng.TxPowerMode)
	}
}

// A declared band missing from the device is appended.
func TestMergeRadios_AppendsMissingBand(t *testing.T) {
	current := []unifi.DeviceRadioTable{{Radio: "na", Channel: "36"}}
	got := mergeRadios(current, radioSet(map[string]interface{}{
		"name": "ng", "tx_power_mode": "disabled",
	}))
	if len(got) != 2 {
		t.Fatalf("expected 2 bands, got %d", len(got))
	}
	if ng, ok := radioByBand(got, "ng"); !ok || ng.TxPowerMode != "disabled" {
		t.Errorf("ng not appended correctly: %+v ok=%v", ng, ok)
	}
}

// min_rssi pairs with min_rssi_enabled only when a non-zero threshold is set.
func TestMergeRadios_MinRssiPairing(t *testing.T) {
	current := []unifi.DeviceRadioTable{{Radio: "na"}}
	got := mergeRadios(current, radioSet(map[string]interface{}{
		"name": "na", "min_rssi": -75, "min_rssi_enabled": true,
	}))
	na, _ := radioByBand(got, "na")
	if na.MinRssi != -75 || !na.MinRssiEnabled {
		t.Errorf("min_rssi pairing failed: %+v", na)
	}
}

// Etherlighting overlay: declared fields apply; unset fields keep current values.
func TestMergeEtherLighting_OverlaysOnlyNonZero(t *testing.T) {
	current := unifi.DeviceEtherLighting{Mode: "speed", Brightness: 80, Behavior: "steady", LedMode: "etherlighting"}
	got := mergeEtherLighting(current, map[string]interface{}{"mode": "network"})
	if got.Mode != "network" {
		t.Errorf("mode = %q, want network", got.Mode)
	}
	if got.Brightness != 80 || got.Behavior != "steady" || got.LedMode != "etherlighting" {
		t.Errorf("unset fields clobbered: %+v", got)
	}
}

func TestMergeEtherLighting_FromEmptyCurrent(t *testing.T) {
	got := mergeEtherLighting(unifi.DeviceEtherLighting{}, map[string]interface{}{"mode": "network", "brightness": 60})
	if got.Mode != "network" || got.Brightness != 60 || got.Behavior != "" {
		t.Errorf("unexpected merge from empty: %+v", got)
	}
}
