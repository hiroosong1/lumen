package ss

import (
	"crypto/aes"
	"crypto/cipher"
	"testing"
)

func TestAEADCipherChaCha20(t *testing.T) {
	key := make([]byte, 32)
	for i := range key {
		key[i] = byte(i)
	}
	aead, err := aeadCipher("chacha20-ietf-poly1305", key)
	if err != nil {
		t.Fatalf("aeadCipher chacha20 error: %v", err)
	}
	if aead == nil {
		t.Fatal("aead is nil")
	}
	if aead.NonceSize() != 12 {
		t.Errorf("expected nonce size 12, got %d", aead.NonceSize())
	}
	if aead.Overhead() != 16 {
		t.Errorf("expected overhead 16, got %d", aead.Overhead())
	}
}

func TestAEADCipherAES128GCM(t *testing.T) {
	key := make([]byte, 16)
	aead, err := aeadCipher("aes-128-gcm", key)
	if err != nil {
		t.Fatalf("aeadCipher aes-128-gcm error: %v", err)
	}
	if aead == nil {
		t.Fatal("aead is nil")
	}
}

func TestAEADCipherAES256GCM(t *testing.T) {
	key := make([]byte, 32)
	aead, err := aeadCipher("aes-256-gcm", key)
	if err != nil {
		t.Fatalf("aeadCipher aes-256-gcm error: %v", err)
	}
	if aead == nil {
		t.Fatal("aead is nil")
	}
}

func TestAEADCipherInvalid(t *testing.T) {
	_, err := aeadCipher("invalid-cipher", []byte("12345678"))
	if err == nil {
		t.Fatal("expected error for invalid cipher")
	}
}

func TestAEADCipherWrongKeyLen(t *testing.T) {
	_, err := aeadCipher("chacha20-ietf-poly1305", make([]byte, 16))
	if err == nil {
		t.Fatal("expected error for wrong key length")
	}
}

func TestSaltSize(t *testing.T) {
	tests := []struct {
		cipher string
		expect int
	}{
		{"aes-128-gcm", 16},
		{"aes-256-gcm", 32},
		{"chacha20-ietf-poly1305", 32},
		{"2022-blake3-aes-128-gcm", 16},
		{"2022-blake3-aes-256-gcm", 32},
	}
	for _, tt := range tests {
		got := saltSize(tt.cipher)
		if got != tt.expect {
			t.Errorf("saltSize(%s) = %d, want %d", tt.cipher, got, tt.expect)
		}
	}
}

func TestKeyLenForCipher(t *testing.T) {
	tests := []struct {
		cipher string
		expect int
	}{
		{"aes-128-gcm", 16},
		{"2022-blake3-aes-128-gcm", 16},
		{"aes-256-gcm", 32},
		{"chacha20-ietf-poly1305", 32},
	}
	for _, tt := range tests {
		got := keyLenForCipher(tt.cipher)
		if got != tt.expect {
			t.Errorf("keyLenForCipher(%s) = %d, want %d", tt.cipher, got, tt.expect)
		}
	}
}

func TestIs2022Cipher(t *testing.T) {
	if !is2022Cipher("2022-blake3-aes-256-gcm") {
		t.Error("expected 2022-blake3-aes-256-gcm to be 2022 cipher")
	}
	if !is2022Cipher("2022-blake3-aes-128-gcm") {
		t.Error("expected 2022-blake3-aes-128-gcm to be 2022 cipher")
	}
	if is2022Cipher("aes-256-gcm") {
		t.Error("expected aes-256-gcm to NOT be 2022 cipher")
	}
}

func TestEVPBytesToKey(t *testing.T) {
	key := evpBytesToKey([]byte("password"), 32)
	if len(key) != 32 {
		t.Fatalf("expected key length 32, got %d", len(key))
	}
	key2 := evpBytesToKey([]byte("password"), 32)
	if string(key) != string(key2) {
		t.Error("EVP_BytesToKey is not deterministic")
	}
	key3 := evpBytesToKey([]byte("different"), 32)
	if string(key) == string(key3) {
		t.Error("EVP_BytesToKey produced same key for different passwords")
	}
}

func TestEVPBytesToKey16(t *testing.T) {
	key := evpBytesToKey([]byte("pass"), 16)
	if len(key) != 16 {
		t.Fatalf("expected key length 16, got %d", len(key))
	}
}

func TestIncrementNonce(t *testing.T) {
	nonce := make([]byte, 12)
	incrementNonce(nonce)
	if nonce[11] != 1 {
		t.Errorf("expected nonce[11]=1, got %d", nonce[11])
	}
	nonce[11] = 0xFF
	incrementNonce(nonce)
	if nonce[11] != 0 || nonce[10] != 1 {
		t.Errorf("expected nonce overflow, got nonce[10]=%d nonce[11]=%d", nonce[10], nonce[11])
	}
}

func TestBase64Decode(t *testing.T) {
	original := make([]byte, 16)
	for i := range original {
		original[i] = byte(i)
	}
	encoded := b64Enc(original)
	decoded, err := base64Decode(encoded, 16)
	if err != nil {
		t.Fatalf("base64Decode error: %v", err)
	}
	if string(decoded) != string(original) {
		t.Error("base64 roundtrip failed")
	}
}

func TestBase64DecodeWrongLen(t *testing.T) {
	original := make([]byte, 16)
	encoded := b64Enc(original)
	_, err := base64Decode(encoded, 32)
	if err == nil {
		t.Fatal("expected error for wrong length")
	}
}

func TestSerializeAddrIPv4(t *testing.T) {
	d := &ShadowsocksDialer{}
	addr := d.serializeAddr("1.2.3.4:443")
	if len(addr) == 0 {
		t.Fatal("serializeAddr returned empty for IPv4")
	}
	if addr[0] != 0x01 {
		t.Errorf("expected addr type 0x01 (IPv4), got 0x%02x", addr[0])
	}
	if len(addr) != 1+4+2 {
		t.Errorf("expected length 7, got %d", len(addr))
	}
	// 验证端口
	port := int(addr[5])*256 + int(addr[6])
	if port != 443 {
		t.Errorf("expected port 443, got %d", port)
	}
}

func TestSerializeAddrDomain(t *testing.T) {
	d := &ShadowsocksDialer{}
	addr := d.serializeAddr("example.com:80")
	if len(addr) == 0 {
		t.Fatal("serializeAddr returned empty for domain")
	}
	if addr[0] != 0x03 {
		t.Fatalf("expected addr type 0x03 (domain), got 0x%02x", addr[0])
	}
	domainLen := int(addr[1])
	if string(addr[2:2+domainLen]) != "example.com" {
		t.Errorf("expected domain example.com, got %s", string(addr[2:2+domainLen]))
	}
}

func TestSerializeAddrIPv6(t *testing.T) {
	d := &ShadowsocksDialer{}
	// IPv6 地址需要方括号
	addr := d.serializeAddr("[2001:db8::1]:443")
	if len(addr) == 0 {
		t.Fatal("serializeAddr returned empty for IPv6")
	}
	if addr[0] != 0x04 {
		t.Fatalf("expected addr type 0x04 (IPv6), got 0x%02x", addr[0])
	}
	if len(addr) != 1+16+2 {
		t.Errorf("expected length 19, got %d", len(addr))
	}
}

func TestNewShadowsocksDialer(t *testing.T) {
	d, err := New("test", "1.2.3.4", 8388, "aes-256-gcm", "password")
	if err != nil {
		t.Fatalf("New (legacy) error: %v", err)
	}
	if d.Name() != "test" {
		t.Errorf("expected name=test, got %s", d.Name())
	}
	if d.Type() != "Shadowsocks" {
		t.Errorf("expected type=Shadowsocks, got %s", d.Type())
	}
}

func TestNewShadowsocksDialerChaCha20(t *testing.T) {
	d, err := New("test2", "1.2.3.4", 8388, "chacha20-ietf-poly1305", "password")
	if err != nil {
		t.Fatalf("New (chacha20) error: %v", err)
	}
	if d == nil {
		t.Fatal("dialer is nil")
	}
}

func TestNewShadowsocksDialerInvalidCipher(t *testing.T) {
	_, err := New("test", "1.2.3.4", 8388, "invalid-cipher", "password")
	if err == nil {
		t.Fatal("expected error for invalid cipher")
	}
}

func TestAEADEncryptDecrypt(t *testing.T) {
	key := make([]byte, 32)
	aead, _ := aeadCipher("chacha20-ietf-poly1305", key)
	plaintext := []byte("hello world")
	nonce := make([]byte, 12)
	ciphertext := aead.Seal(nil, nonce, plaintext, nil)
	if len(ciphertext) != len(plaintext)+16 {
		t.Errorf("expected ciphertext len %d, got %d", len(plaintext)+16, len(ciphertext))
	}
	decrypted, err := aead.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		t.Fatalf("Open error: %v", err)
	}
	if string(decrypted) != string(plaintext) {
		t.Errorf("decrypted != plaintext: %s != %s", decrypted, plaintext)
	}
}

func TestAEADGCMRoundtrip(t *testing.T) {
	key := make([]byte, 32)
	block, _ := aes.NewCipher(key)
	aead, _ := cipher.NewGCM(block)
	plaintext := []byte("test data for gcm")
	nonce := make([]byte, 12)
	ciphertext := aead.Seal(nil, nonce, plaintext, nil)
	decrypted, err := aead.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		t.Fatalf("GCM Open error: %v", err)
	}
	if string(decrypted) != string(plaintext) {
		t.Error("GCM roundtrip failed")
	}
}
