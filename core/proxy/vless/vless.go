package vless

import (
	"context"
	"crypto/tls"
	"encoding/binary"
	"fmt"
	"net"
	"time"

	"github.com/lumen/core/proxy"
)

type VlessConfig struct {
	Name    string
	Server  string
	Port    int
	UUID    string
	Flow    string
	TLS     bool
	SNI     string
	Network string // tcp, ws
	WsPath  string
	WsHost  string
}

type VlessDialer struct {
	name    string
	server  string
	port    int
	uuid    string
	flow    string
	tls     bool
	sni     string
	network string
	wsPath  string
	wsHost  string
}

func New(cfg VlessConfig) (proxy.Dialer, error) {
	return &VlessDialer{
		name:    cfg.Name,
		server:  cfg.Server,
		port:    cfg.Port,
		uuid:    cfg.UUID,
		flow:    cfg.Flow,
		tls:     cfg.TLS,
		sni:     cfg.SNI,
		network: cfg.Network,
		wsPath:  cfg.WsPath,
		wsHost:  cfg.WsHost,
	}, nil
}

func (v *VlessDialer) Dial(ctx context.Context, network, addr string) (net.Conn, error) {
	var conn net.Conn
	var err error

	dialer := &net.Dialer{Timeout: 15 * time.Second}

	// 底层 TCP 连接
	tcpConn, err := dialer.DialContext(ctx, "tcp", fmt.Sprintf("%s:%d", v.server, v.port))
	if err != nil {
		return nil, fmt.Errorf("vless: connect to server: %w", err)
	}
	conn = tcpConn

	// TLS 包装
	if v.tls {
		tlsConfig := &tls.Config{
			ServerName:         v.sni,
			InsecureSkipVerify: v.sni == "",
			MinVersion:         tls.VersionTLS12,
		}
		tlsConn := tls.Client(conn, tlsConfig)
		if err := tlsConn.HandshakeContext(ctx); err != nil {
			conn.Close()
			return nil, fmt.Errorf("vless: tls handshake: %w", err)
		}
		conn = tlsConn
	}

// WebSocket 升级
if v.network == "ws" {
	host := v.wsHost
	if host == "" {
		host = v.sni
		if host == "" {
			host = v.server
		}
	}
	wsPath := v.wsPath
	if wsPath == "" {
		wsPath = "/"
	}
	wsKey := generateWSKey()
	if err := doWSUpgrade(conn, host, wsPath, wsKey); err != nil {
		conn.Close()
		return nil, fmt.Errorf("vless: ws upgrade: %w", err)
	}
}

// 写入 VLESS 协议头
	if err := v.writeHeader(conn, addr); err != nil {
		conn.Close()
		return nil, fmt.Errorf("vless: write header: %w", err)
	}
	return conn, nil
}

func (v *VlessDialer) writeHeader(conn net.Conn, addr string) error {
	host, portStr, err := net.SplitHostPort(addr)
	if err != nil {
		return err
	}
	port := 0
	for _, c := range portStr {
		port = port*10 + int(c-'0')
	}

	uuidBytes, err := parseUUID(v.uuid)
	if err != nil {
		return err
	}

	buf := make([]byte, 0, 64)
	buf = append(buf, 0x00)       // version
	buf = append(buf, uuidBytes...)
	buf = append(buf, 0x00)       // addon length
	buf = append(buf, 0x01)       // command: TCP

	if ip := net.ParseIP(host); ip != nil {
		if ip4 := ip.To4(); ip4 != nil {
			buf = append(buf, 0x01)
			buf = append(buf, ip4...)
		} else {
			buf = append(buf, 0x02)
			buf = append(buf, ip...)
		}
	} else {
		buf = append(buf, 0x02)
		buf = append(buf, byte(len(host)))
		buf = append(buf, host...)
	}

	portBytes := make([]byte, 2)
	binary.BigEndian.PutUint16(portBytes, uint16(port))
	buf = append(buf, portBytes...)

	_, err = conn.Write(buf)
	return err
}

func (v *VlessDialer) Name() string { return v.name }
func (v *VlessDialer) Type() string { return "VLESS" }

func parseUUID(s string) ([]byte, error) {
	var hexStr string
	for _, c := range s {
		if c != '-' {
			hexStr += string(c)
		}
	}
	if len(hexStr) != 32 {
		return nil, fmt.Errorf("invalid uuid length")
	}
	result := make([]byte, 16)
	for i := 0; i < 16; i++ {
		var b byte
		for j := 0; j < 2; j++ {
			c := hexStr[i*2+j]
			switch {
			case c >= '0' && c <= '9':
				b = b*16 + (c - '0')
			case c >= 'a' && c <= 'f':
				b = b*16 + (c - 'a' + 10)
			case c >= 'A' && c <= 'F':
				b = b*16 + (c - 'A' + 10)
			}
		}
		result[i] = b
	}
	return result, nil
}

func generateWSKey() string {
	const chars = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, 16)
	for i := range b {
		b[i] = chars[i%len(chars)]
	}
	return string(b)
}
