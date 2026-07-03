package trojan

import (
	"crypto/sha256"
	"encoding/hex"
	"testing"
)

func TestNewTrojanDialer(t *testing.T) {
	d, err := New("test-trojan", "1.2.3.4", 8443, "password", "example.com", true)
	if err != nil {
		t.Fatalf("New error: %v", err)
	}
	if d.Name() != "test-trojan" {
		t.Errorf("expected name=test-trojan, got %s", d.Name())
	}
	if d.Type() != "Trojan" {
		t.Errorf("expected type=Trojan, got %s", d.Type())
	}
}

func TestTrojanPasswordHash(t *testing.T) {
	// 验证 SHA224 hash 生成逻辑
	password := "test-password"
	h := sha256.Sum224([]byte(password))
	hash := hex.EncodeToString(h[:])
	if len(hash) != 56 {
		t.Errorf("expected hash length 56, got %d", len(hash))
	}
	// 同样密码应该生成同样 hash
	h2 := sha256.Sum224([]byte(password))
	hash2 := hex.EncodeToString(h2[:])
	if hash != hash2 {
		t.Error("SHA224 is not deterministic")
	}
	// 不同密码应该生成不同 hash
	h3 := sha256.Sum224([]byte("different"))
	hash3 := hex.EncodeToString(h3[:])
	if hash == hash3 {
		t.Error("SHA224 collision for different passwords")
	}
}
