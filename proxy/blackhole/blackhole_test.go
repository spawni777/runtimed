package blackhole_test

import (
	"context"
	"testing"

	"runtimed.local/core/module-v1/common"
	"runtimed.local/core/module-v1/common/buf"
	"runtimed.local/core/module-v1/common/serial"
	"runtimed.local/core/module-v1/common/session"
	"runtimed.local/core/module-v1/proxy/blackhole"
	"runtimed.local/core/module-v1/transport"
	"runtimed.local/core/module-v1/transport/pipe"
)

func TestBlackholeHTTPResponse(t *testing.T) {
	ctx := session.ContextWithOutbounds(context.Background(), []*session.Outbound{{}})
	handler, err := blackhole.New(ctx, &blackhole.Config{
		Response: serial.ToTypedMessage(&blackhole.HTTPResponse{}),
	})
	common.Must(err)

	reader, writer := pipe.New(pipe.WithoutSizeLimit())

	var mb buf.MultiBuffer
	var rerr error
	go func() {
		b, e := reader.ReadMultiBuffer()
		mb = b
		rerr = e
	}()

	link := transport.Link{
		Reader: reader,
		Writer: writer,
	}
	common.Must(handler.Process(ctx, &link, nil))
	common.Must(rerr)
	if mb.IsEmpty() {
		t.Error("expect http response, but nothing")
	}
}
