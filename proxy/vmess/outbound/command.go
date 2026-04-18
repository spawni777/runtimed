package outbound

import (

	"github.com/xtls/runtimed-core/common/net"
	"github.com/xtls/runtimed-core/common/protocol"
)

// As a stub command consumer.
func (h *Handler) handleCommand(dest net.Destination, cmd protocol.ResponseCommand) {
	switch cmd.(type) {
	default:
	}
}
