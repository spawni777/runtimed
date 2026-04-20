package main

import (
	"fmt"

	"runtimed.local/core/module-v1/core"
	"runtimed.local/core/module-v1/main/commands/base"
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
