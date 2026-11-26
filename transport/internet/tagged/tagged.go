package tagged

import (
	"context"

	"github.com/blackhiden/xray-core/common/net"
	"github.com/blackhiden/xray-core/features/routing"
)

type DialFunc func(ctx context.Context, dispatcher routing.Dispatcher, dest net.Destination, tag string) (net.Conn, error)

var Dialer DialFunc
