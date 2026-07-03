# Lumen 使用手册 — 从零到翻墙

## 整体流程

```
你需要的东西:
  1. 一台 VPS (海外服务器，比如 Vultr/DigitalOcean/Linode)
  2. 你的电脑/手机 (客户端)

流程:
  VPS 上部署 Lumen Server → 生成客户端配置 → 各设备安装 Lumen 客户端 → 连接
```

---

## 第一步：服务器端部署（VPS 上操作）

### 1.1 上传文件到 VPS

```bash
# 在本地执行，把 server 目录传到 VPS
scp -r server/ root@你的VPS_IP:/opt/lumen/
```

### 1.2 在 VPS 上编译

```bash
ssh root@你的VPS_IP

cd /opt/lumen/server
# 安装 Go (如果没有)
wget https://go.dev/dl/go1.22.0.linux-amd64.tar.gz
tar -C /usr/local -xzf go1.22.0.linux-amd64.tar.gz
export PATH=$PATH:/usr/local/go/bin

# 编译
go build -o lumen-server .
```

### 1.3 修改配置

```bash
cp config.example.yaml config.yaml
vim config.yaml
```

把里面的占位值改成你自己的：

```yaml
shadowsocks:
  port: 8388
  cipher: chacha20-ietf-poly1305      # 先用这个，简单
  password: "你自己设一个密码"          # 改成你的密码

vless:
  port: 443
  uuid: "生成一个新的UUID"             # 执行 uuidgen 命令生成
  tls:
    cert: /etc/ssl/certs/cert.pem     # 需要域名+证书
    key: /etc/ssl/certs/key.pem
  websocket:
    enable: true
    path: /vless-ws
    host: your-domain.com             # 改成你的域名

trojan:
  port: 8443
  password: "你自己设一个密码"
  tls:
    cert: /etc/ssl/certs/cert.pem
    key: /etc/ssl/certs/key.pem
```

### 1.4 启动服务器

```bash
./lumen-server -c config.yaml
```

看到输出：
```
Lumen Server started:
  SS:     0.0.0.0:8388 (chacha20-ietf-poly1305)
  VLESS:  0.0.0.0:443
  Trojan: 0.0.0.0:8443
Press Ctrl+C to stop
```

### 1.5 用 systemd 设为开机自启

```bash
cat > /etc/systemd/system/lumen.service << 'UNIT'
[Unit]
Description=Lumen Proxy Server
After=network.target

[Service]
Type=simple
ExecStart=/opt/lumen/server/lumen-server -c /opt/lumen/server/config.yaml
Restart=always
RestartSec=5

[Install]
WantedBy=multi-user.target
UNIT

systemctl enable lumen
systemctl start lumen
systemctl status lumen
```

### 1.6 开放防火墙端口

```bash
# ufw
ufw allow 8388/tcp   # Shadowsocks
ufw allow 443/tcp    # VLESS
ufw allow 8443/tcp   # Trojan

# 或 iptables
iptables -A INPUT -p tcp --dport 8388 -j ACCEPT
iptables -A INPUT -p tcp --dport 443 -j ACCEPT
iptables -A INPUT -p tcp --dport 8443 -j ACCEPT
```

---

## 第二步：生成客户端配置

在本地创建配置文件，填入你 VPS 的信息：

```yaml
# config.yaml — 保存到各客户端
mode: rule
port: 7890

proxies:
  - name: "我的节点"
    type: ss
    server: 你的VPS_IP          # ← 改这里
    port: 8388                  # ← 和服务器一致
    cipher: chacha20-ietf-poly1305
    password: "你的密码"          # ← 和服务器一致

proxy-groups:
  - name: "节点选择"
    type: select
    proxies:
      - "我的节点"
      - DIRECT

rules:
  - domain-suffix,google.com,节点选择
  - domain-suffix,github.com,节点选择
  - domain-suffix,youtube.com,节点选择
  - domain-suffix,openai.com,节点选择
  - domain-keyword,google,节点选择
  - domain-suffix,baidu.com,DIRECT
  - domain-suffix,bilibili.com,DIRECT
  - match,节点选择
```

---

## 第三步：各设备使用

### macOS

```bash
# 1. 打开 Xcode 工程
open client/macos/LumenProxy.xcodeproj

# 2. 编译运行 (Cmd+R)
#    → 菜单栏出现 Lumen 图标

# 3. 把 config.yaml 放到:
#    ~/Library/Group Containers/group.com.lumen.proxy/lumen_config
#    或通过 App 内的订阅功能加载

# 4. 点击菜单栏图标 → 点启动开关
#    → 系统代理自动设置为 127.0.0.1:7890
```

### iOS

```
1. 用 Xcode 打开 client/ios/LumenProxy.xcodeproj
2. 连接 iPhone → 选择你的开发者证书
3. 编译运行到手机 (Cmd+R)
4. 在 App 里:
   - 订阅管理 → 输入你的订阅 URL → 更新
   - 或把 config.yaml 放入 App Bundle
5. 打开开关 → 连接
6. 如果用 TUN/VPN 模式:
   - 设置 → 通用 → VPN与设备管理 → 添加 VPN 配置
```

### Android

```
1. 用 Android Studio 打开 client/android/
2. 编译运行到手机
3. 把 config.yaml 放到:
   /sdcard/Lumen/config.yaml
   或通过订阅功能加载
4. 打开开关 → 系统弹出 VPN 授权对话框 → 允许
5. 手机顶部出现 VPN 钥匙图标 = 连接成功
```

### Windows

```powershell
# 1. 安装 .NET 8 SDK
#    https://dotnet.microsoft.com/download

# 2. 编译运行
cd client\windows
dotnet build
dotnet run

# 3. 把 config.yaml 放到:
#    %APPDATA%\Lumen\config.yaml

# 4. 点启动按钮
#    → 系统代理自动设置为 127.0.0.1:7890
#    → 以管理员权限运行 (app.manifest 已配置)
```

---

## 第四步：验证是否成功

### 在客户端验证

```bash
# macOS/Linux 终端测试 (代理已设为 127.0.0.1:7890)
curl -x http://127.0.0.1:7890 https://www.google.com

# 或测试 SOCKS5
curl -x socks5://127.0.0.1:7890 https://www.google.com

# 查看当前 IP
curl -x http://127.0.0.1:7890 https://ifconfig.me
# 应该显示你 VPS 的 IP
```

### 在 VPS 上验证

```bash
# 查看服务状态
systemctl status lumen

# 查看日志
journalctl -u lumen -f

# 检查端口监听
ss -tlnp | grep -E "8388|443|8443"
```

---

## 快速启动指南（最简流程）

如果你只想最快跑起来，用 Shadowsocks 就够了：

```bash
# === VPS 上 ===
# 1. 编译
cd server && go build -o lumen-server .

# 2. 写最小配置
cat > config.yaml << 'CFG'
shadowsocks:
  port: 8388
  cipher: chacha20-ietf-poly1305
  password: "my-secret-123"
vless:
  port: 0
trojan:
  port: 0
CFG

# 3. 运行
./lumen-server -c config.yaml

# === 本地 Mac 上 ===
# 4. 编译 Go 内核
cd core && go build -o lumen-core .

# 5. 直接运行内核 (SOCKS5/HTTP 代理)
./lumen-core
# 默认监听 :7890

# 6. 配置系统代理
#    系统设置 → 网络 → 代理 → HTTP/HTTPS 代理 → 127.0.0.1:7890

# 7. 测试
curl -x http://127.0.0.1:7890 https://www.google.com
```

---

## 常见问题

### Q: 连不上怎么办？

1. 检查 VPS 防火墙端口是否开放
2. 检查客户端配置的 server/port/password 是否和服务器一致
3. 在 VPS 上 `systemctl status lumen` 看服务是否在跑
4. 在客户端 `curl -x socks5://127.0.0.1:7890 https://google.com` 测试

### Q: VLESS/Trojan 需要 TLS 证书怎么办？

用 Let's Encrypt 免费申请：
```bash
apt install certbot
certbot certonly --standalone -d your-domain.com
# 证书在 /etc/letsencrypt/live/your-domain.com/
# 配置里填:
#   cert: /etc/letsencrypt/live/your-domain.com/fullchain.pem
#   key: /etc/letsencrypt/live/your-domain.com/privkey.pem
```

### Q: 不想用 TLS/VLESS，只用 Shadowsocks？

服务器配置里把 VLESS 和 Trojan 的 port 设为 0，只留 Shadowsocks。
客户端配置里只配一个 ss 类型的节点即可。

### Q: gomobile bind 怎么生成移动端绑定库？

```bash
# 安装 gomobile
go install golang.org/x/mobile/cmd/gomobile@latest
gomobile init

# iOS (在 Mac 上)
cd core
gomobile bind -target=ios -o LumenCore.xcframework .
# 把 LumenCore.xcframework 拖入 Xcode 工程

# Android
gomobile bind -target=android -o LumenCore.aar .
# 把 LumenCore.aar 放入 client/android/app/libs/
```

### Q: 怎么让 Go 内核直接在本机跑（不用 GUI 客户端）？

```bash
cd core
go build -o lumen-core .
# 编辑配置文件
vim config.yaml  # 填入你的 VPS 信息
# 运行
./lumen-core
# 然后设置系统代理为 127.0.0.1:7890 即可
```
