//go:build !ios

package core

import "errors"

var errNoTunnel = errors.New("the system tunnel is only available in the iOS Network Extension")

func tunnelDescriptor() (int, string, error) { return -1, "", errNoTunnel }

func duplicateTunnelFD(fd int) (int, error) { return -1, errNoTunnel }

func releaseUnusedTunnelFD(fd int, name string) {}
