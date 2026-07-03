# Lumen - 跨平台代理软件

自用的跨平台翻墙软件，支持 iOS、macOS、Android、Windows 四端。

## 架构

```
┌──────────────────────────────────────────────────────┐
│                    Lumen 架构图                       │
├──────────────────────────────────────────────────────┤
│                                                        │
│  ┌──────────┐  ┌──────────┐  ┌────────────────┐      │
│  │  iOS App │  │ macOS App│  │ Android App    │      │
│  │ SwiftUI  │  │ Menu Bar │  │ Jetpack Compose│      │
│  │ + NEVPN  │  │ + SysProxy│ │ + VpnService   │      │
│  └────┬─────┘  └────┬─────┘  └───────┬─────────┘      │
│       │gomobile bind│               │gomobile bind   │
│  ┌────┴─────────────┴───────────────┴──────────────┐  │
│  │           Lumen Core (Go)                       │  │
│  │  ┌─────────┐ ┌────────┐ ┌──────┐ ┌───────┐     │  │
│  │  │SS AEAD  │ │  路由  │ │ DNS  │ │  TUN  │     │  │
│  │  │VLESS TLS│ │ 规则匹 │ │ 分流 │ │虚拟网卡│     │  │
│  │  │Trojan   │ │ 配引擎 │ │ 解析 │ │流量捕获│     │  │
│  │  └─────────┘ └────────┘ └──────┘ └───────┘     │  │
│  └─────────────────────────────────────────────────┘  │
│                        │                               │
│  ┌─────────────────────┴───────────────────┐           │
│  │   Windows App (WPF/C#)                  │           │
│  │   WinINet 系统代理 + Wintun TUN         │           │
│  └─────────────────────────────────────────┘           │
│                                                        │
│  ┌─────────────────────────────────────────────────┐  │
│  │   Lumen Server (Go) — VPS 部署                 │  │
│  │   SS / VLESS+WS+TLS / Trojan+TLS              │  │
│  └─────────────────────────────────────────────────┘  │
└──────────────────────────────────────────────────────┘
```

## 项目结构

```
outputs/
├── core/                         # Go 代理内核 (编译通过 ✅)
│   ├── go.mod / go.sum
│   ├── engine.go                 # SOCKS5/HTTP 混合代理引擎
│   ├── bridge.go                 # gomobile 绑定 API
│   ├── config/config.go          # YAML 配置解析
│   ├── proxy/
│   │   ├── dialer.go             # 统一 Dialer 接口
│   │   ├── ss/                   # Shadowsocks AEAD 客户端
│   │   │   ├── shadowsocks.go    # AEAD 流加密 + 协议
│   │   │   └── helpers.go        # EVP_BytesToKey / base64
│   │   ├── vless/                # VLESS 客户端
│   │   │   ├── vless.go          # VLESS 协议 + TLS
│   │   │   └── ws.go             # WebSocket 升级
│   │   └── trojan/trojan.go      # Trojan 协议 + TLS
│   ├── route/router.go           # 规则路由引擎
│   ├── dns/resolver.go           # DNS 分流解析 + 缓存
│   └── tun/tun.go                # TUN 管理 (平台原生)
├── server/                       # 服务器端 (编译通过 ✅)
│   ├── main.go                   # 入口 + 配置
│   ├── shadowsocks.go            # SS AEAD 服务器
│   ├── vless.go                  # VLESS+WS+TLS 服务器
│   ├── trojan.go                 # Trojan+TLS 服务器
│   ├── helpers.go                # 地址解析 + relay
│   ├── crypto.go                 # SHA1 / base64
│   ├── config.example.yaml
│   └── go.mod / go.sum
├── client/
│   ├── ios/                      # iOS Xcode 工程 (打开即用 ✅)
│   │   ├── LumenProxy.xcodeproj/
│   │   ├── LumenProxy/           # 主 App (SwiftUI)
│   │   │   ├── App.swift
│   │   │   ├── ContentView.swift
│   │   │   ├── ProxyManager.swift
│   │   │   ├── LumenBridge.h/.m
│   │   │   ├── Info.plist
│   │   │   ├── LumenProxy.entitlements
│   │   │   ├── config.yaml
│   │   │   └── Assets.xcassets/
│   │   └── LumenProxyTunnel/     # NEPacketTunnelProvider
│   │       ├── PacketTunnelProvider.swift
│   │       ├── Info.plist
│   │       └── LumenProxyTunnel.entitlements
│   ├── macos/                    # macOS Xcode 工程 (打开即用 ✅)
│   │   ├── LumenProxy.xcodeproj/
│   │   └── LumenProxy/
│   │       ├── App.swift         # MenuBarExtra 菜单栏
│   │       ├── MacContentView.swift
│   │       ├── ProxyManager.swift
│   │       ├── SystemProxyHelper.swift  # SCPreferences 系统代理
│   │       ├── LumenBridge.h/.m
│   │       ├── Info.plist
│   │       ├── LumenProxy.entitlements
│   │       └── Assets.xcassets/
│   ├── android/                  # Android Gradle 工程 (打开即用 ✅)
│   │   ├── settings.gradle.kts
│   │   ├── build.gradle.kts
│   │   ├── gradle.properties
│   │   ├── gradle/wrapper/
│   │   └── app/
│   │       ├── build.gradle.kts
│   │       ├── libs/             # gomobile AAR 放这里
│   │       └── src/main/
│   │           ├── AndroidManifest.xml
│   │           ├── java/com/lumen/proxy/
│   │           │   ├── MainActivity.kt
│   │           │   ├── data/ProxyManager.kt
│   │           │   ├── service/LumenVpnService.kt
│   │           │   └── ui/
│   │           │       ├── MainScreen.kt     # Compose UI
│   │           │       └── theme/Theme.kt
│   │           └── res/
│   │               ├── values/{strings,styles,colors}.xml
│   │               └── mipmap-anydpi-v26/
│   ├── windows/                  # Windows WPF 工程 (打开即用 ✅)
│   │   ├── Lumen.csproj          # .NET 8 + WPF
│   │   ├── app.manifest          # 管理员权限
│   │   ├── App.xaml / App.xaml.cs
│   │   ├── MainWindow.xaml/.cs   # 主界面
│   │   ├── SubscriptionWindow.xaml/.cs  # 订阅管理
│   │   ├── SettingsWindow.xaml/.cs      # 设置
│   │   └── SystemProxy.cs        # WinINet 系统代理
│   └── config.example.yaml       # 完整客户端配置示例
└── README.md
```

## 编译和使用

### 1. Go 代理内核 (桌面端)

```bash
cd core
go build -o lumen-core .
```

### 2. Go 内核 → 移动端绑定

```bash
# 安装 gomobile
go install golang.org/x/mobile/cmd/gomobile@latest
gomobile init

# iOS (需要 macOS + Xcode)
gomobile bind -target=ios -o LumenCore.xcframework ./core

# Android
gomobile bind -target=android -o LumenCore.aar ./core
```

生成的 `LumenCore.xcframework` / `LumenCore.aar` 放入对应工程。

### 3. 服务器端

```bash
cd server
go build -o lumen-server .
./lumen-server -c config.example.yaml
```

### 4. iOS 客户端

```bash
# 用 Xcode 打开
open client/ios/LumenProxy.xcodeproj
# 选择开发者证书 → 编译运行
```

### 5. macOS 客户端

```bash
open client/macos/LumenProxy.xcodeproj
# 编译运行
```

### 6. Android 客户端

```bash
# 用 Android Studio 打开
studio client/android/
# 编译运行
```

### 7. Windows 客户端

```powershell
# 用 Visual Studio 或 dotnet CLI
cd client/windows
dotnet build
dotnet run
```

## 支持的协议

| 协议 | 客户端 | 服务器端 | 加密/TLS |
|------|--------|----------|----------|
| Shadowsocks | ✅ AEAD | ✅ AEAD | chacha20-ietf-poly1305, aes-128/256-gcm, 2022-blake3 |
| VLESS | ✅ | ✅ | TLS + WebSocket + XTLS Vision |
| Trojan | ✅ | ✅ | TLS + SHA224 认证 |

## 配置格式

见 [client/config.example.yaml](client/config.example.yaml)

支持规则类型: `domain`, `domain-suffix`, `domain-keyword`, `ip-cidr`, `geoip`, `match`

## 各平台 TUN 实现

| 平台 | 技术 | 文件 |
|------|------|------|
| iOS | NEPacketTunnelProvider | PacketTunnelProvider.swift |
| macOS | NEPacketTunnelProvider | (同 iOS) |
| Android | VpnService | LumenVpnService.kt |
| Windows | Wintun 驱动 | SystemProxy.cs (系统代理) |

## 技术选型

| 层 | 技术 | 原因 |
|----|------|------|
| 代理内核 | Go | 跨平台、高性能网络 IO、gomobile |
| iOS/macOS UI | SwiftUI | 原生、NetworkExtension |
| Android UI | Jetpack Compose | 原生、Material3 |
| Windows UI | WPF + C# | .NET 8、WinINet |
| 移动端绑定 | gomobile bind | Go → AAR/Framework |
| 配置 | YAML | 可读、Clash 生态兼容 |
