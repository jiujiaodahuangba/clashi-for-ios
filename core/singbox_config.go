package core

import (
	"encoding/json"
	"errors"
)

func singBoxConfig(input string) ([]byte, error) {
	var config map[string]json.RawMessage
	if err := json.Unmarshal([]byte(input), &config); err != nil {
		return nil, err
	}
	if len(config) == 0 {
		return nil, errors.New("empty sing-box profile")
	}
	var inbounds []struct {
		Type string
		Tag  string
	}
	if data := config["inbounds"]; len(data) > 0 {
		if err := json.Unmarshal(data, &inbounds); err != nil {
			return nil, err
		}
	}
	tag := "clashi-tun"
	for _, inbound := range inbounds {
		if inbound.Type == "tun" && inbound.Tag != "" {
			tag = inbound.Tag
			break
		}
	}
	managed, err := json.Marshal([]map[string]any{{
		"type": "tun", "tag": tag,
		"address": []string{tunIPv4CIDR, tunIPv6CIDR},
		"stack":   "gvisor", "mtu": tunMTU, "auto_route": false,
		"dns_mode": "hijack", "dns_address": []string{tunnelDNS},
	}})
	if err != nil {
		return nil, err
	}

	var route map[string]json.RawMessage
	if data := config["route"]; len(data) > 0 {
		if err := json.Unmarshal(data, &route); err != nil {
			return nil, err
		}
	}
	if route == nil {
		route = map[string]json.RawMessage{}
	}
	var rules []json.RawMessage
	if data := route["rules"]; len(data) > 0 {
		if err := json.Unmarshal(data, &rules); err != nil {
			return nil, err
		}
	}
	dnsRules := []json.RawMessage{
		json.RawMessage("{\"port\":53,\"action\":\"sniff\"}"),
		json.RawMessage("{\"protocol\":\"dns\",\"action\":\"hijack-dns\"}"),
	}
	ruleData, err := json.Marshal(append(dnsRules, rules...))
	if err != nil {
		return nil, err
	}
	route["rules"] = ruleData
	delete(route, "default_interface")
	delete(route, "auto_detect_interface")
	routeData, err := json.Marshal(route)
	if err != nil {
		return nil, err
	}
	allowed := map[string]json.RawMessage{
		"inbounds": managed,
		"route":    routeData,
		"log":      json.RawMessage("{\"disabled\":true}"),
	}
	for _, key := range []string{"dns", "outbounds", "endpoints"} {
		if data := config[key]; len(data) > 0 {
			allowed[key] = data
		}
	}
	if len(allowed["dns"]) == 0 {
		allowed["dns"] = json.RawMessage("{\"servers\":[{\"type\":\"https\",\"tag\":\"clashi-dns\",\"server\":\"1.1.1.1\"}],\"final\":\"clashi-dns\"}")
	}
	return json.Marshal(allowed)
}
