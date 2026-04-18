package mux_test

import (
	"testing"

	"github.com/xtls/runtimed-core/common"
	"github.com/xtls/runtimed-core/common/buf"
	"github.com/xtls/runtimed-core/common/mux"
	"github.com/xtls/runtimed-core/common/net"
)

func BenchmarkFrameWrite(b *testing.B) {
	frame := mux.FrameMetadata{
		Target:        net.TCPDestination(net.DomainAddress("www.example.com"), net.Port(80)),
		SessionID:     1,
		SessionStatus: mux.SessionStatusNew,
	}
	writer := buf.New()
	defer writer.Release()

	for i := 0; i < b.N; i++ {
		common.Must(frame.WriteTo(writer))
		writer.Clear()
	}
}
