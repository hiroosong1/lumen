package dns

import (
	"context"
	"fmt"
	"net"
	"sync"
	"time"

	"github.com/lumen/core/config"
)

// Resolver 支持分流解析的 DNS 解析器
type Resolver struct {
	defaultNS  []string
	nameserver []string
	fallback   []string
	cache      *dnsCache
}

type dnsCache struct {
	mu    sync.RWMutex
	store map[string]cacheEntry
}

type cacheEntry struct {
	ips     []net.IP
	expires time.Time
}

func NewResolver(cfg config.DNSConfig) *Resolver {
	r := &Resolver{
		defaultNS:  cfg.DefaultNS,
		nameserver: cfg.Nameserver,
		fallback:   cfg.Fallback,
		cache:      &dnsCache{store: make(map[string]cacheEntry)},
	}
	if len(r.defaultNS) == 0 {
		r.defaultNS = []string{"223.5.5.5"}
	}
	if len(r.nameserver) == 0 {
		r.nameserver = []string{"https://doh.pub/dns-query", "https://dns.google/dns-query"}
	}
	if len(r.fallback) == 0 {
		r.fallback = []string{"tls://8.8.8.8:853", "tls://1.1.1.1:853"}
	}
	return r
}

func (r *Resolver) Resolve(ctx context.Context, host string) ([]net.IP, error) {
	if ip := net.ParseIP(host); ip != nil {
		return []net.IP{ip}, nil
	}
	if ips, ok := r.cacheGet(host); ok {
		return ips, nil
	}
	ips, err := r.query(ctx, host, r.nameserver)
	if err == nil && len(ips) > 0 {
		r.cacheSet(host, ips)
		return ips, nil
	}
	ips, err = r.query(ctx, host, r.fallback)
	if err != nil {
		return nil, fmt.Errorf("dns: resolve %s: %w", host, err)
	}
	r.cacheSet(host, ips)
	return ips, nil
}

func (r *Resolver) query(ctx context.Context, host string, servers []string) ([]net.IP, error) {
	resolver := &net.Resolver{
		PreferGo: true,
		Dial: func(ctx context.Context, network, addr string) (net.Conn, error) {
			d := &net.Dialer{Timeout: 5 * time.Second}
			return d.DialContext(ctx, network, servers[0])
		},
	}
	return resolver.LookupIP(ctx, "ip", host)
}

func (r *Resolver) cacheGet(host string) ([]net.IP, bool) {
	r.cache.mu.RLock()
	defer r.cache.mu.RUnlock()
	entry, ok := r.cache.store[host]
	if !ok || time.Now().After(entry.expires) {
		return nil, false
	}
	return entry.ips, true
}

func (r *Resolver) cacheSet(host string, ips []net.IP) {
	r.cache.mu.Lock()
	defer r.cache.mu.Unlock()
	r.cache.store[host] = cacheEntry{ips: ips, expires: time.Now().Add(5 * time.Minute)}
}
