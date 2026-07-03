package tun

// TUN 模式: 创建虚拟网卡捕获全部流量
// 各平台实现方式:
//   macOS/iOS: NetworkExtension NEPacketTunnelProvider (Swift 端实现)
//   Android:   VpnService (Kotlin 端实现)
//   Windows:   Wintun 驱动 (C# 端实现)
//
// Go 内核不直接操作 TUN 设备，而是由各平台原生代码创建 TUN
// 后将文件描述符/数据包传递给 Go 内核处理

type Config struct {
	Enable    bool
	Device    string
	Stack     string // system, gvisor
	DNSHijack []string
}

type Manager struct {
	config Config
}

func New(cfg Config) *Manager {
	return &Manager{config: cfg}
}

// Start 在 Go 侧不做任何事，TUN 由平台原生代码管理
func (m *Manager) Start() error {
	return nil
}

func (m *Manager) Stop() error {
	return nil
}

// HandlePacket 处理从 TUN 设备读取的 IP 数据包
// 由平台代码调用，传入原始 IP 包
func (m *Manager) HandlePacket(packet []byte) []byte {
	// 解析 IP 包，提取目标地址
	// 通过路由器选择代理
	// 将响应包返回给平台代码
	// 完整实现需要 gvisor 网络栈
	return nil
}
