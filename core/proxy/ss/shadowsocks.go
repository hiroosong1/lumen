package ss

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"time"

	"github.com/lumen/core/proxy"
	"golang.org/x/crypto/chacha20poly1305"
)

// ---------------------------------------------------------------------------
// AEAD 加密辅助
// ---------------------------------------------------------------------------

func aeadCipher(cipherName string, key []byte) (cipher.AEAD, error) {
	switch cipherName {
	case "chacha20-ietf-poly1305":
		if len(key) != 32 {
			return nil, fmt.Errorf("chacha20: key must be 32 bytes, got %d", len(key))
		}
		return chacha20poly1305.New(key)
	case "aes-128-gcm":
		if len(key) != 16 {
			return nil, fmt.Errorf("aes-128-gcm: key must be 16 bytes, got %d", len(key))
		}
		block, err := aes.NewCipher(key)
		if err != nil {
			return nil, err
		}
		return cipher.NewGCM(block)
	case "aes-256-gcm":
		if len(key) != 32 {
			return nil, fmt.Errorf("aes-256-gcm: key must be 32 bytes, got %d", len(key))
		}
		block, err := aes.NewCipher(key)
		if err != nil {
			return nil, err
		}
		return cipher.NewGCM(block)
	case "2022-blake3-aes-128-gcm":
		if len(key) != 16 {
			return nil, fmt.Errorf("2022-aes-128: key must be 16 bytes, got %d", len(key))
		}
		block, err := aes.NewCipher(key)
		if err != nil {
			return nil, err
		}
		return cipher.NewGCM(block)
	case "2022-blake3-aes-256-gcm":
		if len(key) != 32 {
			return nil, fmt.Errorf("2022-aes-256: key must be 32 bytes, got %d", len(key))
		}
		block, err := aes.NewCipher(key)
		if err != nil {
			return nil, err
		}
		return cipher.NewGCM(block)
	default:
		return nil, fmt.Errorf("unsupported cipher: %s", cipherName)
	}
}

func saltSize(cipherName string) int {
	switch cipherName {
	case "aes-128-gcm", "2022-blake3-aes-128-gcm":
		return 16
	default:
		return 32
	}
}

// ---------------------------------------------------------------------------
// AEAD 流加密包装
// ---------------------------------------------------------------------------

type aeadConn struct {
	net.Conn
	aead     cipher.AEAD
	encNonce []byte
	decNonce []byte
	readBuf  []byte
	readPos  int
}

func newAEADConn(conn net.Conn, aead cipher.AEAD, salt []byte) *aeadConn {
	ac := &aeadConn{
		Conn:      conn,
		aead:      aead,
		encNonce:  make([]byte, aead.NonceSize()),
		decNonce:  make([]byte, aead.NonceSize()),
	}
	copy(ac.decNonce, salt)
	return ac
}

func incrementNonce(n []byte) {
	for i := len(n) - 1; i >= 0; i-- {
		if n[i] < 0xFF {
			n[i]++
			return
		}
		n[i] = 0
	}
}

func (c *aeadConn) Write(p []byte) (int, error) {
	const chunkSize = 0xFFFF
	written := 0
	for len(p) > 0 {
		n := len(p)
		if n > chunkSize {
			n = chunkSize
		}
		chunk := p[:n]
		lenBuf := make([]byte, 2+2+n+c.aead.Overhead())
		binary.BigEndian.PutUint16(lenBuf[:2], uint16(n))
		// 加密长度
		c.aead.Seal(lenBuf[2:2], c.encNonce, lenBuf[:2], nil)
		incrementNonce(c.encNonce)
		// 加密数据
		c.aead.Seal(lenBuf[4:4], c.encNonce, chunk, nil)
		incrementNonce(c.encNonce)
		if _, err := c.Conn.Write(lenBuf[:2+2+c.aead.Overhead()+n+c.aead.Overhead()]); err != nil {
			return written, err
		}
		written += n
		p = p[n:]
	}
	return written, nil
}

func (c *aeadConn) Read(p []byte) (int, error) {
	if c.readPos < len(c.readBuf) {
		n := copy(p, c.readBuf[c.readPos:])
		c.readPos += n
		return n, nil
	}
	tagSize := c.aead.Overhead()
	// 读加密长度: 2 + tag
	encLen := make([]byte, 2+tagSize)
	if _, err := io.ReadFull(c.Conn, encLen); err != nil {
		return 0, err
	}
	lenPlain, err := c.aead.Open(nil, c.decNonce, encLen, nil)
	if err != nil {
		return 0, fmt.Errorf("ss: decrypt length: %w", err)
	}
	incrementNonce(c.decNonce)
	payloadLen := int(binary.BigEndian.Uint16(lenPlain))
	if payloadLen == 0 {
		return 0, nil
	}
	encPayload := make([]byte, payloadLen+tagSize)
	if _, err := io.ReadFull(c.Conn, encPayload); err != nil {
		return 0, err
	}
	payload, err := c.aead.Open(nil, c.decNonce, encPayload, nil)
	if err != nil {
		return 0, fmt.Errorf("ss: decrypt payload: %w", err)
	}
	incrementNonce(c.decNonce)
	c.readBuf = payload
	c.readPos = 0
	n := copy(p, payload)
	c.readPos = n
	return n, nil
}

// ---------------------------------------------------------------------------
// Dialer
// ---------------------------------------------------------------------------

type ShadowsocksDialer struct {
	name     string
	server   string
	port     int
	cipher   string
	password string
	key      []byte
}

func New(name, server string, port int, cipherName, password string) (proxy.Dialer, error) {
	d := &ShadowsocksDialer{
		name:     name,
		server:   server,
		port:     port,
		cipher:   cipherName,
		password: password,
	}
	if err := d.initKey(); err != nil {
		return nil, err
	}
	return d, nil
}

func (s *ShadowsocksDialer) initKey() error {
	keyLen := keyLenForCipher(s.cipher)
	if is2022Cipher(s.cipher) {
		k, err := base64Decode(s.password, keyLen)
		if err != nil {
			return fmt.Errorf("ss-2022: invalid key: %w", err)
		}
		s.key = k
	} else {
		// 验证 cipher 是否受支持
		if !isLegacyCipher(s.cipher) {
			return fmt.Errorf("unsupported cipher: %s", s.cipher)
		}
		s.key = evpBytesToKey([]byte(s.password), keyLen)
	}
	return nil
}

func keyLenForCipher(c string) int {
	switch c {
	case "aes-128-gcm", "2022-blake3-aes-128-gcm":
		return 16
	default:
		return 32
	}
}

func is2022Cipher(c string) bool {
	return c == "2022-blake3-aes-128-gcm" || c == "2022-blake3-aes-256-gcm"
}

func isLegacyCipher(c string) bool {
	switch c {
	case "chacha20-ietf-poly1305", "aes-128-gcm", "aes-256-gcm":
		return true
	default:
		return false
	}
}

func (s *ShadowsocksDialer) Dial(ctx context.Context, network, addr string) (net.Conn, error) {
	dialer := &net.Dialer{Timeout: 15 * time.Second}
	conn, err := dialer.DialContext(ctx, "tcp", fmt.Sprintf("%s:%d", s.server, s.port))
	if err != nil {
		return nil, fmt.Errorf("ss: connect to server: %w", err)
	}

	salt := make([]byte, saltSize(s.cipher))
	if _, err := rand.Read(salt); err != nil {
		conn.Close()
		return nil, fmt.Errorf("ss: generate salt: %w", err)
	}

	aead, err := aeadCipher(s.cipher, s.key)
	if err != nil {
		conn.Close()
		return nil, err
	}

	// 写 salt（明文）
	if _, err := conn.Write(salt); err != nil {
		conn.Close()
		return nil, fmt.Errorf("ss: write salt: %w", err)
	}

	addrBuf := s.serializeAddr(addr)

	enc := newAEADConn(conn, aead, salt)
	copy(enc.encNonce, salt)

	// 写目标地址（AEAD 加密）
	if _, err := enc.Write(addrBuf); err != nil {
		conn.Close()
		return nil, fmt.Errorf("ss: write target addr: %w", err)
	}
	return enc, nil
}

func (s *ShadowsocksDialer) serializeAddr(addr string) []byte {
	host, portStr, err := net.SplitHostPort(addr)
	if err != nil {
		return nil
	}
	port := 0
	for _, c := range portStr {
		port = port*10 + int(c-'0')
	}
	buf := make([]byte, 0, 256)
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
	return buf
}

func (s *ShadowsocksDialer) Name() string { return s.name }
func (s *ShadowsocksDialer) Type() string { return "Shadowsocks" }
