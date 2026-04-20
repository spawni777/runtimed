package core_test

import (
	"testing"

	"runtimed.local/core/module-v1/app/dispatcher"
	"runtimed.local/core/module-v1/app/proxyman"
	"runtimed.local/core/module-v1/common"
	"runtimed.local/core/module-v1/common/net"
	"runtimed.local/core/module-v1/common/protocol"
	"runtimed.local/core/module-v1/common/serial"
	"runtimed.local/core/module-v1/common/uuid"
	. "runtimed.local/core/module-v1/core"
	"runtimed.local/core/module-v1/features/dns"
	"runtimed.local/core/module-v1/features/dns/localdns"
	_ "runtimed.local/core/module-v1/main/distro/all"
	"runtimed.local/core/module-v1/proxy/dokodemo"
	"runtimed.local/core/module-v1/proxy/vmess"
	"runtimed.local/core/module-v1/proxy/vmess/outbound"
	"runtimed.local/core/module-v1/testing/servers/tcp"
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
