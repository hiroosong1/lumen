package config

import (
	"testing"
)

func TestFromYAML(t *testing.T) {
	yaml := `
mode: rule
port: 7890
proxies:
  - name: "test-ss"
    type: ss
    server: 1.2.3.4
    port: 8388
    cipher: chacha20-ietf-poly1305
    password: "pass123"
  - name: "test-vless"
    type: vless
    server: example.com
    port: 443
    uuid: "d342d11e-d424-4583-b36e-524ab1f0afa4"
    tls: true
    sni: example.com
    network: ws
    ws-path: /vless
  - name: "test-trojan"
    type: trojan
    server: 5.6.7.8
    port: 8443
    password: "trojan-pass"
    tls: true
    sni: trojan.example.com
proxy-groups:
  - name: "选择"
    type: select
    proxies:
      - test-ss
      - test-vless
      - test-trojan
      - DIRECT
rules:
  - domain-suffix,google.com,选择
  - domain-suffix,baidu.com,DIRECT
  - match,选择
`
	cfg, err := FromYAML(yaml)
	if err != nil {
		t.Fatalf("FromYAML error: %v", err)
	}
	if cfg.Mode != "rule" {
		t.Errorf("expected mode=rule, got %s", cfg.Mode)
	}
	if cfg.Port != 7890 {
		t.Errorf("expected port=7890, got %d", cfg.Port)
	}
	if len(cfg.Proxies) != 3 {
		t.Fatalf("expected 3 proxies, got %d", len(cfg.Proxies))
	}
	if cfg.Proxies[0].Name != "test-ss" {
		t.Errorf("expected proxy[0] name=test-ss, got %s", cfg.Proxies[0].Name)
	}
	if cfg.Proxies[0].Type != "ss" {
		t.Errorf("expected proxy[0] type=ss, got %s", cfg.Proxies[0].Type)
	}
	if cfg.Proxies[1].Type != "vless" {
		t.Errorf("expected proxy[1] type=vless, got %s", cfg.Proxies[1].Type)
	}
	if cfg.Proxies[1].TLS != true {
		t.Errorf("expected proxy[1] tls=true")
	}
	if cfg.Proxies[2].Type != "trojan" {
		t.Errorf("expected proxy[2] type=trojan, got %s", cfg.Proxies[2].Type)
	}
	if len(cfg.ProxyGroups) != 1 {
		t.Fatalf("expected 1 proxy group, got %d", len(cfg.ProxyGroups))
	}
	if cfg.ProxyGroups[0].Name != "选择" {
		t.Errorf("expected group name=选择, got %s", cfg.ProxyGroups[0].Name)
	}
	if len(cfg.ProxyGroups[0].Proxies) != 4 {
		t.Errorf("expected 4 proxies in group, got %d", len(cfg.ProxyGroups[0].Proxies))
	}
	if len(cfg.Rules) != 3 {
		t.Fatalf("expected 3 rules, got %d", len(cfg.Rules))
	}
}

func TestFromYAMLDefaults(t *testing.T) {
	yaml := `mode: global
proxies: []
rules: []
`
	cfg, err := FromYAML(yaml)
	if err != nil {
		t.Fatalf("FromYAML error: %v", err)
	}
	if cfg.Mode != "global" {
		t.Errorf("expected mode=global, got %s", cfg.Mode)
	}
	if cfg.Port != 7890 {
		t.Errorf("expected default port=7890, got %d", cfg.Port)
	}
}

func TestFromYAMLEmpty(t *testing.T) {
	cfg, err := FromYAML("")
	if err != nil {
		t.Fatalf("FromYAML empty error: %v", err)
	}
	if cfg.Mode != "rule" {
		t.Errorf("expected default mode=rule, got %s", cfg.Mode)
	}
	if cfg.Port != 7890 {
		t.Errorf("expected default port=7890, got %d", cfg.Port)
	}
}

func TestCurrentAndUpdate(t *testing.T) {
	cfg := &Config{Mode: "test", Port: 9999}
	Update(cfg)
	got := Current()
	if got != cfg {
		t.Errorf("Current() did not return updated config")
	}
	if got.Mode != "test" {
		t.Errorf("expected mode=test, got %s", got.Mode)
	}
}
