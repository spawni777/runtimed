package conf_test

import (
	"testing"

	"github.com/xtls/runtimed-core/common/net"
	"github.com/xtls/runtimed-core/common/protocol"
	"github.com/xtls/runtimed-core/common/serial"
	. "github.com/xtls/runtimed-core/infra/conf"
	"github.com/xtls/runtimed-core/proxy/shadowsocks"
)

func TestShadowsocksServerConfigParsing(t *testing.T) {
	creator := func() Buildable {
		return new(ShadowsocksServerConfig)
	}

	runMultiTestCase(t, []TestCase{
		{
			Input: `{
				"method": "aes-256-GCM",
				"password": "runtimed-password"
			}`,
			Parser: loadJSON(creator),
			Output: &shadowsocks.ServerConfig{
				Users: []*protocol.User{{
					Account: serial.ToTypedMessage(&shadowsocks.Account{
						CipherType: shadowsocks.CipherType_AES_256_GCM,
						Password:   "runtimed-password",
					}),
				}},
				Network: []net.Network{net.Network_TCP},
			},
		},
	})
}
