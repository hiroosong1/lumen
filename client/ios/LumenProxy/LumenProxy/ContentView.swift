import SwiftUI

struct ContentView: View {
    @EnvironmentObject var manager: ProxyManager

    var body: some View {
        NavigationStack {
            List {
                Section {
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
                }

                Section("流量统计") {
                    statRow(label: "上传", value: formatBytes(manager.stats.upload))
                    statRow(label: "下载", value: formatBytes(manager.stats.download))
                    statRow(label: "连接数", value: "\(manager.stats.connects)")
                }

                // 代理组列表
                ForEach(manager.proxyGroups) { group in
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

                if manager.proxyGroups.isEmpty {
                    Section("节点选择") {
                        Text("请在订阅中添加节点")
                            .foregroundStyle(.secondary)
                    }
                }

                Section("订阅") {
                    NavigationLink {
                        SubscriptionView()
                    } label: {
                        Label("订阅管理", systemImage: "tray.and.arrow.down")
                    }
                }

                Section("设置") {
                    NavigationLink {
                        SettingsView()
                    } label: {
                        Label("设置", systemImage: "gear")
                    }
                }
            }
            .navigationTitle("Lumen")
            .onAppear {
                manager.refreshStats()
            }
        }
    }

    private func statRow(label: String, value: String) -> some View {
        HStack {
            Text(label)
            Spacer()
            Text(value)
                .monospacedDigit()
                .foregroundStyle(.secondary)
        }
    }

    private func formatBytes(_ bytes: Int64) -> String {
        let formatter = ByteCountFormatter()
        formatter.allowedUnits = [.useAll]
        formatter.countStyle = .binary
        return formatter.string(fromByteCount: bytes)
    }
}

struct SubscriptionView: View {
    @State private var subscriptionURL = ""
    @State private var isUpdating = false
    @State private var updateResult = ""

    var body: some View {
        Form {
            Section("订阅地址") {
                TextField("https://...", text: $subscriptionURL)
                    .keyboardType(.URL)
                    .autocorrectionDisabled()
            }
            Section {
                Button {
                    updateSubscription()
                } label: {
                    HStack {
                        if isUpdating { ProgressView() }
                        Text("更新订阅")
                    }
                }
                .disabled(subscriptionURL.isEmpty || isUpdating)
            }
            if !updateResult.isEmpty {
                Section { Text(updateResult).foregroundStyle(.secondary) }
            }
        }
        .navigationTitle("订阅管理")
    }

    private func updateSubscription() {
        guard let url = URL(string: subscriptionURL) else { return }
        isUpdating = true
        URLSession.shared.dataTask(with: url) { data, response, error in
            DispatchQueue.main.async {
                isUpdating = false
                if let error = error {
                    updateResult = "更新失败: \(error.localizedDescription)"
                } else if let data = data, let content = String(data: data, encoding: .utf8) {
                    // 保存配置到 App Group
                    let defaults = UserDefaults(suiteName: "group.com.lumen.proxy")
                    defaults?.set(content, forKey: "lumen_config")
                    updateResult = "更新成功"
                }
            }
        }.resume()
    }
}

struct SettingsView: View {
    @AppStorage("proxyMode") private var proxyMode = "rule"
    @AppStorage("tunEnabled") private var tunEnabled = true

    var body: some View {
        Form {
            Section("代理模式") {
                Picker("模式", selection: $proxyMode) {
                    Text("规则").tag("rule")
                    Text("全局").tag("global")
                    Text("直连").tag("direct")
                }
            }
            Section("TUN") {
                Toggle("启用 TUN 虚拟网卡", isOn: $tunEnabled)
            }
            Section("关于") {
                LabeledContent("版本", value: "0.1.0")
            }
        }
        .navigationTitle("设置")
    }
}
