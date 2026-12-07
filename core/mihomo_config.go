package core

import (
	"errors"
	"go.yaml.in/yaml/v3"
)

func mihomoConfig(input string, fd int) ([]byte, error) {
	var profile map[string]any
	if err := yaml.Unmarshal([]byte(input), &profile); err != nil {
		return nil, err
	}
	if len(profile) == 0 {
		return nil, errors.New("empty Mihomo profile")
	}

	for _, key := range []string{
		"port", "socks-port", "mixed-port", "redir-port", "tproxy-port",
		"listeners", "tunnels", "ss-config", "vmess-config", "tuic-server",
		"external-controller", "external-controller-tls", "external-controller-unix",
		"external-controller-pipe", "external-doh-server", "external-ui", "interface-name",
		"iptables", "ntp",
	} {
		delete(profile, key)
	}
	profile["allow-lan"] = false
	profile["ipv6"] = true
	profile["find-process-mode"] = "off"
	profile["log-level"] = "silent"
	profile["tun"] = map[string]any{
		"enable":                true,
		"stack":                 "gvisor",
		"file-descriptor":       fd,
		"auto-route":            false,
		"auto-detect-interface": false,
		"inet4-address":         []string{tunIPv4CIDR},
		"inet6-address":         []string{tunIPv6CIDR},
		"dns-mode":              "hijack",
		"dns-hijack":            []string{"any:53"},
		"mtu":                   tunMTU,
	}
	dns, ok := profile["dns"].(map[string]any)
	if !ok {
		dns = map[string]any{}
		profile["dns"] = dns
	}
	dns["enable"] = true
	delete(dns, "listen")
	if _, present := dns["nameserver"]; !present {
		dns["nameserver"] = []string{"https://1.1.1.1/dns-query"}
	}
	return yaml.Marshal(profile)
}
