package core

import (
	"testing"

	"go.yaml.in/yaml/v3"
)

func TestMihomoConfigReplacesDesktopListeners(t *testing.T) {
	input := "mixed-port: 7890\nexternal-controller: 0.0.0.0:9090\ntun: {stack: system}\nrules:\n  - MATCH,DIRECT\n"
	normalized, err := mihomoConfig(input, 42)
	if err != nil {
		t.Fatal(err)
	}
	var config map[string]any
	if err := yaml.Unmarshal(normalized, &config); err != nil {
		t.Fatal(err)
	}
	if config["mixed-port"] != nil || config["external-controller"] != nil || config["allow-lan"] != false {
		t.Fatal("desktop listeners were retained")
	}
	tun, ok := config["tun"].(map[string]any)
	if !ok || tun["stack"] != "gvisor" || tun["file-descriptor"] != 42 || tun["auto-route"] != false {
		t.Fatalf("unexpected tun config: %+v", config["tun"])
	}
}

func TestMihomoConfigRejectsNonMapping(t *testing.T) {
	for _, invalid := range []string{"", "[]", "not yaml"} {
		if _, err := mihomoConfig(invalid, 42); err == nil {
			t.Errorf("accepted invalid profile %q", invalid)
		}
	}
}
