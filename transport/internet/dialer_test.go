package internet_test

import (
	"context"
	"testing"

	"github.com/google/go-cmp/cmp"
	"runtimed.local/core/module-v1/common"
	"runtimed.local/core/module-v1/common/net"
	"runtimed.local/core/module-v1/testing/servers/tcp"
	. "runtimed.local/core/module-v1/transport/internet"
)

func TestDialWithLocalAddr(t *testing.T) {
	server := &tcp.Server{}
	dest, err := server.Start()
	common.Must(err)
	defer server.Close()

	conn, err := DialSystem(context.Background(), net.TCPDestination(net.LocalHostIP, dest.Port), nil)
	common.Must(err)
	if r := cmp.Diff(conn.RemoteAddr().String(), "127.0.0.1:"+dest.Port.String()); r != "" {
		t.Error(r)
	}
	conn.Close()
}
