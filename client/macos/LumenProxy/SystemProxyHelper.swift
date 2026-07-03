import Foundation
import SystemConfiguration

// macOS 系统代理设置辅助类
class SystemProxyHelper {
    static func setProxy(port: Int) {
        let prefRef = SCPreferencesCreate(nil, "Lumen" as CFString, nil)
        guard let prefs = prefRef else { return }
        defer { SCPreferencesSynchronize(prefs) }

        // 设置 HTTP 代理
        let keys: [CFString] = [
            kSCPropNetProxiesHTTPEnable,
            kSCPropNetProxiesHTTPPort,
            kSCPropNetProxiesHTTPProxy,
            kSCPropNetProxiesHTTPSEnable,
            kSCPropNetProxiesHTTPSPort,
            kSCPropNetProxiesHTTPSProxy,
        ]
        let values: [CFPropertyList] = [
            kCFBooleanTrue!,
            port as CFPropertyList,
            "127.0.0.1" as CFPropertyList,
            kCFBooleanTrue!,
            port as CFPropertyList,
            "127.0.0.1" as CFPropertyList,
        ]
        let dict = Dictionary(uniqueKeysWithValues: zip(keys, values))
        SCPreferencesSetValue(prefs, "Proxies" as CFString, dict as CFPropertyList)
    }

    static func clearProxy() {
        let prefRef = SCPreferencesCreate(nil, "Lumen" as CFString, nil)
        guard let prefs = prefRef else { return }
        defer { SCPreferencesSynchronize(prefs) }
        SCPreferencesRemoveValue(prefs, "Proxies" as CFString)
    }
}
