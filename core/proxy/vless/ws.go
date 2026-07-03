package vless

import (
	"bufio"
	"fmt"
	"net"
	"net/http"
)

// wsConn 包装 WebSocket 升级后的底层连接
// 握手完成后，原始 TCP/TLS 连接可以直接用于数据传输
// VLESS over WebSocket 的数据是裸字节流（不做 WebSocket 帧封装）
type wsConn struct {
	net.Conn
}

// doWSUpgrade 执行 WebSocket 握手
func doWSUpgrade(conn net.Conn, host, path, wsKey string) error {
	req, _ := http.NewRequest("GET", "https://"+host+path, nil)
	req.Header.Set("Upgrade", "websocket")
	req.Header.Set("Connection", "Upgrade")
	req.Header.Set("Sec-WebSocket-Key", wsKey)
	req.Header.Set("Sec-WebSocket-Version", "13")
	req.Header.Set("Host", host)

	if err := req.Write(conn); err != nil {
		return fmt.Errorf("ws: write request: %w", err)
	}

	resp, err := http.ReadResponse(bufio.NewReader(conn), req)
	if err != nil {
		return fmt.Errorf("ws: read response: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 101 {
		return fmt.Errorf("ws: server returned %d, expected 101", resp.StatusCode)
	}
	return nil
}
