package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"sync"
	"syscall"

	"gopkg.in/yaml.v3"
)

func main() {
	configPath := flag.String("c", "config.yaml", "config file path")
	flag.Parse()

	cfg, err := LoadConfig(*configPath)
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	srv := NewServer(cfg)
	if err := srv.Start(); err != nil {
		log.Fatalf("start server: %v", err)
	}

	fmt.Printf("Lumen Server started:\n  SS:     0.0.0.0:%d (%s)\n  VLESS:  0.0.0.0:%d\n  Trojan: 0.0.0.0:%d\n",
		cfg.Shadowsocks.Port, cfg.Shadowsocks.Cipher,
		cfg.VLESS.Port, cfg.Trojan.Port)
	fmt.Println("Press Ctrl+C to stop")

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	<-sigCh

	srv.Stop()
	fmt.Println("Server stopped")
}

// ---------------------------------------------------------------------------
// 配置
// ---------------------------------------------------------------------------

type ServerConfig struct {
	Shadowsocks SSConfig     `yaml:"shadowsocks"`
	VLESS       VlessConfig  `yaml:"vless"`
	Trojan      TrojanConfig `yaml:"trojan"`
}

type SSConfig struct {
	Port     int    `yaml:"port"`
	Cipher   string `yaml:"cipher"`
	Password string `yaml:"password"`
}

type VlessConfig struct {
	Port      int       `yaml:"port"`
	UUID      string    `yaml:"uuid"`
	Flow      string    `yaml:"flow"`
	TLS       TLSConfig `yaml:"tls"`
	WebSocket WSConfig  `yaml:"websocket"`
}

type TrojanConfig struct {
	Port     int       `yaml:"port"`
	Password string    `yaml:"password"`
	TLS      TLSConfig `yaml:"tls"`
}

type TLSConfig struct {
	Cert string `yaml:"cert"`
	Key  string `yaml:"key"`
}

type WSConfig struct {
	Enable bool   `yaml:"enable"`
	Path   string `yaml:"path"`
	Host   string `yaml:"host"`
}

func LoadConfig(path string) (*ServerConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	cfg := &ServerConfig{}
	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, err
	}
	if cfg.Shadowsocks.Port == 0 {
		cfg.Shadowsocks.Port = 8388
	}
	if cfg.Shadowsocks.Cipher == "" {
		cfg.Shadowsocks.Cipher = "chacha20-ietf-poly1305"
	}
	if cfg.VLESS.Port == 0 {
		cfg.VLESS.Port = 443
	}
	if cfg.Trojan.Port == 0 {
		cfg.Trojan.Port = 8443
	}
	return cfg, nil
}

// ---------------------------------------------------------------------------
// Server
// ---------------------------------------------------------------------------

type Server struct {
	cfg       *ServerConfig
	listeners []netListener
	mu        sync.Mutex
}

type netListener interface {
	Close() error
}

func NewServer(cfg *ServerConfig) *Server {
	return &Server{cfg: cfg}
}

func (s *Server) Start() error {
	// Shadowsocks
	ssLn, err := s.startShadowsocks()
	if err != nil {
		return fmt.Errorf("start ss: %w", err)
	}
	if ssLn != nil {
		s.listeners = append(s.listeners, ssLn)
	}

	// VLESS
	vlessLn, err := s.startVLESS()
	if err != nil {
		return fmt.Errorf("start vless: %w", err)
	}
	if vlessLn != nil {
		s.listeners = append(s.listeners, vlessLn)
	}

	// Trojan
	trojanLn, err := s.startTrojan()
	if err != nil {
		return fmt.Errorf("start trojan: %w", err)
	}
	if trojanLn != nil {
		s.listeners = append(s.listeners, trojanLn)
	}

	return nil
}

func (s *Server) Stop() {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, ln := range s.listeners {
		ln.Close()
	}
}
