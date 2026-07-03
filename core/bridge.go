package core

import (
	"github.com/lumen/core/config"

	"fmt"
)

// Bridge 是给 gomobile 绑定用的 API 层
// iOS/Android 通过 gomobile bind 调用这些方法
type Bridge struct {
	engine *Engine
}

func NewBridge() *Bridge {
	return &Bridge{}
}

// StartFromYAML 从 YAML 字符串启动代理引擎
func (b *Bridge) StartFromYAML(yamlStr string) error {
	cfg, err := config.FromYAML(yamlStr)
	if err != nil {
		return err
	}
	engine, err := NewEngine(cfg)
	if err != nil {
		return err
	}
	if err := engine.Start(); err != nil {
		return err
	}
	b.engine = engine
	return nil
}

func (b *Bridge) Stop() {
	if b.engine != nil {
		b.engine.Stop()
		b.engine = nil
	}
}

func (b *Bridge) IsRunning() bool {
	return b.engine != nil && b.engine.running.Load()
}

func (b *Bridge) SelectProxy(group, proxyName string) {
	if b.engine != nil {
		b.engine.GetRouter().SelectGroup(group, proxyName)
	}
}

func (b *Bridge) GetStatsJSON() string {
	if b.engine == nil {
		return "{}"
	}
	s := b.engine.GetStats()
	return fmt.Sprintf(`{"upload":%d,"download":%d,"connects":%d}`, s.Upload, s.Download, s.Connects)
}

func (b *Bridge) Version() string {
	return "0.1.0"
}
