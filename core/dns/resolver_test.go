package dns

import (
	"context"
	"net"
	"testing"

	"github.com/lumen/core/config"
)

func TestNewResolver(t *testing.T) {
	r := NewResolver(config.DNSConfig{})
	if r == nil {
		t.Fatal("resolver is nil")
	}
	if len(r.defaultNS) == 0 {
		t.Error("expected default nameservers to be set")
	}
	if len(r.nameserver) == 0 {
		t.Error("expected nameservers to be set")
	}
	if len(r.fallback) == 0 {
		t.Error("expected fallback to be set")
	}
}

func TestNewResolverWithConfig(t *testing.T) {
	cfg := config.DNSConfig{
		Enable:     true,
		Listen:     "0.0.0.0:1053",
		DefaultNS:  []string{"1.1.1.1"},
		Nameserver: []string{"8.8.8.8"},
		Fallback:   []string{"9.9.9.9"},
	}
	r := NewResolver(cfg)
	if r.defaultNS[0] != "1.1.1.1" {
		t.Errorf("expected defaultNS[0]=1.1.1.1, got %s", r.defaultNS[0])
	}
	if r.nameserver[0] != "8.8.8.8" {
		t.Errorf("expected nameserver[0]=8.8.8.8, got %s", r.nameserver[0])
	}
	if r.fallback[0] != "9.9.9.9" {
		t.Errorf("expected fallback[0]=9.9.9.9, got %s", r.fallback[0])
	}
}

func TestResolveIP(t *testing.T) {
	r := NewResolver(config.DNSConfig{})
	ips, err := r.Resolve(context.Background(), "127.0.0.1")
	if err != nil {
		t.Fatalf("Resolve IP error: %v", err)
	}
	if len(ips) == 0 {
		t.Fatal("expected at least 1 IP")
	}
	if ips[0].String() != "127.0.0.1" {
		t.Errorf("expected 127.0.0.1, got %s", ips[0].String())
	}
}

func TestCacheSetGet(t *testing.T) {
	r := NewResolver(config.DNSConfig{})
	testIPs := []net.IP{net.ParseIP("127.0.0.1")}
	r.cacheSet("test.com", testIPs)
	ips, ok := r.cacheGet("test.com")
	if !ok {
		t.Fatal("expected cache hit")
	}
	if len(ips) == 0 {
		t.Fatal("expected cached IP")
	}
	if ips[0].String() != "127.0.0.1" {
		t.Errorf("expected 127.0.0.1, got %s", ips[0].String())
	}
}

func TestCacheMiss(t *testing.T) {
	r := NewResolver(config.DNSConfig{})
	_, ok := r.cacheGet("nonexistent.com")
	if ok {
		t.Error("expected cache miss for nonexistent domain")
	}
}
