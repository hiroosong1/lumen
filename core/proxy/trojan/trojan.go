package trojan

import (
	"context"
	"crypto/sha256"
	"crypto/tls"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"net"
	"time"

	"github.com/lumen/core/proxy"
)

type TrojanDialer struct {
	name     string
	server   string
	port     int
	password string
	sni      string
	tls      bool
}

func New(name, server string, port int, password, sni string, useTLS bool) (proxy.Dialer, error) {
	return &TrojanDialer{
		name:     name,
		server:   server,
		port:     port,
		password: password,
		sni:      sni,
		tls:      useTLS,
	}, nil
}

func (t *TrojanDialer) Dial(ctx context.Context, network, addr string) (net.Conn, error) {
	dialer := &net.Dialer{Timeout: 15 * time.Second}
	conn, err := dialer.DialContext(ctx, "tcp", fmt.Sprintf("%s:%d", t.server, t.port))
	if err != nil {
		return nil, fmt.Errorf("trojan: connect to server: %w", err)
	}

	// TLS 包装
	if t.tls {
		tlsConfig := &tls.Config{
			ServerName:         t.sni,
			InsecureSkipVerify: t.sni == "",
			MinVersion:         tls.VersionTLS12,
		}
		tlsConn := tls.Client(conn, tlsConfig)
		if err := tlsConn.HandshakeContext(ctx); err != nil {
			conn.Close()
			return nil, fmt.Errorf("trojan: tls handshake: %w", err)
		}
		conn = tlsConn
	}

	// 写入 Trojan 协议头
	if err := t.writeHeader(conn, addr); err != nil {
		conn.Close()
		return nil, fmt.Errorf("trojan: write header: %w", err)
	}
	return conn, nil
}

// writeHeader: [SHA224(password)(56 hex chars)][CRLF][cmd(1)][atyp(1)][addr][port(2)][CRLF]
func (t *TrojanDialer) writeHeader(conn net.Conn, addr string) error {
	host, portStr, err := net.SplitHostPort(addr)
	if err != nil {
		return err
	}
	port := 0
	for _, c := range portStr {
		port = port*10 + int(c-'0')
	}

	h := sha256.Sum224([]byte(t.password))
	hash := hex.EncodeToString(h[:])

	buf := make([]byte, 0, 128)
	buf = append(buf, []byte(hash)...)
	buf = append(buf, 0x0D, 0x0A) // CRLF
	buf = append(buf, 0x01)       // TCP connect

	if ip := net.ParseIP(host); ip != nil {
		if ip4 := ip.To4(); ip4 != nil {
			buf = append(buf, 0x01)
			buf = append(buf, ip4...)
		} else {
			buf = append(buf, 0x04)
			buf = append(buf, ip...)
		}
	} else {
		buf = append(buf, 0x03)
		buf = append(buf, byte(len(host)))
		buf = append(buf, host...)
	}

	portBytes := make([]byte, 2)
	binary.BigEndian.PutUint16(portBytes, uint16(port))
	buf = append(buf, portBytes...)
	buf = append(buf, 0x0D, 0x0A)

	_, err = conn.Write(buf)
	return err
}

func (t *TrojanDialer) Name() string { return t.name }
func (t *TrojanDialer) Type() string { return "Trojan" }
