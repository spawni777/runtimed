package main

import (
	"fmt"

	"github.com/xtls/runtimed-core/core"
	"github.com/xtls/runtimed-core/main/commands/base"
)

var cmdVersion = &base.Command{
	UsageLine: "{{.Exec}} version",
	Short:     "Show current version of Runtimed",
	Long: `Version prints the build information for Runtimed executables.
	`,
	Run: executeVersion,
}

func executeVersion(cmd *base.Command, args []string) {
	printVersion()
}

func printVersion() {
	version := core.VersionStatement()
	for _, s := range version {
		fmt.Println(s)
	}
}
