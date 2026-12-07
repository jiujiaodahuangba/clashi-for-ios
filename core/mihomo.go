package core

import (
	"github.com/metacubex/mihomo/config"
	mihomo "github.com/metacubex/mihomo/constant"
	"github.com/metacubex/mihomo/hub/executor"
	"github.com/metacubex/mihomo/listener/sing_tun"
	"github.com/metacubex/mihomo/tunnel"
)

func startMihomo(input, workDir string, fd int, name string) (func(), error) {
	mihomo.SetHomeDir(workDir)
	ownedFD, err := duplicateTunnelFD(fd)
	if err != nil {
		return nil, err
	}
	started := false
	defer func() {
		if !started {
			releaseUnusedTunnelFD(ownedFD, name)
		}
	}()
	data, err := mihomoConfig(input, ownedFD)
	if err != nil {
		return nil, err
	}
	cfg, err := config.Parse(data)
	if err != nil {
		return nil, err
	}
	tunConfig := cfg.General.Tun
	cfg.General.Tun.Enable = false
	executor.ApplyConfig(cfg, true)
	device, err := sing_tun.New(tunConfig, tunnel.Tunnel)
	if err != nil {
		executor.Shutdown()
		return nil, err
	}
	started = true
	return func() {
		_ = device.Close()
		executor.Shutdown()
	}, nil
}
