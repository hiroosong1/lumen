package route

import (
	"testing"

	"github.com/lumen/core/config"
)

func TestNewRouter(t *testing.T) {
	cfg := &config.Config{
		Mode: "rule",
		Port: 7890,
		Proxies: []config.Proxy{
			{Name: "node1", Type: "ss", Server: "1.2.3.4", Port: 8388, Cipher: "aes-256-gcm", Password: "pass"},
			{Name: "node2", Type: "ss", Server: "5.6.7.8", Port: 8388, Cipher: "aes-256-gcm", Password: "pass"},
		},
		ProxyGroups: []config.ProxyGroup{
			{Name: "选择", Type: "select", Proxies: []string{"node1", "node2", "DIRECT"}},
		},
		Rules: []string{
			"domain-suffix,google.com,选择",
			"domain-suffix,baidu.com,DIRECT",
			"domain-keyword,facebook,选择",
			"match,选择",
		},
	}

	r, err := NewRouter(cfg)
	if err != nil {
		t.Fatalf("NewRouter error: %v", err)
	}
	if r == nil {
		t.Fatal("router is nil")
	}
	if r.mode != "rule" {
		t.Errorf("expected mode=rule, got %s", r.mode)
	}
	if len(r.proxies) != 4 { // node1, node2, DIRECT, REJECT
		t.Errorf("expected 4 proxies, got %d", len(r.proxies))
	}
	if len(r.groups) != 1 {
		t.Errorf("expected 1 group, got %d", len(r.groups))
	}
	if len(r.rules) != 4 {
		t.Errorf("expected 4 rules, got %d", len(r.rules))
	}
}

func TestMatchRuleDomain(t *testing.T) {
	rule := Rule{Type: "domain", Value: "google.com", Target: "选择"}
	if !matchRule(rule, "google.com") {
		t.Error("domain rule should match exact domain")
	}
	if matchRule(rule, "maps.google.com") {
		t.Error("domain rule should NOT match subdomain")
	}
}

func TestMatchRuleDomainSuffix(t *testing.T) {
	rule := Rule{Type: "domain-suffix", Value: "google.com", Target: "选择"}
	if !matchRule(rule, "google.com") {
		t.Error("domain-suffix should match exact domain")
	}
	if !matchRule(rule, "maps.google.com") {
		t.Error("domain-suffix should match subdomain")
	}
	if matchRule(rule, "facebook.com") {
		t.Error("domain-suffix should NOT match different domain")
	}
}

func TestMatchRuleDomainKeyword(t *testing.T) {
	rule := Rule{Type: "domain-keyword", Value: "google", Target: "选择"}
	if !matchRule(rule, "google.com") {
		t.Error("domain-keyword should match")
	}
	if !matchRule(rule, "maps.google.com") {
		t.Error("domain-keyword should match subdomain")
	}
	if matchRule(rule, "facebook.com") {
		t.Error("domain-keyword should NOT match different domain")
	}
}

func TestMatchRuleMatchAll(t *testing.T) {
	rule := Rule{Type: "match", Target: "选择"}
	if !matchRule(rule, "anything.com") {
		t.Error("match rule should match everything")
	}
	if !matchRule(rule, "anything") {
		t.Error("match rule should match non-domain too")
	}
}

func TestParseRule(t *testing.T) {
	tests := []struct {
		input   string
		ok      bool
		ruleType string
		value   string
		target  string
	}{
		{"domain-suffix,google.com,选择", true, "domain-suffix", "google.com", "选择"},
		{"domain-keyword,facebook,选择", true, "domain-keyword", "facebook", "选择"},
		{"match,DIRECT", true, "match", "", "DIRECT"},
		{"invalid", false, "", "", ""},
		{"domain-suffix,only-two-parts", false, "", "", ""},
	}
	for _, tt := range tests {
		rule, err := parseRule(tt.input)
		if tt.ok {
			if err != nil {
				t.Errorf("parseRule(%q) unexpected error: %v", tt.input, err)
				continue
			}
			if rule.Type != tt.ruleType {
				t.Errorf("parseRule(%q) type=%s, want %s", tt.input, rule.Type, tt.ruleType)
			}
			if rule.Target != tt.target {
				t.Errorf("parseRule(%q) target=%s, want %s", tt.input, rule.Target, tt.target)
			}
		} else {
			if err == nil {
				t.Errorf("parseRule(%q) expected error but got none", tt.input)
			}
		}
	}
}

func TestSelectGroup(t *testing.T) {
	cfg := &config.Config{
		Mode: "rule",
		Port: 7890,
		Proxies: []config.Proxy{
			{Name: "node1", Type: "ss", Server: "1.2.3.4", Port: 8388, Cipher: "aes-256-gcm", Password: "pass"},
			{Name: "node2", Type: "ss", Server: "5.6.7.8", Port: 8388, Cipher: "aes-256-gcm", Password: "pass"},
		},
		ProxyGroups: []config.ProxyGroup{
			{Name: "选择", Type: "select", Proxies: []string{"node1", "node2", "DIRECT"}},
		},
	}
	r, _ := NewRouter(cfg)
	r.SelectGroup("选择", "node2")
	g := r.groups["选择"]
	if g.Now != "node2" {
		t.Errorf("expected Now=node2, got %s", g.Now)
	}
}

func TestGetGroups(t *testing.T) {
	cfg := &config.Config{
		Mode: "rule",
		ProxyGroups: []config.ProxyGroup{
			{Name: "g1", Type: "select", Proxies: []string{"DIRECT"}},
			{Name: "g2", Type: "select", Proxies: []string{"DIRECT"}},
		},
	}
	r, _ := NewRouter(cfg)
	groups := r.GetGroups()
	if len(groups) != 2 {
		t.Errorf("expected 2 groups, got %d", len(groups))
	}
}
