package proxy

import (
	"context"
	"testing"
)

func TestDirectDialer(t *testing.T) {
	d := &DirectDialer{}
	if d.Name() != "DIRECT" {
		t.Errorf("expected name=DIRECT, got %s", d.Name())
	}
	if d.Type() != "Direct" {
		t.Errorf("expected type=Direct, got %s", d.Type())
	}
}

func TestRejectDialer(t *testing.T) {
	d := &RejectDialer{}
	if d.Name() != "REJECT" {
		t.Errorf("expected name=REJECT, got %s", d.Name())
	}
	if d.Type() != "Reject" {
		t.Errorf("expected type=Reject, got %s", d.Type())
	}

	// RejectDialer 应该返回错误
	_, err := d.Dial(context.Background(), "tcp", "1.2.3.4:80")
	if err == nil {
		t.Error("RejectDialer.Dial should return error")
	}
}

func TestDirectDialerDial(t *testing.T) {
	d := &DirectDialer{}
	// 测试连接到不存在的地址，应该超时或失败
	// 使用 127.0.0.1:1 (应该连接失败)
	_, err := d.Dial(context.Background(), "tcp", "127.0.0.1:1")
	if err == nil {
		// 在某些环境下可能成功，不严格报错
		t.Log("DirectDialer connected to 127.0.0.1:1 (unexpected but not fatal)")
	}
}
