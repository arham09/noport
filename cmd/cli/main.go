package main

import "github.com/arham09/noport/cmd/cli/command"

var version = "dev"

func main() {
	command.SetVersion(version)
	command.Execute()
}
