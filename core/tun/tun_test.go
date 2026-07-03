package tun

import "testing"

func TestNewManager(t *testing.T) {
	m := New(Config{Enable: true, Device: "lumen0", Stack: "gvisor"})
	if m == nil {
		t.Fatal("manager is nil")
	}
}

func TestManagerStartStop(t *testing.T) {
	m := New(Config{Enable: true})
	if err := m.Start(); err != nil {
		t.Fatalf("Start error: %v", err)
	}
	if err := m.Stop(); err != nil {
		t.Fatalf("Stop error: %v", err)
	}
}

func TestHandlePacket(t *testing.T) {
	m := New(Config{Enable: true})
	packet := []byte{0x45, 0x00, 0x00, 0x14} // 简化的 IP 头
	resp := m.HandlePacket(packet)
	// 当前返回 nil（需要 gvisor 网络栈）
	_ = resp // 不报错即可
}
