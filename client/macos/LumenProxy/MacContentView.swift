import SwiftUI

struct MacContentView: View {
    @EnvironmentObject var manager: ProxyManager

    var body: some View {
        VStack(spacing: 0) {
            HStack {
                Image(systemName: manager.isRunning ? "bolt.circle.fill" : "bolt.slash.circle")
                    .foregroundStyle(manager.isRunning ? .green : .secondary)
                    .font(.title2)
                VStack(alignment: .leading) {
                    Text(manager.isRunning ? "已连接" : "未连接")
                        .font(.headline)
                    Text(manager.selectedProxy.isEmpty ? "未选择节点" : manager.selectedProxy)
                        .font(.caption)
                        .foregroundStyle(.secondary)
                }
                Spacer()
                Toggle("", isOn: Binding(
                    get: { manager.isRunning },
                    set: { value in
                        if value { manager.start() } else { manager.stop() }
                    }
                ))
                .labelsHidden()
            }
            .padding()

            Divider()

            HStack {
                statItem(label: "↑", value: formatBytes(manager.stats.upload))
                Divider().frame(height: 30)
                statItem(label: "↓", value: formatBytes(manager.stats.download))
            }
            .padding(.vertical, 8)

            Divider()

            // 代理节点列表（从 ProxyManager 的 proxyGroups 加载）
            List {
                if manager.proxyGroups.isEmpty {
                    Section("代理组") {
                        Text("请在设置中添加订阅")
                            .foregroundStyle(.secondary)
                    }
                } else {
                    ForEach(manager.proxyGroups, id: \.name) { group in
                        Section(group.name) {
                            ForEach(group.proxies, id: \.self) { proxy in
                                HStack {
                                    Image(systemName: manager.selectedProxy == proxy ? "checkmark.circle.fill" : "circle")
                                        .foregroundStyle(manager.selectedProxy == proxy ? .blue : .secondary)
                                    Text(proxy)
                                    Spacer()
                                    if let latency = manager.latencyMap[proxy] {
                                        Text("\(latency)ms")
                                            .font(.caption)
                                            .foregroundStyle(.secondary)
                                    }
                                }
                                .contentShape(Rectangle())
                                .onTapGesture {
                                    manager.selectProxy(group: group.name, proxy: proxy)
                                }
                            }
                        }
                    }
                }
            }
            .frame(maxHeight: .infinity)

            Divider()

            HStack {
                Button("设置") {
                    NSApp.sendAction(Selector(("showPreferencesWindow:")), to: nil, from: nil)
                }
                Spacer()
                Button("退出") { NSApp.terminate(nil) }
            }
            .padding(8)
        }
    }

    private func statItem(label: String, value: String) -> some View {
        VStack {
            Text(label).font(.caption)
            Text(value).font(.caption).monospacedDigit().foregroundStyle(.secondary)
        }
        .frame(maxWidth: .infinity)
    }

    private func formatBytes(_ bytes: Int64) -> String {
        let formatter = ByteCountFormatter()
        formatter.allowedUnits = [.useAll]
        formatter.countStyle = .binary
        return formatter.string(fromByteCount: bytes)
    }
}
