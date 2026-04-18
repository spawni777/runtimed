package core_test

import (
	"testing"

	"github.com/xtls/runtimed-core/app/dispatcher"
	"github.com/xtls/runtimed-core/app/proxyman"
	"github.com/xtls/runtimed-core/common"
	"github.com/xtls/runtimed-core/common/net"
	"github.com/xtls/runtimed-core/common/protocol"
	"github.com/xtls/runtimed-core/common/serial"
	"github.com/xtls/runtimed-core/common/uuid"
	. "github.com/xtls/runtimed-core/core"
	"github.com/xtls/runtimed-core/features/dns"
	"github.com/xtls/runtimed-core/features/dns/localdns"
	_ "github.com/xtls/runtimed-core/main/distro/all"
	"github.com/xtls/runtimed-core/proxy/dokodemo"
	"github.com/xtls/runtimed-core/proxy/vmess"
	"github.com/xtls/runtimed-core/proxy/vmess/outbound"
	"github.com/xtls/runtimed-core/testing/servers/tcp"
	"google.golang.org/protobuf/proto"
)

func TestRuntimedDependency(t *testing.T) {
	instance := new(Instance)

	wait := make(chan bool, 1)
	instance.RequireFeatures(func(d dns.Client) {
		if d == nil {
			t.Error("expected dns client fulfilled, but actually nil")
		}
		wait <- true
	}, false)
	instance.AddFeature(localdns.New())
	<-wait
}

func TestRuntimedClose(t *testing.T) {
	port := tcp.PickPort()

	userID := uuid.New()
	config := &Config{
		App: []*serial.TypedMessage{
			serial.ToTypedMessage(&dispatcher.Config{}),
			serial.ToTypedMessage(&proxyman.InboundConfig{}),
			serial.ToTypedMessage(&proxyman.OutboundConfig{}),
		},
		Inbound: []*InboundHandlerConfig{
			{
				ReceiverSettings: serial.ToTypedMessage(&proxyman.ReceiverConfig{
					PortList: &net.PortList{
						Range: []*net.PortRange{net.SinglePortRange(port)},
					},
					Listen: net.NewIPOrDomain(net.LocalHostIP),
				}),
				ProxySettings: serial.ToTypedMessage(&dokodemo.Config{
					Address:  net.NewIPOrDomain(net.LocalHostIP),
					Port:     uint32(0),
					Networks: []net.Network{net.Network_TCP},
				}),
			},
		},
		Outbound: []*OutboundHandlerConfig{
			{
				ProxySettings: serial.ToTypedMessage(&outbound.Config{
					Receiver: &protocol.ServerEndpoint{
						Address: net.NewIPOrDomain(net.LocalHostIP),
						Port:    uint32(0),
						User:  &protocol.User{
							Account: serial.ToTypedMessage(&vmess.Account{
								Id: userID.String(),
							}),
						},
					},
				}),
			},
		},
	}

	cfgBytes, err := proto.Marshal(config)
	common.Must(err)

	server, err := StartInstance("protobuf", cfgBytes)
	common.Must(err)
	server.Close()
}
