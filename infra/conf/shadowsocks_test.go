package conf_test

import (
	"testing"

	"runtimed.local/core/module-v1/common/net"
	"runtimed.local/core/module-v1/common/protocol"
	"runtimed.local/core/module-v1/common/serial"
	. "runtimed.local/core/module-v1/infra/conf"
	"runtimed.local/core/module-v1/proxy/shadowsocks"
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
