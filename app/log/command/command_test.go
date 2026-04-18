package command_test

import (
	"context"
	"testing"

	"github.com/xtls/runtimed-core/app/dispatcher"
	"github.com/xtls/runtimed-core/app/log"
	. "github.com/xtls/runtimed-core/app/log/command"
	"github.com/xtls/runtimed-core/app/proxyman"
	_ "github.com/xtls/runtimed-core/app/proxyman/inbound"
	_ "github.com/xtls/runtimed-core/app/proxyman/outbound"
	"github.com/xtls/runtimed-core/common"
	"github.com/xtls/runtimed-core/common/serial"
	"github.com/xtls/runtimed-core/core"
)

func TestLoggerRestart(t *testing.T) {
	v, err := core.New(&core.Config{
		App: []*serial.TypedMessage{
			serial.ToTypedMessage(&log.Config{}),
			serial.ToTypedMessage(&dispatcher.Config{}),
			serial.ToTypedMessage(&proxyman.InboundConfig{}),
			serial.ToTypedMessage(&proxyman.OutboundConfig{}),
		},
	})
	common.Must(err)
	common.Must(v.Start())

	server := &LoggerServer{
		V: v,
	}
	common.Must2(server.RestartLogger(context.Background(), &RestartLoggerRequest{}))
}
