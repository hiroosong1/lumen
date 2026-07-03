package main

import (
	"crypto/aes"
	"crypto/cipher"
	"encoding/binary"
	"fmt"
	"io"
	"net"

	"golang.org/x/crypto/chacha20poly1305"
)

func (s *Server) startShadowsocks() (netListener, error) {
	cfg := s.cfg.Shadowsocks
	ln, err := net.Listen("tcp", fmt.Sprintf(":%d", cfg.Port))
	if err != nil {
		return nil, err
	}

	keyLen := ssKeyLen(cfg.Cipher)
	key := ssDeriveKey(cfg.Password, keyLen, cfg.Cipher)

	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			go s.handleSS(conn, cfg.Cipher, key)
		}
	}()

	logPrintf("SS server listening on :%d (%s)", cfg.Port, cfg.Cipher)
	return ln, nil
}

func (s *Server) handleSS(conn net.Conn, cipherName string, key []byte) {
	defer conn.Close()

	saltLen := ssSaltLen(cipherName)
	salt := make([]byte, saltLen)
	if _, err := io.ReadFull(conn, salt); err != nil {
		return
	}

	aead, err := ssAEAD(cipherName, key)
	if err != nil {
		return
	}

	dec := newSSDecConn(conn, aead, salt)

	// 读取目标地址
	host, port, err := readSSAddr(dec)
	if err != nil {
		return
	}

	target := fmt.Sprintf("%s:%d", host, port)
	dst, err := net.Dial("tcp", target)
	if err != nil {
		return
	}
	defer dst.Close()

	// 双向转发: 客户端 -> dec -> 目标
	// 目标 -> enc -> 客户端
	enc := newSSEncConn(conn, aead, salt)

	go io.Copy(dst, dec)
	io.Copy(enc, dst)
}

// --- SS AEAD helpers ---

func ssKeyLen(c string) int {
	switch c {
	case "aes-128-gcm", "2022-blake3-aes-128-gcm":
		return 16
	default:
		return 32
	}
}

func ssSaltLen(c string) int {
	switch c {
	case "aes-128-gcm", "2022-blake3-aes-128-gcm":
		return 16
	default:
		return 32
	}
}

func ssDeriveKey(password string, keyLen int, cipherName string) []byte {
	// legacy: EVP_BytesToKey(MD5)
	if cipherName != "2022-blake3-aes-128-gcm" && cipherName != "2022-blake3-aes-256-gcm" {
		return evpBytesToKey([]byte(password), keyLen)
	}
	// SS-2022: key = base64 decode
	b, err := base64StdDecode(password)
	if err != nil {
		return evpBytesToKey([]byte(password), keyLen)
	}
	if len(b) != keyLen {
		return evpBytesToKey([]byte(password), keyLen)
	}
	return b
}

func ssAEAD(cipherName string, key []byte) (cipher.AEAD, error) {
	switch cipherName {
	case "chacha20-ietf-poly1305":
		return chacha20poly1305.New(key)
	case "aes-128-gcm", "aes-256-gcm", "2022-blake3-aes-128-gcm", "2022-blake3-aes-256-gcm":
		block, err := aes.NewCipher(key)
		if err != nil {
			return nil, err
		}
		return cipher.NewGCM(block)
	default:
		return nil, fmt.Errorf("unsupported cipher: %s", cipherName)
	}
}

func readSSAddr(r io.Reader) (string, int, error) {
	addrTypeBuf := make([]byte, 1)
	if _, err := io.ReadFull(r, addrTypeBuf); err != nil {
		return "", 0, err
	}
	var host string
	switch addrTypeBuf[0] {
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
		return "", 0, fmt.Errorf("unknown addr type: %d", addrTypeBuf[0])
	}
	portBuf := make([]byte, 2)
	if _, err := io.ReadFull(r, portBuf); err != nil {
		return "", 0, err
	}
	port := int(binary.BigEndian.Uint16(portBuf))
	return host, port, nil
}

// --- SS AEAD stream conn (server side) ---

type ssAEADConn struct {
	conn     net.Conn
	aead     cipher.AEAD
	nonce    []byte
	readBuf  []byte
	readPos  int
}

func newSSDecConn(conn net.Conn, aead cipher.AEAD, salt []byte) *ssAEADConn {
	c := &ssAEADConn{conn: conn, aead: aead, nonce: make([]byte, aead.NonceSize())}
	copy(c.nonce, salt)
	return c
}

func newSSEncConn(conn net.Conn, aead cipher.AEAD, salt []byte) *ssAEADConn {
	c := &ssAEADConn{conn: conn, aead: aead, nonce: make([]byte, aead.NonceSize())}
	copy(c.nonce, salt)
	// 加密端 nonce 从 salt 开始递增
	return c
}

func (c *ssAEADConn) incNonce() {
	for i := len(c.nonce) - 1; i >= 0; i-- {
		if c.nonce[i] < 0xFF {
			c.nonce[i]++
			return
		}
		c.nonce[i] = 0
	}
}

func (c *ssAEADConn) Read(p []byte) (int, error) {
	if c.readPos < len(c.readBuf) {
		n := copy(p, c.readBuf[c.readPos:])
		c.readPos += n
		return n, nil
	}
	tag := c.aead.Overhead()
	encLen := make([]byte, 2+tag)
	if _, err := io.ReadFull(c.conn, encLen); err != nil {
		return 0, err
	}
	lenPlain, err := c.aead.Open(nil, c.nonce, encLen, nil)
	if err != nil {
		return 0, err
	}
	c.incNonce()
	payloadLen := int(binary.BigEndian.Uint16(lenPlain))
	if payloadLen == 0 {
		return 0, nil
	}
	encPayload := make([]byte, payloadLen+tag)
	if _, err := io.ReadFull(c.conn, encPayload); err != nil {
		return 0, err
	}
	payload, err := c.aead.Open(nil, c.nonce, encPayload, nil)
	if err != nil {
		return 0, err
	}
	c.incNonce()
	c.readBuf = payload
	c.readPos = 0
	n := copy(p, payload)
	c.readPos = n
	return n, nil
}

func (c *ssAEADConn) Write(p []byte) (int, error) {
	const chunk = 0xFFFF
	written := 0
	for len(p) > 0 {
		n := len(p)
		if n > chunk {
			n = chunk
		}
		data := p[:n]
		buf := make([]byte, 2+n+2*c.aead.Overhead())
		binary.BigEndian.PutUint16(buf[:2], uint16(n))
		c.aead.Seal(buf[2:2], c.nonce, buf[:2], nil)
		c.incNonce()
		c.aead.Seal(buf[2+c.aead.Overhead():2+c.aead.Overhead()], c.nonce, data, nil)
		c.incNonce()
		if _, err := c.conn.Write(buf); err != nil {
			return written, err
		}
		written += n
		p = p[n:]
	}
	return written, nil
}

// --- key derivation helpers ---

func evpBytesToKey(password []byte, keyLen int) []byte {
	const md5Len = 16
	count := (keyLen + md5Len - 1) / md5Len
	var derived []byte
	var h []byte
	for i := 0; i < count; i++ {
		if i == 0 {
			h = md5Hash(password)
		} else {
			h = md5Hash(append(h, password...))
		}
		derived = append(derived, h...)
	}
	return derived[:keyLen]
}

func md5Hash(data []byte) []byte {
	return cryptoMD5(data)
}

func base64StdDecode(s string) ([]byte, error) {
	return b64Decode(s)
}
