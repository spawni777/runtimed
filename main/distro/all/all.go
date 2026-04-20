package all

import (
	// The following are necessary as they register handlers in their init functions.

	// Mandatory features. Can't remove unless there are replacements.
	_ "runtimed.local/core/module-v1/app/dispatcher"
	_ "runtimed.local/core/module-v1/app/proxyman/inbound"
	_ "runtimed.local/core/module-v1/app/proxyman/outbound"

	// Default commander and all its services. This is an optional feature.
	_ "runtimed.local/core/module-v1/app/commander"
	_ "runtimed.local/core/module-v1/app/log/command"
	_ "runtimed.local/core/module-v1/app/proxyman/command"
	_ "runtimed.local/core/module-v1/app/stats/command"

	// Developer preview services
	_ "runtimed.local/core/module-v1/app/observatory/command"

	// Other optional features.
	_ "runtimed.local/core/module-v1/app/dns"
	_ "runtimed.local/core/module-v1/app/dns/fakedns"
	_ "runtimed.local/core/module-v1/app/log"
	_ "runtimed.local/core/module-v1/app/metrics"
	_ "runtimed.local/core/module-v1/app/policy"
	_ "runtimed.local/core/module-v1/app/reverse"
	_ "runtimed.local/core/module-v1/app/router"
	_ "runtimed.local/core/module-v1/app/stats"

	// Fix dependency cycle caused by core import in internet package
	_ "runtimed.local/core/module-v1/transport/internet/tagged/taggedimpl"

	// Developer preview features
	_ "runtimed.local/core/module-v1/app/observatory"

	// Inbound and outbound proxies.
	_ "runtimed.local/core/module-v1/proxy/blackhole"
	_ "runtimed.local/core/module-v1/proxy/dns"
	_ "runtimed.local/core/module-v1/proxy/dokodemo"
	_ "runtimed.local/core/module-v1/proxy/freedom"
	_ "runtimed.local/core/module-v1/proxy/http"
	_ "runtimed.local/core/module-v1/proxy/loopback"
	_ "runtimed.local/core/module-v1/proxy/shadowsocks"
	_ "runtimed.local/core/module-v1/proxy/socks"
	_ "runtimed.local/core/module-v1/proxy/trojan"
	_ "runtimed.local/core/module-v1/proxy/vless/inbound"
	_ "runtimed.local/core/module-v1/proxy/vless/outbound"
	_ "runtimed.local/core/module-v1/proxy/vmess/inbound"
	_ "runtimed.local/core/module-v1/proxy/vmess/outbound"
	_ "runtimed.local/core/module-v1/proxy/wireguard"

	// Transports
	_ "runtimed.local/core/module-v1/transport/internet/grpc"
	_ "runtimed.local/core/module-v1/transport/internet/httpupgrade"
	_ "runtimed.local/core/module-v1/transport/internet/kcp"
	_ "runtimed.local/core/module-v1/transport/internet/reality"
	_ "runtimed.local/core/module-v1/transport/internet/splithttp"
	_ "runtimed.local/core/module-v1/transport/internet/tcp"
	_ "runtimed.local/core/module-v1/transport/internet/tls"
	_ "runtimed.local/core/module-v1/transport/internet/udp"
	_ "runtimed.local/core/module-v1/transport/internet/websocket"

	// Transport headers
	_ "runtimed.local/core/module-v1/transport/internet/headers/http"
	_ "runtimed.local/core/module-v1/transport/internet/headers/noop"

	// JSON & TOML & YAML
	_ "runtimed.local/core/module-v1/main/json"
	_ "runtimed.local/core/module-v1/main/toml"
	_ "runtimed.local/core/module-v1/main/yaml"

	// Load config from file or http(s)
	_ "runtimed.local/core/module-v1/main/confloader/external"

	// Commands
	_ "runtimed.local/core/module-v1/main/commands/all"
)
