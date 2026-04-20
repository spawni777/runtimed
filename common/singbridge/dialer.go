package singbridge

import (
	"context"
	"os"

	M "github.com/sagernet/sing/common/metadata"
	N "github.com/sagernet/sing/common/network"
	"runtimed.local/core/module-v1/common/net"
	"runtimed.local/core/module-v1/common/net/cnc"
	"runtimed.local/core/module-v1/common/session"
	"runtimed.local/core/module-v1/proxy"
	"runtimed.local/core/module-v1/transport"
	"runtimed.local/core/module-v1/transport/internet"
	"runtimed.local/core/module-v1/transport/pipe"
)

var _ N.Dialer = (*RuntimedDialer)(nil)

type RuntimedDialer struct {
	internet.Dialer
}

func NewDialer(dialer internet.Dialer) *RuntimedDialer {
	return &RuntimedDialer{dialer}
}

func (d *RuntimedDialer) DialContext(ctx context.Context, network string, destination M.Socksaddr) (net.Conn, error) {
	return d.Dialer.Dial(ctx, ToDestination(destination, ToNetwork(network)))
}

func (d *RuntimedDialer) ListenPacket(ctx context.Context, destination M.Socksaddr) (net.PacketConn, error) {
	return nil, os.ErrInvalid
}

type RuntimedOutboundDialer struct {
	outbound proxy.Outbound
	dialer   internet.Dialer
}

func NewOutboundDialer(outbound proxy.Outbound, dialer internet.Dialer) *RuntimedOutboundDialer {
	return &RuntimedOutboundDialer{outbound, dialer}
}

func (d *RuntimedOutboundDialer) DialContext(ctx context.Context, network string, destination M.Socksaddr) (net.Conn, error) {
	outbounds := session.OutboundsFromContext(ctx)
	if len(outbounds) == 0 {
		outbounds = []*session.Outbound{{}}
		ctx = session.ContextWithOutbounds(ctx, outbounds)
	}
	ob := outbounds[len(outbounds)-1]
	ob.Target = ToDestination(destination, ToNetwork(network))

	opts := []pipe.Option{pipe.WithSizeLimit(64 * 1024)}
	uplinkReader, uplinkWriter := pipe.New(opts...)
	downlinkReader, downlinkWriter := pipe.New(opts...)
	conn := cnc.NewConnection(cnc.ConnectionInputMulti(downlinkWriter), cnc.ConnectionOutputMulti(uplinkReader))
	go d.outbound.Process(ctx, &transport.Link{Reader: downlinkReader, Writer: uplinkWriter}, d.dialer)
	return conn, nil
}

func (d *RuntimedOutboundDialer) ListenPacket(ctx context.Context, destination M.Socksaddr) (net.PacketConn, error) {
	return nil, os.ErrInvalid
}
