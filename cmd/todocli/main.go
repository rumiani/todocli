package main

import (
	"todocli/cli"
	"todocli/jsonfile"
)

func main() {
	jsonfile.JSONFileInitializer()
	cli.PromptOptions(cli.GetInput)
}
