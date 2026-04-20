package all

import (
	"runtimed.local/core/module-v1/main/commands/all/api"
	"runtimed.local/core/module-v1/main/commands/all/convert"
	"runtimed.local/core/module-v1/main/commands/all/tls"
	"runtimed.local/core/module-v1/main/commands/base"
)

func init() {
	base.RootCommand.Commands = append(
		base.RootCommand.Commands,
		api.CmdAPI,
		convert.CmdConvert,
		tls.CmdTLS,
		cmdUUID,
		cmdX25519,
		cmdWG,
		cmdMLDSA65,
		cmdMLKEM768,
		cmdVLESSEnc,
	)
}
