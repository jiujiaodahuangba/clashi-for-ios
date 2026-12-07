package core

import (
	"context"
	"os"

	box "github.com/sagernet/sing-box"
	"github.com/sagernet/sing-box/adapter"
	"github.com/sagernet/sing-box/include"
	"github.com/sagernet/sing-box/option"
	singjson "github.com/sagernet/sing/common/json"
	"github.com/sagernet/sing/service"
	"github.com/sagernet/sing/service/filemanager"
)

func singBoxContext(workDir string) context.Context {
	ctx := filemanager.WithDefault(context.Background(), workDir, workDir, os.Getuid(), os.Getgid())
	return box.Context(ctx, include.InboundRegistry(), include.OutboundRegistry(), include.EndpointRegistry(),
		include.DNSTransportRegistry(), include.ServiceRegistry(), include.CertificateProviderRegistry())
}

func startSingBox(input, workDir string, fd int, name string) (func(), error) {
	data, err := singBoxConfig(input)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithCancel(singBoxContext(workDir))
	ctx = service.ContextWith[adapter.PlatformInterface](ctx, &tunnelPlatform{fd: fd, name: name})
	options, err := singjson.UnmarshalExtendedContext[option.Options](ctx, data)
	if err != nil {
		cancel()
		return nil, err
	}
	instance, err := box.New(box.Options{Context: ctx, Options: options})
	if err != nil {
		cancel()
		return nil, err
	}
	stop := func() {
		_ = instance.Close()
		cancel()
	}
	if err = instance.Start(); err != nil {
		stop()
		return nil, err
	}
	return stop, nil
}
