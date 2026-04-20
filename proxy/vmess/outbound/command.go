package outbound

import (

	"runtimed.local/core/module-v1/common/net"
	"runtimed.local/core/module-v1/common/protocol"
)

// As a stub command consumer.
func (h *Handler) handleCommand(dest net.Destination, cmd protocol.ResponseCommand) {
	switch cmd.(type) {
	default:
	}
}
