//go:build freebsd
// +build freebsd

package tcp

import (
	"runtimed.local/core/module-v1/common/errors"
	"runtimed.local/core/module-v1/common/net"
	"runtimed.local/core/module-v1/transport/internet"
	"runtimed.local/core/module-v1/transport/internet/stat"
)

// GetOriginalDestination from tcp conn
func GetOriginalDestination(conn stat.Connection) (net.Destination, error) {
	la := conn.LocalAddr()
	ra := conn.RemoteAddr()
	ip, port, err := internet.OriginalDst(la, ra)
	if err != nil {
		return net.Destination{}, errors.New("failed to get destination").Base(err)
	}
	dest := net.TCPDestination(net.IPAddress(ip), net.Port(port))
	if !dest.IsValid() {
		return net.Destination{}, errors.New("failed to parse destination.")
	}
	return dest, nil
}
