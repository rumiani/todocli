package main

import (
	"fmt"
	"todocli/JSONFile"
	"todocli/cli"
	"todocli/constants"
)

func main() {
	JSONFile.JSONFileInitializer()
	fmt.Print(constants.CommandList)
	cli.PromptOptions(cli.GetInput)
}
