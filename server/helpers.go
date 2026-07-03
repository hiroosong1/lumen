package main

import (
	"crypto/md5"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"io"
	"net"
)

func cryptoMD5(data []byte) []byte {
	h := md5.Sum(data)
	return h[:]
}

func b64Decode(s string) ([]byte, error) {
	return base64.StdEncoding.DecodeString(s)
}

func logPrintf(format string, args ...interface{}) {
	fmt.Printf(format+"\n", args...)
}

// relay 双向转发
func relay(a, b io.ReadWriter) {
	done := make(chan struct{}, 2)
	go func() {
		io.Copy(a, b)
		done <- struct{}{}
	}()
	go func() {
		io.Copy(b, a)
		done <- struct{}{}
	}()
	<-done
}

// sha224Hex 返回 SHA224 的十六进制字符串
func sha224Hex(s string) string {
	h := sha256.Sum224([]byte(s))
	return hex.EncodeToString(h[:])
}

// parseVlessUUID 解析 UUID 字符串为 16 字节
func parseVlessUUID(s string) ([]byte, error) {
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

// readVlessAddr 从 VLESS 请求头中读取目标地址
func readVlessAddr(r io.Reader) (string, int, error) {
	// 跳过 version(1) + uuid(16) + addonLen(1)
	buf := make([]byte, 18)
	if _, err := io.ReadFull(r, buf); err != nil {
		return "", 0, err
	}
	addonLen := int(buf[17])
	if addonLen > 0 {
		addon := make([]byte, addonLen)
		if _, err := io.ReadFull(r, addon); err != nil {
			return "", 0, err
		}
	}
	// command(1)
	cmdBuf := make([]byte, 1)
	if _, err := io.ReadFull(r, cmdBuf); err != nil {
		return "", 0, err
	}
	// atyp(1) + addr
	atypBuf := make([]byte, 1)
	if _, err := io.ReadFull(r, atypBuf); err != nil {
		return "", 0, err
	}
	var host string
	switch atypBuf[0] {
	case 0x01:
		ipBuf := make([]byte, 4)
		if _, err := io.ReadFull(r, ipBuf); err != nil {
			return "", 0, err
		}
		host = net.IP(ipBuf).String()
	case 0x02:
		lenBuf := make([]byte, 1)
		if _, err := io.ReadFull(r, lenBuf); err != nil {
			return "", 0, err
		}
		domainBuf := make([]byte, int(lenBuf[0]))
		if _, err := io.ReadFull(r, domainBuf); err != nil {
			return "", 0, err
		}
		host = string(domainBuf)
	case 0x03:
		lenBuf := make([]byte, 1)
		if _, err := io.ReadFull(r, lenBuf); err != nil {
			return "", 0, err
		}
		domainBuf := make([]byte, int(lenBuf[0]))
		if _, err := io.ReadFull(r, domainBuf); err != nil {
			return "", 0, err
		}
		host = string(domainBuf)
	default:
		return "", 0, fmt.Errorf("unknown atyp: %d", atypBuf[0])
	}
	portBuf := make([]byte, 2)
	if _, err := io.ReadFull(r, portBuf); err != nil {
		return "", 0, err
	}
	port := int(portBuf[0])*256 + int(portBuf[1])
	return host, port, nil
}

// readTrojanAddr 从 Trojan 头中读取目标地址
func readTrojanAddr(r io.Reader, expectedHash string) (string, int, error) {
	// 读 56 字节 hash
	hashBuf := make([]byte, 56)
	if _, err := io.ReadFull(r, hashBuf); err != nil {
		return "", 0, err
	}
	if string(hashBuf) != expectedHash {
		return "", 0, fmt.Errorf("trojan: auth failed")
	}
	// CRLF
	crlf := make([]byte, 2)
	if _, err := io.ReadFull(r, crlf); err != nil {
		return "", 0, err
	}
	// command(1)
	cmd := make([]byte, 1)
	if _, err := io.ReadFull(r, cmd); err != nil {
		return "", 0, err
	}
	// atyp(1) + addr
	atyp := make([]byte, 1)
	if _, err := io.ReadFull(r, atyp); err != nil {
		return "", 0, err
	}
	var host string
	switch atyp[0] {
	case 0x01:
		ipBuf := make([]byte, 4)
		if _, err := io.ReadFull(r, ipBuf); err != nil {
			return "", 0, err
		}
		host = net.IP(ipBuf).String()
	case 0x03:
		lenBuf := make([]byte, 1)
		if _, err := io.ReadFull(r, lenBuf); err != nil {
			return "", 0, err
		}
		domainBuf := make([]byte, int(lenBuf[0]))
		if _, err := io.ReadFull(r, domainBuf); err != nil {
			return "", 0, err
		}
		host = string(domainBuf)
	case 0x04:
		ipBuf := make([]byte, 16)
		if _, err := io.ReadFull(r, ipBuf); err != nil {
			return "", 0, err
		}
		host = net.IP(ipBuf).String()
	default:
		return "", 0, fmt.Errorf("unknown atyp: %d", atyp[0])
	}
	portBuf := make([]byte, 2)
	if _, err := io.ReadFull(r, portBuf); err != nil {
		return "", 0, err
	}
	port := int(portBuf[0])*256 + int(portBuf[1])
	// CRLF
	if _, err := io.ReadFull(r, crlf); err != nil {
		return "", 0, err
	}
	return host, port, nil
}
