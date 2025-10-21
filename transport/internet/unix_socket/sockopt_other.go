//go:build !linux && !freebsd && !darwin
// +build !linux,!freebsd,!darwin

package unix_socket

import (
	"github.com/xtls/xray-core/common/net"
	"github.com/xtls/xray-core/transport/internet/stat"
)

func GetOriginalDestination(conn stat.Connection) (net.Destination, error) {
	return net.Destination{}, nil
}
