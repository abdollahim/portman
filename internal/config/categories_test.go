package config

import "testing"

func TestCategoriesValidation(t *testing.T) {
	stats := Stats{Enabled: true, Label: "inside", StatePath: "s.json", Interface: "eth0"}
	good := &Categories{Enabled: true, Groups: []Group{{Name: "bridge", Devices: []Device{
		{UUID: "12345678-9abc-def0-1122-334455667788", Label: "phone"},
		{UUID: "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee", Label: "laptop"},
	}}}}

	if err := good.validate(stats); err != nil {
		t.Fatalf("valid categories rejected: %v", err)
	}

	cases := map[string]*Categories{
		"not a uuid": {Enabled: true, Groups: []Group{{Name: "b", Devices: []Device{{UUID: "nope", Label: "x"}}}}},
		"no label":   {Enabled: true, Groups: []Group{{Name: "b", Devices: []Device{{UUID: "12345678-9abc-def0-1122-334455667788"}}}}},
		"dup uuid": {Enabled: true, Groups: []Group{{Name: "b", Devices: []Device{
			{UUID: "12345678-9abc-def0-1122-334455667788", Label: "a"},
			{UUID: "12345678-9abc-def0-1122-334455667788", Label: "b"},
		}}}},
		"dup label": {Enabled: true, Groups: []Group{{Name: "b", Devices: []Device{
			{UUID: "12345678-9abc-def0-1122-334455667788", Label: "a"},
			{UUID: "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee", Label: "a"},
		}}}},
		"no group name": {Enabled: true, Groups: []Group{{Devices: []Device{{UUID: "12345678-9abc-def0-1122-334455667788", Label: "x"}}}}},
	}
	for name, c := range cases {
		if err := c.validate(stats); err == nil {
			t.Fatalf("%s: expected an error", name)
		}
	}
}

func TestDisabledCategoriesAreIgnored(t *testing.T) {
	stats := Stats{Enabled: true, Label: "inside", StatePath: "s.json", Interface: "eth0"}
	bad := &Categories{Enabled: false, Groups: []Group{{Name: "b", Devices: []Device{{UUID: "nope"}}}}}
	if err := bad.validate(stats); err != nil {
		t.Fatalf("disabled categories must not be validated: %v", err)
	}
}

func TestEnabledCategoriesNeedGroups(t *testing.T) {
	stats := Stats{Enabled: true, Label: "inside", StatePath: "s.json", Interface: "eth0"}
	c := &Categories{Enabled: true}
	if err := c.validate(stats); err == nil {
		t.Fatal("enabled categories with no groups must be rejected")
	}
}
