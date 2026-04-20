package command_test

import (
	"context"
	"testing"

	"runtimed.local/core/module-v1/app/dispatcher"
	"runtimed.local/core/module-v1/app/log"
	. "runtimed.local/core/module-v1/app/log/command"
	"runtimed.local/core/module-v1/app/proxyman"
	_ "runtimed.local/core/module-v1/app/proxyman/inbound"
	_ "runtimed.local/core/module-v1/app/proxyman/outbound"
	"runtimed.local/core/module-v1/common"
	"runtimed.local/core/module-v1/common/serial"
	"runtimed.local/core/module-v1/core"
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
