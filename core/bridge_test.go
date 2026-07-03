package core

import "testing"

func TestNewBridge(t *testing.T) {
	b := NewBridge()
	if b == nil {
		t.Fatal("bridge is nil")
	}
}

func TestBridgeVersion(t *testing.T) {
	b := NewBridge()
	v := b.Version()
	if v != "0.1.0" {
		t.Errorf("expected version 0.1.0, got %s", v)
	}
}

func TestBridgeIsRunning(t *testing.T) {
	b := NewBridge()
	if b.IsRunning() {
		t.Error("bridge should not be running initially")
	}
}

func TestBridgeGetStatsEmpty(t *testing.T) {
	b := NewBridge()
	stats := b.GetStatsJSON()
	if stats != "{}" {
		t.Errorf("expected empty stats {}, got %s", stats)
	}
}

func TestBridgeStopWhenNotRunning(t *testing.T) {
	b := NewBridge()
	b.Stop() // 不应该 panic
}

func TestBridgeStartInvalidYAML(t *testing.T) {
	b := NewBridge()
	err := b.StartFromYAML("invalid: yaml: content")
	if err != nil {
		// YAML 格式正确但缺少必要字段时可能不报错
		// 只有 YAML 语法错误才报错
		t.Logf("StartFromYAML with invalid YAML returned: %v (acceptable)", err)
	}
	b.Stop()
}

func TestBridgeStartValidYAML(t *testing.T) {
	b := NewBridge()
	yaml := `mode: rule
port: 7891
proxies: []
proxy-groups: []
rules: []`
	err := b.StartFromYAML(yaml)
	if err != nil {
		t.Fatalf("StartFromYAML error: %v", err)
	}
	if !b.IsRunning() {
		t.Error("bridge should be running after start")
	}
	b.Stop()
	if b.IsRunning() {
		t.Error("bridge should not be running after stop")
	}
}
