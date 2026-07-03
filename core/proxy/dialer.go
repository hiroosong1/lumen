package proxy

import (
	"context"
	"net"
	"time"
)

// Dialer 是所有代理协议的统一接口
type Dialer interface {
	Dial(ctx context.Context, network, addr string) (net.Conn, error)
	Name() string
	Type() string
}

// DirectDialer 直连
type DirectDialer struct{}

func (d *DirectDialer) Dial(ctx context.Context, network, addr string) (net.Conn, error) {
	dialer := &net.Dialer{Timeout: 15 * time.Second}
	return dialer.DialContext(ctx, network, addr)
}

func (d *DirectDialer) Name() string { return "DIRECT" }
func (d *DirectDialer) Type() string { return "Direct" }

// RejectDialer 拒绝连接
type RejectDialer struct{}

func (d *RejectDialer) Dial(ctx context.Context, network, addr string) (net.Conn, error) {
	return nil, net.ErrClosed
}

func (d *RejectDialer) Name() string { return "REJECT" }
func (d *RejectDialer) Type() string { return "Reject" }
