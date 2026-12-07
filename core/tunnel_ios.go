//go:build ios

package core

import (
	"errors"
	"net"
	"net/netip"
	"strings"

	"golang.org/x/sys/unix"
)

const utunControl = "com.apple.net.utun_control"

func tunnelDescriptor() (int, string, error) {
	marker := netip.MustParseAddr(tunIPv4)
	var control unix.CtlInfo
	copy(control.Name[:], utunControl)
	for fd := 3; fd < 1024; fd++ {
		peer, err := unix.Getpeername(fd)
		if err != nil {
			continue
		}
		socket, isControl := peer.(*unix.SockaddrCtl)
		if !isControl {
			continue
		}
		if control.Id == 0 && unix.IoctlCtlInfo(fd, &control) != nil {
			continue
		}
		if control.Id != socket.ID {
			continue
		}
		name, err := utunName(fd)
		if err != nil || !strings.HasPrefix(name, "utun") {
			continue
		}
		iface, err := net.InterfaceByName(name)
		if err != nil {
			continue
		}
		addresses, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, address := range addresses {
			prefix, err := netip.ParsePrefix(address.String())
			if err == nil && prefix.Addr() == marker {
				return fd, name, nil
			}
		}
	}
	return -1, "", errors.New("the Network Extension utun was not found")
}

func utunName(fd int) (string, error) {
	// SYSPROTO_CONTROL and UTUN_OPT_IFNAME.
	return unix.GetsockoptString(fd, 2, 2)
}

func duplicateTunnelFD(fd int) (int, error) {
	return unix.FcntlInt(uintptr(fd), unix.F_DUPFD_CLOEXEC, 3)
}

func releaseUnusedTunnelFD(fd int, name string) {
	if actualName, err := utunName(fd); err == nil && actualName == name {
		_ = unix.Close(fd)
	}
}
