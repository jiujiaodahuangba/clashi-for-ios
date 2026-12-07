package core

import (
	"os"
	"runtime/debug"
	"sync"
)

var lifecycle struct {
	sync.Mutex
	close func()
}

// Start is the gomobile entry point. Its return value is safe to show in the UI.
func Start(kind, configuration, workDir string) string {
	lifecycle.Lock()
	defer lifecycle.Unlock()

	if lifecycle.close != nil {
		return "内核已启动。"
	}
	if kind != "mihomo" && kind != "sing-box" {
		return "无法识别配置对应的内核。"
	}
	if err := os.MkdirAll(workDir, 0o700); err != nil {
		return "无法创建内核运行目录。"
	}
	fd, name, err := tunnelDescriptor()
	if err != nil {
		return "无法取得系统 VPN 隧道。请在 iPhone 或 iPad 真机上重试。"
	}

	// The extension has a smaller memory budget than the foreground app.
	debug.SetMemoryLimit(32 << 20)
	debug.SetGCPercent(35)
	switch kind {
	case "mihomo":
		lifecycle.close, err = startMihomo(configuration, workDir, fd, name)
	case "sing-box":
		lifecycle.close, err = startSingBox(configuration, workDir, fd, name)
	}
	if err != nil {
		return kind + " 启动失败。请检查配置格式、支持的协议和配置引用的资源。"
	}
	return ""
}

func Stop() {
	lifecycle.Lock()
	defer lifecycle.Unlock()

	if lifecycle.close != nil {
		lifecycle.close()
		lifecycle.close = nil
	}
}
