package core

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/metacubex/mihomo/config"
	box "github.com/sagernet/sing-box"
	"github.com/sagernet/sing-box/adapter"
	"github.com/sagernet/sing-box/option"
	singjson "github.com/sagernet/sing/common/json"
	"github.com/sagernet/sing/service"
)

func TestMihomoExample(t *testing.T) {
	data, err := os.ReadFile("../Examples/direct-mihomo.yaml")
	if err != nil {
		t.Fatal(err)
	}
	managed, err := mihomoConfig(string(data)+"\nmixed-port: 7890\nexternal-controller: 0.0.0.0:9090\n", 42)
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := config.Parse(managed)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.General.MixedPort != 0 || cfg.Controller.ExternalController != "" {
		t.Fatal("desktop listeners were retained")
	}
	if !cfg.General.Tun.Enable || cfg.General.Tun.AutoRoute || cfg.General.Tun.FileDescriptor != 42 {
		t.Fatalf("unexpected TUN config: %+v", cfg.General.Tun)
	}
}

func TestSingBoxExample(t *testing.T) {
	data, err := os.ReadFile("../Examples/direct-sing-box.json")
	if err != nil {
		t.Fatal(err)
	}
	withInput := strings.Replace(string(data), "{", "{\"inbounds\":[{\"type\":\"tun\",\"tag\":\"shared\"},{\"type\":\"mixed\",\"tag\":\"desktop\"}],", 1)
	managed, err := singBoxConfig(withInput)
	if err != nil {
		t.Fatal(err)
	}
	ctx := singBoxContext(t.TempDir())
	ctx = service.ContextWith[adapter.PlatformInterface](ctx, &tunnelPlatform{fd: -1, name: "test-tun"})
	cfg, err := singjson.UnmarshalExtendedContext[option.Options](ctx, managed)
	if err != nil {
		t.Fatal(err)
	}
	instance, err := box.New(box.Options{Context: ctx, Options: cfg})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = instance.Close() })
	if len(cfg.Inbounds) != 1 || cfg.Inbounds[0].Type != "tun" || cfg.Inbounds[0].Tag != "shared" {
		t.Fatal("the managed TUN must keep the original tunnel tag and remove listeners")
	}
	var document struct {
		Route struct {
			Rules []struct{ Action string }
		}
	}
	if err := json.Unmarshal(managed, &document); err != nil {
		t.Fatal(err)
	}
	if len(document.Route.Rules) != 2 || document.Route.Rules[1].Action != "hijack-dns" {
		t.Fatal("managed tunnel DNS routing is missing")
	}
}
