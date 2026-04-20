//go:build !windows && !linux && !android

package net

import (
	"runtimed.local/core/module-v1/common/errors"
)

func FindProcess(network, srcIP string, srcPort uint16, destIP string, destPort uint16) (int, string, string, error) {
	return 0, "", "", errors.New("process lookup is not supported on this platform")
}
