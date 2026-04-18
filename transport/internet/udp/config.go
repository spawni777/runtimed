package udp

import (
	"github.com/xtls/runtimed-core/common"
	"github.com/xtls/runtimed-core/transport/internet"
)

func init() {
	common.Must(internet.RegisterProtocolConfigCreator(protocolName, func() interface{} {
		return new(Config)
	}))
}
