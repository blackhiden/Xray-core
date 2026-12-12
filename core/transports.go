package core

import (
	"github.com/blackhiden/xray-core/transport/internet"
	"github.com/blackhiden/xray-core/transport/internet/grpc"
	"github.com/blackhiden/xray-core/transport/internet/httpupgrade"
	"github.com/blackhiden/xray-core/transport/internet/hysteria"
	"github.com/blackhiden/xray-core/transport/internet/kcp"
	"github.com/blackhiden/xray-core/transport/internet/masque"
	"github.com/blackhiden/xray-core/transport/internet/splithttp"
	"github.com/blackhiden/xray-core/transport/internet/tcp"
	"github.com/blackhiden/xray-core/transport/internet/udp"
	"github.com/blackhiden/xray-core/transport/internet/websocket"
	"github.com/blackhiden/xray-core/transport/internet/xdrive"
)

// Transports provides the built-in transport table shared with internet.Transports.
// Update entries before building transport configurations or starting connections.
var Transports = map[string]internet.Transport{
	"tcp":            {NewConfig: func() interface{} { return new(tcp.Config) }, Dial: tcp.Dial, Listen: tcp.ListenTCP},
	"websocket":      {NewConfig: func() interface{} { return new(websocket.Config) }, Dial: websocket.Dial, Listen: websocket.ListenWS},
	"httpupgrade":    {NewConfig: func() interface{} { return new(httpupgrade.Config) }, Dial: httpupgrade.Dial, Listen: httpupgrade.ListenHTTPUpgrade},
	"splithttp":      {NewConfig: func() interface{} { return new(splithttp.Config) }, Dial: splithttp.Dial, Listen: splithttp.ListenXH},
	"grpc":           {NewConfig: func() interface{} { return new(grpc.Config) }, Dial: grpc.Dial, Listen: grpc.Listen},
	kcp.ProtocolName: {NewConfig: kcp.NewConfig, Dial: kcp.DialKCP, Listen: kcp.ListenKCP},
	"hysteria":       {NewConfig: hysteria.NewConfig, Dial: hysteria.Dial, Listen: hysteria.Listen},
	"masque":         {NewConfig: masque.NewConfig, Dial: masque.Dial, Listen: masque.Listen},
	"xdrive":         {NewConfig: func() interface{} { return new(xdrive.Config) }, Dial: xdrive.Dial, Listen: xdrive.Serve},
	"udp":            {NewConfig: func() interface{} { return new(udp.Config) }, Dial: udp.Dial, Listen: nil},
}

func init() {
	internet.Transports = Transports
}
