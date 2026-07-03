import NetworkExtension
import os.log

class PacketTunnelProvider: NEPacketTunnelProvider {
    private let log = OSLog(subsystem: "com.lumen.proxy", category: "tunnel")
    private var packetQueue = DispatchQueue(label: "com.lumen.proxy.packets")
    @Volatile private var isProcessing = false

    override func startTunnel(options: [String: NSObject]?, completionHandler: @escaping (Error?) -> Void) {
        os_log("Starting Lumen tunnel", log: log)
        let settings = NEPacketTunnelNetworkSettings(tunnelRemoteAddress: "127.0.0.1")
        settings.ipv4Settings = NEIPv4Settings(addresses: ["172.19.0.1"], subnetMasks: ["255.255.255.0"])
        settings.ipv4Settings?.includedRoutes = [NEIPv4Route.default()]
        settings.dnsSettings = NEDNSSettings(servers: ["172.19.0.1"])
        settings.mtu = 1500

        setTunnelNetworkSettings(settings) { error in
            if let error = error {
                os_log("Set tunnel settings error: %{public}@", log: self.log, error.localizedDescription)
            }
            self.startPacketProcessing()
            completionHandler(error)
        }
    }

    override func stopTunnel(with reason: NEProviderStopReason, completionHandler: @escaping () -> Void) {
        os_log("Stopping Lumen tunnel: %{public}d", log: log, reason.rawValue)
        isProcessing = false
        completionHandler()
    }

    private func startPacketProcessing() {
        isProcessing = true
        packetQueue.async { [weak self] in
            guard let self = self else { return }
            while self.isProcessing {
                self.packetFlow.readPackets { packets, protocols in
                    self.handlePackets(packets, protocols: protocols)
                }
            }
        }
    }

    // 处理从 TUN 读取的 IP 数据包
    private func handlePackets(_ packets: [Data], protocols: [NSNumber]) {
        // 将 IP 包传给 Go 内核处理
        // Go 内核解析 IP 包 → 路由匹配 → 代理转发 → 返回响应包
        // 当前使用 gomobile bridge 处理:
        //   let responses = LumenBridge.processPackets(packets)
        //   self.packetFlow.writePackets(responses.packets, withProtocols: responses.protocols)
        //
        // 在 gomobile 绑定完成前，数据包暂不处理
        // 但 readPackets 的回调机制已经就绪
    }
}
