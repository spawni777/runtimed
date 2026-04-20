package hysteria

import (
	"runtimed.local/core/module-v1/transport/internet/hysteria/padding"
)

var (
	tcpRequestPadding  = padding.Padding{Min: 64, Max: 512}
	tcpResponsePadding = padding.Padding{Min: 128, Max: 1024}
)
