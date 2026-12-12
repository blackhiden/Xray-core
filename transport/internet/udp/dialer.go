package udp

import (
	"context"

	"github.com/blackhiden/xray-core/common/net"
	"github.com/blackhiden/xray-core/transport/internet"
	"github.com/blackhiden/xray-core/transport/internet/stat"
)

func Dial(ctx context.Context, dest net.Destination, streamSettings *internet.MemoryStreamConfig) (stat.Connection, error) {
	var sockopt *internet.SocketConfig
	if streamSettings != nil {
		if streamSettings.FinalMask != nil {
			return streamSettings.FinalMask.DialUDP(ctx, dest)
		}
		sockopt = streamSettings.SocketSettings
	}
	return internet.DialSystem(ctx, dest, sockopt)
}
