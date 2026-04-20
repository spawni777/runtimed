package udp

import (
	"runtimed.local/core/module-v1/common/buf"
	"runtimed.local/core/module-v1/common/net"
)

// Packet is a UDP packet together with its source and destination address.
type Packet struct {
	Payload *buf.Buffer
	Source  net.Destination
	Target  net.Destination
}
