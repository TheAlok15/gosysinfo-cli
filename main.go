package main

import (
	"fmt"
	"github/TheAlok15/gosysinfo-cli/internals"
	"os"
)

func main() {

	if len(os.Args) < 2 {
		fmt.Println("Commands: systeminfo | envinfo")
		return
	}

	cmd := os.Args[1]

	switch cmd {
	case "systeminfo":
		internals.GetInfo("my cli")
	case "envinfo":
		internals.ReadEnv()
	default:
		fmt.Println("Unknown command:", cmd)
		fmt.Println("Available commands: systeminfo | envinfo")
	}

}