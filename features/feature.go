package features

import (
	"runtimed.local/core/module-v1/common"
)

// Feature is the interface for Runtimed features. All features must implement this interface.
// All existing features have an implementation in app directory. These features can be replaced by third-party ones.
type Feature interface {
	common.HasType
	common.Runnable
}
