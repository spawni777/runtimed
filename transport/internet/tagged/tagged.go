package tagged

import (
	"context"

	"github.com/xtls/runtimed-core/common/net"
	"github.com/xtls/runtimed-core/features/routing"
)

type DialFunc func(ctx context.Context, dispatcher routing.Dispatcher, dest net.Destination, tag string) (net.Conn, error)

var Dialer DialFunc
