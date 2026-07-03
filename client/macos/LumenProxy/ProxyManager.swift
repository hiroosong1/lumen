import SwiftUI
import NetworkExtension

@MainActor
class ProxyManager: ObservableObject {
    @Published var isRunning = false
    @Published var selectedProxy: String = ""
    @Published var selectedGroup: String = ""
    @Published var stats = ProxyStats()
    @Published var latencyMap: [String: Int] = [:]
    @Published var proxyGroups: [ProxyGroupInfo] = []

    private var bridge: LumenBridge?

    init() {
        bridge = LumenNewBridge()
        loadConfig()
    }

    func loadConfig() {
        // 从 App Group 加载配置
        if let defaults = UserDefaults(suiteName: "group.com.lumen.proxy"),
           let yaml = defaults.string(forKey: "lumen_config") {
            parseProxyGroups(yaml)
        } else if let path = Bundle.main.path(forResource: "config", ofType: "yaml"),
                  let yaml = try? String(contentsOfFile: path) {
            parseProxyGroups(yaml)
        }
    }

    private func parseProxyGroups(_ yaml: String) {
        var groups: [ProxyGroupInfo] = []
        var currentGroup: ProxyGroupInfo?
        for line in yaml.split(separator: "\n") {
            let trimmed = line.trimmingCharacters(in: .whitespaces)
            if trimmed.hasPrefix("- name:") {
                if let g = currentGroup { groups.append(g) }
                let name = trimmed.replacingOccurrences(of: "- name:", with: "")
                    .trimmingCharacters(in: .whitespaces)
                    .trimmingCharacters(in: CharacterSet(charactersIn: "\""))
                currentGroup = ProxyGroupInfo(name: name, proxies: [])
            } else if trimmed.hasPrefix("- ") && currentGroup != nil {
                let proxyName = String(trimmed.dropFirst(2)).trimmingCharacters(in: .whitespaces)
                currentGroup?.proxies.append(proxyName)
            }
        }
        if let g = currentGroup { groups.append(g) }
        proxyGroups = groups
    }

    func start() {
        guard let bridge = bridge else { return }
        // 从 App Group 获取配置
        var yaml = ""
        if let defaults = UserDefaults(suiteName: "group.com.lumen.proxy"),
           let config = defaults.string(forKey: "lumen_config") {
            yaml = config
        }
        let err = bridge.startFromYAML(yaml)
        if err == nil {
            isRunning = true
            SystemProxyHelper.setProxy(port: 7890)
        }
    }

    func stop() {
        bridge?.stop()
        isRunning = false
        SystemProxyHelper.clearProxy()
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
}

struct ProxyStats: Codable {
    var upload: Int64 = 0
    var download: Int64 = 0
    var connects: Int64 = 0
}

struct ProxyGroupInfo {
    let name: String
    var proxies: [String]
}
