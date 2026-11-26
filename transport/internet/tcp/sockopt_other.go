//go:build !linux && !freebsd && !darwin

package tcp

import (
	"github.com/blackhiden/xray-core/common/net"
	"github.com/blackhiden/xray-core/transport/internet/stat"
)

func GetOriginalDestination(conn stat.Connection) (net.Destination, error) {
	return net.Destination{}, nil
}
