package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"

	"github.com/lumen/core/config"
	core "github.com/lumen/core"
)

var (
	running    bool
	engine     *core.Engine
	cfg        *config.Config
	configPath string
)

func main() {
	runtime.LockOSThread()

	exePath, _ := os.Executable()
	exeDir := filepath.Dir(exePath)
	configPath = filepath.Join(exeDir, "config.yaml")

	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		createDefaultConfig(configPath)
		msgBox("Lumen", "已创建默认配置 config.yaml\n请编辑该文件填入你的 VPS 信息\n然后重新运行 Lumen.exe")
		return
	}

	runTray()
}

func startProxy() {
	var err error
	cfg, err = config.Load(configPath)
	if err != nil {
		msgBox("Lumen 错误", "读取配置失败:\n"+err.Error())
		return
	}

	engine, err = core.NewEngine(cfg)
	if err != nil {
		msgBox("Lumen 错误", "创建引擎失败:\n"+err.Error())
		return
	}

	if err := engine.Start(); err != nil {
		msgBox("Lumen 错误", "启动失败:\n"+err.Error())
		return
	}

	running = true
	setSystemProxy(cfg.Port)
	updateTrayTip("Lumen - 已连接")
	msgBox("Lumen", fmt.Sprintf("代理已启动!\n端口: %d\n系统代理已自动设置为 127.0.0.1:%d", cfg.Port, cfg.Port))
}

func stopProxy() {
	if engine != nil {
		engine.Stop()
		engine = nil
	}
	running = false
	clearSystemProxy()
	updateTrayTip("Lumen - 未连接")
}

func createDefaultConfig(path string) {
	content := `mode: rule
port: 7890

proxies:
  - name: "我的节点"
    type: ss
    server: YOUR_VPS_IP
    port: 8388
    cipher: chacha20-ietf-poly1305
    password: "YOUR_PASSWORD"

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
`
	os.WriteFile(path, []byte(content), 0644)
}

// 防止未使用导入
var _ = exec.Command
