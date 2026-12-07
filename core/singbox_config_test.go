package core

import (
	"encoding/json"
	"testing"
)

func TestSingBoxConfigReplacesDesktopListeners(t *testing.T) {
	input := `{
        "inbounds": [{"type":"mixed","tag":"desktop"},{"type":"tun","tag":"profile-tun"}],
        "outbounds":[{"type":"direct","tag":"direct"}],
        "route":{"auto_detect_interface":true,"rules":[{"domain":["example.com"],"outbound":"direct"}]},
        "experimental":{"clash_api":{"external_controller":"0.0.0.0:9090"}}
    }`
	managed, err := singBoxConfig(input)
	if err != nil {
		t.Fatal(err)
	}
	var config struct {
		Inbounds []struct {
			Type, Tag, Stack string
			Address          []string
		}
		Route struct {
			AutoDetect bool `json:"auto_detect_interface"`
			Rules      []struct {
				Action string
				Domain []string
			}
		}
		Experimental json.RawMessage
	}
	if err := json.Unmarshal(managed, &config); err != nil {
		t.Fatal(err)
	}
	if len(config.Inbounds) != 1 || config.Inbounds[0].Type != "tun" || config.Inbounds[0].Tag != "profile-tun" {
		t.Fatalf("unexpected inbounds: %+v", config.Inbounds)
	}
	if config.Inbounds[0].Stack != "gvisor" || len(config.Inbounds[0].Address) != 2 {
		t.Fatal("the managed TUN must use gVisor with IPv4 and IPv6")
	}
	if config.Route.AutoDetect || len(config.Experimental) != 0 {
		t.Fatal("desktop settings escaped sanitization")
	}
	rules := config.Route.Rules
	if len(rules) != 3 || rules[1].Action != "hijack-dns" || len(rules[2].Domain) != 1 || rules[2].Domain[0] != "example.com" {
		t.Fatalf("unexpected route rules: %+v", rules)
	}
}

func TestSingBoxConfigRejectsInvalidInput(t *testing.T) {
	for _, invalid := range []string{"null", "[]", "{", "{\"route\":3}"} {
		if _, err := singBoxConfig(invalid); err == nil {
			t.Errorf("accepted invalid profile %q", invalid)
		}
	}
}
