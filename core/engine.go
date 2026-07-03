package core

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/lumen/core/config"
	"github.com/lumen/core/dns"
	"github.com/lumen/core/route"
)

// Engine 是 Lumen 代理核心引擎
type Engine struct {
	cfg      *config.Config
	router   *route.Router
	resolver *dns.Resolver
	listener net.Listener
	running  atomic.Bool
	mu       sync.Mutex
	stats    Stats
}

type Stats struct {
	Upload   int64
	Download int64
	Connects int64
}

func NewEngine(cfg *config.Config) (*Engine, error) {
	router, err := route.NewRouter(cfg)
	if err != nil {
		return nil, fmt.Errorf("create router: %w", err)
	}
	resolver := dns.NewResolver(cfg.DNS)
	return &Engine{cfg: cfg, router: router, resolver: resolver}, nil
}

func (e *Engine) Start() error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.running.Load() {
		return fmt.Errorf("engine already running")
	}
	addr := fmt.Sprintf(":%d", e.cfg.Port)
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("listen on %s: %w", addr, err)
	}
	e.listener = ln
	e.running.Store(true)
	go e.acceptLoop()
	return nil
}

func (e *Engine) Stop() {
	e.mu.Lock()
	defer e.mu.Unlock()
	if !e.running.Load() {
		return
	}
	e.running.Store(false)
	if e.listener != nil {
		e.listener.Close()
	}
}

func (e *Engine) acceptLoop() {
	for e.running.Load() {
		conn, err := e.listener.Accept()
		if err != nil {
			if e.running.Load() {
				fmt.Printf("accept error: %v\n", err)
			}
			continue
		}
		go e.handleConn(conn)
	}
}

// handleConn 处理每条连接，自动识别 SOCKS5 / HTTP 代理
func (e *Engine) handleConn(conn net.Conn) {
	defer conn.Close()
	atomic.AddInt64(&e.stats.Connects, 1)

	buf := make([]byte, 1)
	if _, err := conn.Read(buf); err != nil {
		return
	}

	var target string
	var err error
	var prelude []byte // HTTP 明文请求需要转发给 remote 的数据

	if buf[0] == 0x05 {
		target, err = e.handleSocks5(conn, buf[0])
	} else {
		target, prelude, err = e.handleHTTP(conn, buf[0])
	}
	if err != nil {
		return
	}

	dialer, err := e.router.Route(context.Background(), "tcp", target)
	if err != nil {
		return
	}
	remote, err := dialer.Dial(context.Background(), "tcp", target)
	if err != nil {
		return
	}
	defer remote.Close()

	if len(prelude) > 0 {
		remote.Write(prelude)
	}
	e.relay(conn, remote)
}

func (e *Engine) handleSocks5(conn net.Conn, first byte) (string, error) {
	buf := make([]byte, 256)
	if _, err := conn.Read(buf[:1]); err != nil {
		return "", err
	}
	nmethods := int(buf[0])
	if _, err := conn.Read(buf[:nmethods]); err != nil {
		return "", err
	}
	conn.Write([]byte{0x05, 0x00})

	req := make([]byte, 4)
	if _, err := conn.Read(req[1:]); err != nil {
		return "", err
	}

	var host string
	switch req[3] {
	case 0x01:
		ipBuf := make([]byte, 4)
		conn.Read(ipBuf)
		host = net.IP(ipBuf).String()
	case 0x03:
		lenBuf := make([]byte, 1)
		conn.Read(lenBuf)
		domainBuf := make([]byte, int(lenBuf[0]))
		conn.Read(domainBuf)
		host = string(domainBuf)
	case 0x04:
		ipBuf := make([]byte, 16)
		conn.Read(ipBuf)
		host = net.IP(ipBuf).String()
	}
	portBuf := make([]byte, 2)
	conn.Read(portBuf)
	port := int(portBuf[0])*256 + int(portBuf[1])
	target := fmt.Sprintf("%s:%d", host, port)
	conn.Write([]byte{0x05, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00})
	return target, nil
}

func (e *Engine) handleHTTP(conn net.Conn, first byte) (string, []byte, error) {
	buf := make([]byte, 4096)
	buf[0] = first
	n, err := conn.Read(buf[1:])
	if err != nil {
		return "", nil, err
	}
	header := string(buf[:n+1])
	lines := strings.Split(header, "\r\n")
	if len(lines) == 0 {
		return "", nil, fmt.Errorf("invalid http")
	}
	parts := strings.Fields(lines[0])
	if len(parts) < 2 {
		return "", nil, fmt.Errorf("invalid http request line")
	}
	method := parts[0]
	target := parts[1]

	if method == "CONNECT" {
		conn.Write([]byte("HTTP/1.1 200 Connection Established\r\n\r\n"))
		return target, nil, nil
	}

	u, err := url.Parse(target)
	if err != nil {
		return "", nil, err
	}
	host := u.Host
	if !strings.Contains(host, ":") {
		host += ":80"
	}

	// 重写请求行，去掉代理前缀
	newReq := method + " " + u.Path
	if u.RawQuery != "" {
		newReq += "?" + u.RawQuery
	}
	if len(parts) >= 3 {
		newReq += " " + parts[2]
	}
	newReq += "\r\n"
	for i := 1; i < len(lines); i++ {
		newReq += lines[i] + "\r\n"
	}
	newReq += "\r\n"

	return host, []byte(newReq), nil
}

func (e *Engine) relay(a, b io.ReadWriter) {
	done := make(chan struct{}, 2)
	go func() {
		n, _ := io.Copy(a, b)
		atomic.AddInt64(&e.stats.Download, n)
		done <- struct{}{}
	}()
	go func() {
		n, _ := io.Copy(b, a)
		atomic.AddInt64(&e.stats.Upload, n)
		done <- struct{}{}
	}()
	<-done
}

func (e *Engine) GetStats() Stats {
	return Stats{
		Upload:   atomic.LoadInt64(&e.stats.Upload),
		Download: atomic.LoadInt64(&e.stats.Download),
		Connects: atomic.LoadInt64(&e.stats.Connects),
	}
}

func (e *Engine) GetRouter() *route.Router {
	return e.router
}
