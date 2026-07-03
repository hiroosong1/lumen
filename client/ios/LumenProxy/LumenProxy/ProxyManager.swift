import SwiftUI
import NetworkExtension

@MainActor
class ProxyManager: ObservableObject {
    @Published var isRunning = false
    @Published var config: LumenConfig?
    @Published var selectedGroup: String = ""
    @Published var selectedProxy: String = ""
    @Published var stats = ProxyStats()
    @Published var latencyMap: [String: Int] = [:]
    @Published var proxyGroups: [ProxyGroupInfo] = []

    private var bridge: LumenBridge?
    private var tunnelManager: NETunnelProviderManager?

    init() {
        bridge = LumenNewBridge()
        loadConfig()
        loadVPNConfig()
    }

    func loadConfig() {
        if let path = Bundle.main.path(forResource: "config", ofType: "yaml"),
           let yaml = try? String(contentsOfFile: path) {
            config = LumenConfig(yaml: yaml)
            parseProxyGroups(yaml)
        }
    }

    // 从 YAML 中解析代理组信息（简化解析）
    private func parseProxyGroups(_ yaml: String) {
        var groups: [ProxyGroupInfo] = []
        var currentGroup: ProxyGroupInfo?
        for line in yaml.split(separator: "\n") {
            let trimmed = line.trimmingCharacters(in: .whitespaces)
            if trimmed.hasPrefix("- name:") {
                if let g = currentGroup { groups.append(g) }
                let name = trimmed.replacingOccurrences(of: "- name:", with: "").trimmingCharacters(in: .whitespaces).trimmingCharacters(in: CharacterSet(charactersIn: "\""))
                currentGroup = ProxyGroupInfo(name: name, proxies: [])
            } else if trimmed.hasPrefix("- ") && currentGroup != nil {
                let proxyName = trimmed.dropFirst(2).trimmingCharacters(in: .whitespaces)
                currentGroup?.proxies.append(proxyName)
            }
        }
        if let g = currentGroup { groups.append(g) }
        proxyGroups = groups
    }

    func start() {
        guard let config = config else { return }
        let error = bridge?.startFromYAML(config.yaml)
        if error == nil {
            isRunning = true
            startVPN()
        }
    }

    func stop() {
        bridge?.stop()
        isRunning = false
        stopVPN()
    }

    func selectProxy(group: String, proxy: String) {
        bridge?.selectProxy(group, proxy: proxy)
        selectedGroup = group
        selectedProxy = proxy
    }

    func refreshStats() {
        if let json = bridge?.getStatsJSON(),
           let data = json.data(using: .utf8),
           let decoded = try? JSONDecoder().decode(ProxyStats.self, from: data) {
            stats = decoded
        }
    }

    // VPN 管理 — 使用 NETunnelProviderManager
    private func loadVPNConfig() {
        NETunnelProviderManager.loadAllFromPreferences { managers, _ in
            self.tunnelManager = managers?.first ?? NETunnelProviderManager()
        }
    }

    private func startVPN() {
        let manager = tunnelManager ?? NETunnelProviderManager()
        let proto = NETunnelProviderProtocol()
        proto.providerBundleIdentifier = "com.lumen.proxy.tunnel"
        proto.serverAddress = "Lumen"
        proto.disconnectOnSleep = false

        manager.protocolConfiguration = proto
        manager.localizedDescription = "Lumen"
        manager.isEnabled = true

        manager.saveToPreferences { _ in
            manager.loadFromPreferences { _ in
                try? manager.connection.startVPNTunnel()
            }
        }
    }

    private func stopVPN() {
        tunnelManager?.connection.stopVPNTunnel()
    }
}

struct LumenConfig {
    let yaml: String
}

struct ProxyStats: Codable {
    var upload: Int64 = 0
    var download: Int64 = 0
    var connects: Int64 = 0
}

struct ProxyGroupInfo: Identifiable {
    let id = UUID()
    let name: String
    var proxies: [String]
}
