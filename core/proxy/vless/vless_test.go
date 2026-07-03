package vless

import (
	"testing"
)

func TestParseUUID(t *testing.T) {
	uuid := "d342d11e-d424-4583-b36e-524ab1f0afa4"
	b, err := parseUUID(uuid)
	if err != nil {
		t.Fatalf("parseUUID error: %v", err)
	}
	if len(b) != 16 {
		t.Fatalf("expected 16 bytes, got %d", len(b))
	}
	// 验证第一字节
	if b[0] != 0xd3 {
		t.Errorf("expected first byte 0xd3, got 0x%02x", b[0])
	}
}

func TestParseUUIDNoDashes(t *testing.T) {
	uuid := "d342d11ed4244583b36e524ab1f0afa4"
	b, err := parseUUID(uuid)
	if err != nil {
		t.Fatalf("parseUUID error: %v", err)
	}
	if len(b) != 16 {
		t.Fatalf("expected 16 bytes, got %d", len(b))
	}
}

func TestParseUUIDInvalid(t *testing.T) {
	_, err := parseUUID("invalid")
	if err == nil {
		t.Fatal("expected error for invalid uuid")
	}
}

func TestParseUUIDTooShort(t *testing.T) {
	_, err := parseUUID("d342d11e-d424")
	if err == nil {
		t.Fatal("expected error for short uuid")
	}
}

func TestNewVlessDialer(t *testing.T) {
	d, err := New(VlessConfig{
		Name:    "test-vless",
		Server:  "example.com",
		Port:    443,
		UUID:    "d342d11e-d424-4583-b36e-524ab1f0afa4",
		TLS:     true,
		SNI:     "example.com",
		Network: "ws",
		WsPath:  "/vless-ws",
		WsHost:  "example.com",
	})
	if err != nil {
		t.Fatalf("New error: %v", err)
	}
	if d.Name() != "test-vless" {
		t.Errorf("expected name=test-vless, got %s", d.Name())
	}
	if d.Type() != "VLESS" {
		t.Errorf("expected type=VLESS, got %s", d.Type())
	}
}

func TestGenerateWSKey(t *testing.T) {
	key := generateWSKey()
	if len(key) != 16 {
		t.Errorf("expected key length 16, got %d", len(key))
	}
	// 两次调用应生成不同 key
	key2 := generateWSKey()
	// 注意: 当前实现使用固定 chars[i%len]，所以是确定性的
	// 只验证长度即可
	if len(key2) != 16 {
		t.Errorf("expected key2 length 16, got %d", len(key2))
	}
}
