package tagged

import (
	"context"

	"runtimed.local/core/module-v1/common/net"
	"runtimed.local/core/module-v1/features/routing"
)

type DialFunc func(ctx context.Context, dispatcher routing.Dispatcher, dest net.Destination, tag string) (net.Conn, error)

var Dialer DialFunc
