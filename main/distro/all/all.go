package all

import (
	// The following are necessary as they register handlers in their init functions.

	// Mandatory features. Can't remove unless there are replacements.
	_ "github.com/blackhiden/xray-core/app/dispatcher"
	_ "github.com/blackhiden/xray-core/app/proxyman/inbound"
	_ "github.com/blackhiden/xray-core/app/proxyman/outbound"

	// Default commander and all its services. This is an optional feature.
	_ "github.com/blackhiden/xray-core/app/commander"
	_ "github.com/blackhiden/xray-core/app/log/command"
	_ "github.com/blackhiden/xray-core/app/proxyman/command"
	_ "github.com/blackhiden/xray-core/app/stats/command"

	// Developer preview services
	_ "github.com/blackhiden/xray-core/app/observatory/command"

	// Other optional features.
	_ "github.com/blackhiden/xray-core/app/dns"
	_ "github.com/blackhiden/xray-core/app/dns/fakedns"
	_ "github.com/blackhiden/xray-core/app/geodata"
	_ "github.com/blackhiden/xray-core/app/log"
	_ "github.com/blackhiden/xray-core/app/metrics"
	_ "github.com/blackhiden/xray-core/app/policy"
	_ "github.com/blackhiden/xray-core/app/router"
	_ "github.com/blackhiden/xray-core/app/stats"

	// Fix dependency cycle caused by core import in internet package
	_ "github.com/blackhiden/xray-core/transport/internet/tagged/taggedimpl"

	// Developer preview features
	_ "github.com/blackhiden/xray-core/app/observatory"

	// Inbound and outbound proxies.
	_ "github.com/blackhiden/xray-core/proxy/dns"
	_ "github.com/blackhiden/xray-core/proxy/dokodemo"
	_ "github.com/blackhiden/xray-core/proxy/freedom"
	_ "github.com/blackhiden/xray-core/proxy/http"
	_ "github.com/blackhiden/xray-core/proxy/loopback"
	_ "github.com/blackhiden/xray-core/proxy/masque"
	_ "github.com/blackhiden/xray-core/proxy/shadowsocks"
	_ "github.com/blackhiden/xray-core/proxy/socks"
	_ "github.com/blackhiden/xray-core/proxy/trojan"
	_ "github.com/blackhiden/xray-core/proxy/vless/inbound"
	_ "github.com/blackhiden/xray-core/proxy/vless/outbound"
	_ "github.com/blackhiden/xray-core/proxy/vmess/inbound"
	_ "github.com/blackhiden/xray-core/proxy/vmess/outbound"
	_ "github.com/blackhiden/xray-core/proxy/wireguard"

	// Transports
	_ "github.com/blackhiden/xray-core/transport/internet/grpc"
	_ "github.com/blackhiden/xray-core/transport/internet/httpupgrade"
	_ "github.com/blackhiden/xray-core/transport/internet/kcp"
	_ "github.com/blackhiden/xray-core/transport/internet/masque"
	_ "github.com/blackhiden/xray-core/transport/internet/reality"
	_ "github.com/blackhiden/xray-core/transport/internet/splithttp"
	_ "github.com/blackhiden/xray-core/transport/internet/tcp"
	_ "github.com/blackhiden/xray-core/transport/internet/tls"
	_ "github.com/blackhiden/xray-core/transport/internet/udp"
	_ "github.com/blackhiden/xray-core/transport/internet/websocket"
	_ "github.com/blackhiden/xray-core/transport/internet/xdrive"

	// Transport headers
	_ "github.com/blackhiden/xray-core/transport/internet/headers/http"
	_ "github.com/blackhiden/xray-core/transport/internet/headers/noop"

	// JSON & TOML & YAML
	_ "github.com/blackhiden/xray-core/main/json"
	_ "github.com/blackhiden/xray-core/main/toml"
	_ "github.com/blackhiden/xray-core/main/yaml"

	// Load config from file or http(s)
	_ "github.com/blackhiden/xray-core/main/confloader/external"

	// Commands
	_ "github.com/blackhiden/xray-core/main/commands/all"
)
