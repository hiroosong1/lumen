package config

import (
	"os"
	"sync"

	"gopkg.in/yaml.v3"
)

// Config 是整个 Lumen 代理软件的核心配置结构
type Config struct {
	Mode        string       `yaml:"mode"`        // rule, global, direct
	Port        int          `yaml:"port"`        // 本地 HTTP/SOCKS 混合代理端口
	RedirPort   int          `yaml:"redir-port"`  // 透明代理端口
	TUN         TUNConfig    `yaml:"tun"`
	DNS         DNSConfig    `yaml:"dns"`
	Proxies     []Proxy      `yaml:"proxies"`
	ProxyGroups []ProxyGroup `yaml:"proxy-groups"`
	Rules       []string     `yaml:"rules"`
}

type TUNConfig struct {
	Enable    bool     `yaml:"enable"`
	Device    string   `yaml:"device"`
	Stack     string   `yaml:"stack"` // system, gvisor
	DNSHijack []string `yaml:"dns-hijack"`
}

type DNSConfig struct {
	Enable         bool           `yaml:"enable"`
	Listen         string         `yaml:"listen"`
	DefaultNS      []string       `yaml:"default-nameserver"`
	Nameserver     []string       `yaml:"nameserver"`
	Fallback       []string       `yaml:"fallback"`
	FallbackFilter FallbackFilter `yaml:"fallback-filter"`
}

type FallbackFilter struct {
	GeoIP     bool     `yaml:"geoip"`
	GeoIPCode string   `yaml:"geoip-code"`
	IPCIDR    []string `yaml:"ipcidr"`
	Domain    []string `yaml:"domain"`
}

type Proxy struct {
	Name     string `yaml:"name"`
	Type     string `yaml:"type"` // ss, vless, trojan
	Server   string `yaml:"server"`
	Port     int    `yaml:"port"`
	Cipher   string `yaml:"cipher"`
	Password string `yaml:"password"`
	UUID     string `yaml:"uuid"`
	Flow     string `yaml:"flow"`
	TLS      bool   `yaml:"tls"`
	SNI      string `yaml:"sni"`
	Network  string `yaml:"network"` // ws, tcp
	WsPath   string `yaml:"ws-path"`
	WsHost   string `yaml:"ws-host"`
}

type ProxyGroup struct {
	Name      string   `yaml:"name"`
	Type      string   `yaml:"type"` // select, url-test, fallback
	Proxies   []string `yaml:"proxies"`
	URL       string   `yaml:"url"`
	Interval  int      `yaml:"interval"`
}

var (
	current *Config
	mu      sync.RWMutex
)

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	c := &Config{}
	if err := yaml.Unmarshal(data, c); err != nil {
		return nil, err
	}
	applyDefaults(c)
	mu.Lock()
	current = c
	mu.Unlock()
	return c, nil
}

func Current() *Config {
	mu.RLock()
	defer mu.RUnlock()
	return current
}

func Update(c *Config) {
	mu.Lock()
	current = c
	mu.Unlock()
}

// FromYAML 从 YAML 字符串解析配置（供移动端使用）
func FromYAML(s string) (*Config, error) {
	c := &Config{}
	if err := yaml.Unmarshal([]byte(s), c); err != nil {
		return nil, err
	}
	applyDefaults(c)
	Update(c)
	return c, nil
}

func applyDefaults(c *Config) {
	if c.Mode == "" {
		c.Mode = "rule"
	}
	if c.Port == 0 {
		c.Port = 7890
	}
}
