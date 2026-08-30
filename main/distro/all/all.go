package all

import (
	// The following are necessary as they register handlers in their init functions.

	// Mandatory features. Can't remove unless there are replacements.
	_ "github.com/arsydoni4326-alt/xray-core/app/dispatcher"
	_ "github.com/arsydoni4326-alt/xray-core/app/proxyman/inbound"
	_ "github.com/arsydoni4326-alt/xray-core/app/proxyman/outbound"

	// Default commander and all its services. This is an optional feature.
	_ "github.com/arsydoni4326-alt/xray-core/app/commander"
	_ "github.com/arsydoni4326-alt/xray-core/app/log/command"
	_ "github.com/arsydoni4326-alt/xray-core/app/proxyman/command"
	_ "github.com/arsydoni4326-alt/xray-core/app/stats/command"

	// Developer preview services
	_ "github.com/arsydoni4326-alt/xray-core/app/observatory/command"

	// Other optional features.
	_ "github.com/arsydoni4326-alt/xray-core/app/dns"
	_ "github.com/arsydoni4326-alt/xray-core/app/dns/fakedns"
	_ "github.com/arsydoni4326-alt/xray-core/app/geodata"
	_ "github.com/arsydoni4326-alt/xray-core/app/log"
	_ "github.com/arsydoni4326-alt/xray-core/app/metrics"
	_ "github.com/arsydoni4326-alt/xray-core/app/policy"
	_ "github.com/arsydoni4326-alt/xray-core/app/reverse"
	_ "github.com/arsydoni4326-alt/xray-core/app/router"
	_ "github.com/arsydoni4326-alt/xray-core/app/stats"

	// Fix dependency cycle caused by core import in internet package
	_ "github.com/arsydoni4326-alt/xray-core/transport/internet/tagged/taggedimpl"

	// Developer preview features
	_ "github.com/arsydoni4326-alt/xray-core/app/observatory"

	// Inbound and outbound proxies.
	_ "github.com/arsydoni4326-alt/xray-core/proxy/blackhole"
	_ "github.com/arsydoni4326-alt/xray-core/proxy/dns"
	_ "github.com/arsydoni4326-alt/xray-core/proxy/dokodemo"
	_ "github.com/arsydoni4326-alt/xray-core/proxy/freedom"
	_ "github.com/arsydoni4326-alt/xray-core/proxy/http"
	_ "github.com/arsydoni4326-alt/xray-core/proxy/loopback"
	_ "github.com/arsydoni4326-alt/xray-core/proxy/shadowsocks"
	_ "github.com/arsydoni4326-alt/xray-core/proxy/socks"
	_ "github.com/arsydoni4326-alt/xray-core/proxy/trojan"
	_ "github.com/arsydoni4326-alt/xray-core/proxy/vless/inbound"
	_ "github.com/arsydoni4326-alt/xray-core/proxy/vless/outbound"
	_ "github.com/arsydoni4326-alt/xray-core/proxy/vmess/inbound"
	_ "github.com/arsydoni4326-alt/xray-core/proxy/vmess/outbound"
	_ "github.com/arsydoni4326-alt/xray-core/proxy/wireguard"

	// Transports
	_ "github.com/arsydoni4326-alt/xray-core/transport/internet/grpc"
	_ "github.com/arsydoni4326-alt/xray-core/transport/internet/httpupgrade"
	_ "github.com/arsydoni4326-alt/xray-core/transport/internet/kcp"
	_ "github.com/arsydoni4326-alt/xray-core/transport/internet/reality"
	_ "github.com/arsydoni4326-alt/xray-core/transport/internet/splithttp"
	_ "github.com/arsydoni4326-alt/xray-core/transport/internet/tcp"
	_ "github.com/arsydoni4326-alt/xray-core/transport/internet/tls"
	_ "github.com/arsydoni4326-alt/xray-core/transport/internet/udp"
	_ "github.com/arsydoni4326-alt/xray-core/transport/internet/websocket"

	// Transport headers
	_ "github.com/arsydoni4326-alt/xray-core/transport/internet/headers/http"
	_ "github.com/arsydoni4326-alt/xray-core/transport/internet/headers/noop"

	// JSON & TOML & YAML
	_ "github.com/arsydoni4326-alt/xray-core/main/json"
	_ "github.com/arsydoni4326-alt/xray-core/main/toml"
	_ "github.com/arsydoni4326-alt/xray-core/main/yaml"

	// Load config from file or http(s)
	_ "github.com/arsydoni4326-alt/xray-core/main/confloader/external"

	// Commands
	_ "github.com/arsydoni4326-alt/xray-core/main/commands/all"
)
