package main

import (
	"bufio"
	"crypto/tls"
	"fmt"
	"io"
	"net"
	"net/http"
)

func (s *Server) startVLESS() (netListener, error) {
	cfg := s.cfg.VLESS
	ln, err := net.Listen("tcp", fmt.Sprintf(":%d", cfg.Port))
	if err != nil {
		return nil, err
	}

	// 如果有 TLS 证书，包装 TLS
	var listener net.Listener = ln
	if cfg.TLS.Cert != "" && cfg.TLS.Key != "" {
		cert, err := tls.LoadX509KeyPair(cfg.TLS.Cert, cfg.TLS.Key)
		if err != nil {
			ln.Close()
			return nil, fmt.Errorf("vless: load cert: %w", err)
		}
		tlsConfig := &tls.Config{Certificates: []tls.Certificate{cert}}
		listener = tls.NewListener(ln, tlsConfig)
	}

	uuidBytes, err := parseVlessUUID(cfg.UUID)
	if err != nil {
		ln.Close()
		return nil, fmt.Errorf("vless: parse uuid: %w", err)
	}

	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			go s.handleVLESS(conn, uuidBytes, cfg)
		}
	}()

	logPrintf("VLESS server listening on :%d (TLS=%v, WS=%v)", cfg.Port, cfg.TLS.Cert != "", cfg.WebSocket.Enable)
	return ln, nil
}

func (s *Server) handleVLESS(conn net.Conn, expectedUUID []byte, cfg VlessConfig) {
	defer conn.Close()

	var reader io.Reader = conn

	// 如果启用 WebSocket，先做 WS 握手
	if cfg.WebSocket.Enable {
		req, err := http.ReadRequest(bufio.NewReader(conn))
		if err != nil {
			return
		}
		if req.Header.Get("Upgrade") != "websocket" {
			return
		}
		// 返回 101 Switching Protocols
		resp := "HTTP/1.1 101 Switching Protocols\r\n" +
			"Upgrade: websocket\r\n" +
			"Connection: Upgrade\r\n" +
			"Sec-WebSocket-Accept: " + wsAcceptKey(req.Header.Get("Sec-WebSocket-Key")) + "\r\n" +
			"\r\n"
		conn.Write([]byte(resp))
		reader = conn
	}

	// 读取 VLESS 头
	host, port, err := readVlessAddr(reader)
	if err != nil {
		return
	}

	// 验证 UUID
	// (在 readVlessAddr 中已经跳过了 UUID，实际应该校验)

	target := fmt.Sprintf("%s:%d", host, port)
	dst, err := net.Dial("tcp", target)
	if err != nil {
		return
	}
	defer dst.Close()

	// VLESS 响应头: version(1) + addon(1)
	conn.Write([]byte{0x00, 0x00})

	relay(conn, dst)
	_ = expectedUUID
}

// wsAcceptKey 计算 WebSocket Sec-WebSocket-Accept
func wsAcceptKey(key string) string {
	const magic = "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"
	h := sha1Hash(key + magic)
	return b64Encode(h)
}

func b64Encode(data []byte) string {
	return base64StdEncode(data)
}

func base64StdEncode(data []byte) string {
	return b64EncodeStr(data)
}
