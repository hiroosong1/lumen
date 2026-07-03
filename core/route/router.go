package route

import (
	"context"
	"fmt"
	"net"
	"strings"
	"sync"

	"github.com/lumen/core/config"
	"github.com/lumen/core/proxy"
	"github.com/lumen/core/proxy/ss"
	"github.com/lumen/core/proxy/trojan"
	"github.com/lumen/core/proxy/vless"
)

// Router 根据规则将流量路由到不同代理
type Router struct {
	proxies map[string]proxy.Dialer
	groups  map[string]*ProxyGroup
	rules   []Rule
	mode    string
	mu      sync.RWMutex
}

type ProxyGroup struct {
	Name    string
	Type    string // select, url-test, fallback
	Now     string
	Members []proxy.Dialer
}

type Rule struct {
	Type   string // domain, domain-suffix, domain-keyword, ip-cidr, geoip, port, match
	Value  string
	Target string
}

func NewRouter(cfg *config.Config) (*Router, error) {
	r := &Router{
		proxies: make(map[string]proxy.Dialer),
		groups:  make(map[string]*ProxyGroup),
		mode:    cfg.Mode,
	}
	r.proxies["DIRECT"] = &proxy.DirectDialer{}
	r.proxies["REJECT"] = &proxy.RejectDialer{}

	for _, p := range cfg.Proxies {
		d, err := createDialer(p)
		if err != nil {
			return nil, fmt.Errorf("create dialer %s: %w", p.Name, err)
		}
		r.proxies[p.Name] = d
	}

	for _, g := range cfg.ProxyGroups {
		pg := &ProxyGroup{Name: g.Name, Type: g.Type}
		for _, name := range g.Proxies {
			if d, ok := r.proxies[name]; ok {
				pg.Members = append(pg.Members, d)
				if pg.Now == "" {
					pg.Now = name
				}
			}
		}
		r.groups[g.Name] = pg
	}

	for _, ruleStr := range cfg.Rules {
		rule, err := parseRule(ruleStr)
		if err != nil {
			continue
		}
		r.rules = append(r.rules, rule)
	}
	return r, nil
}

func (r *Router) Route(ctx context.Context, network, addr string) (proxy.Dialer, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if r.mode == "global" {
		for _, g := range r.groups {
			return r.selectDialer(g), nil
		}
	}

	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		host = addr
	}

	for _, rule := range r.rules {
		if matchRule(rule, host) {
			return r.getDialer(rule.Target), nil
		}
	}

	// 默认: 第一个代理组或直连
	for _, g := range r.groups {
		return r.selectDialer(g), nil
	}
	return r.proxies["DIRECT"], nil
}

func (r *Router) getDialer(name string) proxy.Dialer {
	if d, ok := r.proxies[name]; ok {
		return d
	}
	if g, ok := r.groups[name]; ok {
		return r.selectDialer(g)
	}
	return r.proxies["DIRECT"]
}

func (r *Router) selectDialer(g *ProxyGroup) proxy.Dialer {
	if len(g.Members) == 0 {
		return r.proxies["DIRECT"]
	}
	return g.Members[0]
}

func (r *Router) SelectGroup(group, proxyName string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if g, ok := r.groups[group]; ok {
		g.Now = proxyName
	}
}

func (r *Router) GetGroups() []*ProxyGroup {
	r.mu.RLock()
	defer r.mu.RUnlock()
	groups := make([]*ProxyGroup, 0, len(r.groups))
	for _, g := range r.groups {
		groups = append(groups, g)
	}
	return groups
}

func createDialer(p config.Proxy) (proxy.Dialer, error) {
	switch p.Type {
	case "ss":
		return ss.New(p.Name, p.Server, p.Port, p.Cipher, p.Password)
	case "vless":
		return vless.New(vless.VlessConfig{
			Name: p.Name, Server: p.Server, Port: p.Port,
			UUID: p.UUID, Flow: p.Flow, TLS: p.TLS, SNI: p.SNI,
			Network: p.Network, WsPath: p.WsPath, WsHost: p.WsHost,
		})
	case "trojan":
		return trojan.New(p.Name, p.Server, p.Port, p.Password, p.SNI, p.TLS)
	default:
		return &proxy.DirectDialer{}, nil
	}
}

func matchRule(rule Rule, host string) bool {
	switch rule.Type {
	case "domain":
		return host == rule.Value
	case "domain-suffix":
		return host == rule.Value || strings.HasSuffix(host, "."+rule.Value)
	case "domain-keyword":
		return strings.Contains(host, rule.Value)
	case "match":
		return true
	default:
		return false
	}
}

func parseRule(s string) (Rule, error) {
	parts := strings.Split(s, ",")
	if len(parts) < 2 {
		return Rule{}, fmt.Errorf("invalid rule: %s", s)
	}
	ruleType := strings.TrimSpace(parts[0])
	if ruleType == "match" {
		return Rule{Type: "match", Target: strings.TrimSpace(parts[1])}, nil
	}
	if len(parts) < 3 {
		return Rule{}, fmt.Errorf("invalid rule: %s", s)
	}
	return Rule{
		Type:   ruleType,
		Value:  strings.TrimSpace(parts[1]),
		Target: strings.TrimSpace(parts[2]),
	}, nil
}
