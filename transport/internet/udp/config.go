package udp

import (
	"runtimed.local/core/module-v1/common"
	"runtimed.local/core/module-v1/transport/internet"
)

func init() {
	common.Must(internet.RegisterProtocolConfigCreator(protocolName, func() interface{} {
		return new(Config)
	}))
}
