package core

import (
	"context"
	"errors"
	"net/netip"

	"github.com/sagernet/sing-box/adapter"
	"github.com/sagernet/sing-box/option"
	tun "github.com/sagernet/sing-tun"
	"github.com/sagernet/sing/common/control"
	"github.com/sagernet/sing/common/logger"
	"github.com/sagernet/sing/common/x/list"
)

var errUnavailable = errors.New("this feature is unavailable in the iOS packet tunnel")

var _ adapter.PlatformInterface = (*tunnelPlatform)(nil)

type tunnelPlatform struct {
	fd   int
	name string
}

func (p *tunnelPlatform) Initialize(adapter.NetworkManager) error     { return nil }
func (p *tunnelPlatform) UsePlatformAutoDetectInterfaceControl() bool { return true }
func (p *tunnelPlatform) AutoDetectInterfaceControl(int) error        { return nil }
func (p *tunnelPlatform) UsePlatformInterface() bool                  { return true }

func (p *tunnelPlatform) OpenInterface(options *tun.Options, _ option.TunPlatformOptions) (tun.Tun, error) {
	fd, err := duplicateTunnelFD(p.fd)
	if err != nil {
		return nil, err
	}
	options.Name = p.name
	options.FileDescriptor = fd
	if options.InterfaceMonitor != nil {
		options.InterfaceMonitor.RegisterMyInterface(p.name)
	}
	device, err := tun.New(*options)
	if err != nil {
		releaseUnusedTunnelFD(fd, p.name)
	}
	return device, err
}

func (p *tunnelPlatform) ProcessPlatformOptions(option.TunPlatformOptions) error { return nil }
func (p *tunnelPlatform) UsePlatformDefaultInterfaceMonitor() bool               { return true }
func (p *tunnelPlatform) CreateDefaultInterfaceMonitor(logger.Logger) tun.DefaultInterfaceMonitor {
	return &interfaceMonitor{name: p.name}
}
func (p *tunnelPlatform) UsePlatformNetworkInterfaces() bool { return false }
func (p *tunnelPlatform) NetworkInterfaces() ([]adapter.NetworkInterface, error) {
	return nil, errUnavailable
}
func (p *tunnelPlatform) UnderNetworkExtension() bool                     { return true }
func (p *tunnelPlatform) NetworkExtensionIncludeAllNetworks() bool        { return false }
func (p *tunnelPlatform) ClearDNSCache()                                  {}
func (p *tunnelPlatform) RequestPermissionForWIFIState() error            { return errUnavailable }
func (p *tunnelPlatform) ReadWIFIState(context.Context) adapter.WIFIState { return adapter.WIFIState{} }
func (p *tunnelPlatform) UsePlatformConnectionOwnerFinder() bool          { return false }
func (p *tunnelPlatform) FindConnectionOwner(*adapter.FindConnectionOwnerRequest) (*adapter.ConnectionOwner, error) {
	return nil, errUnavailable
}
func (p *tunnelPlatform) UsePlatformWIFIMonitor() bool                 { return false }
func (p *tunnelPlatform) UsePlatformNotification() bool                { return false }
func (p *tunnelPlatform) SendNotification(*adapter.Notification) error { return errUnavailable }
func (p *tunnelPlatform) CancelNotification(string, int32) error       { return errUnavailable }
func (p *tunnelPlatform) MyInterfaceAddress() []netip.Addr {
	return []netip.Addr{netip.MustParseAddr(tunIPv4), netip.MustParsePrefix(tunIPv6CIDR).Addr()}
}
func (p *tunnelPlatform) UsePlatformNeighborResolver() bool { return false }
func (p *tunnelPlatform) StartNeighborMonitor(adapter.NeighborUpdateListener) error {
	return errUnavailable
}
func (p *tunnelPlatform) CloseNeighborMonitor(adapter.NeighborUpdateListener) error { return nil }
func (p *tunnelPlatform) UsePlatformShell() bool                                    { return false }
func (p *tunnelPlatform) CheckPlatformShell() error                                 { return errUnavailable }
func (p *tunnelPlatform) OpenShellSession(*adapter.PlatformUser, string, []string, string, int32, int32) (adapter.ShellSession, error) {
	return nil, errUnavailable
}
func (p *tunnelPlatform) LookupUser(string) (*adapter.PlatformUser, error) {
	return nil, errUnavailable
}
func (p *tunnelPlatform) LookupSFTPServer() (string, error)     { return "", errUnavailable }
func (p *tunnelPlatform) ReadSystemSSHHostKey() ([]byte, error) { return nil, errUnavailable }
func (p *tunnelPlatform) TailscaleHostname() string             { return "" }
func (p *tunnelPlatform) UsePlatformBridge() bool               { return false }
func (p *tunnelPlatform) CreateBridge(adapter.BridgeOptions) (adapter.BridgeSession, error) {
	return nil, errUnavailable
}

// Network Extension owns the routes and outbound interface selection.
type interfaceMonitor struct {
	name string
}

var _ tun.DefaultInterfaceMonitor = (*interfaceMonitor)(nil)

func (m *interfaceMonitor) Start() error                         { return nil }
func (m *interfaceMonitor) Close() error                         { return nil }
func (m *interfaceMonitor) DefaultInterface() *control.Interface { return nil }
func (m *interfaceMonitor) OverrideAndroidVPN() bool             { return false }
func (m *interfaceMonitor) AndroidVPNEnabled() bool              { return false }
func (m *interfaceMonitor) RegisterCallback(callback tun.DefaultInterfaceUpdateCallback) *list.Element[tun.DefaultInterfaceUpdateCallback] {
	return nil
}
func (m *interfaceMonitor) UnregisterCallback(*list.Element[tun.DefaultInterfaceUpdateCallback]) {}
func (m *interfaceMonitor) RegisterMyInterface(string)                                           {}
func (m *interfaceMonitor) MyInterfaces() []string                                               { return []string{m.name} }
