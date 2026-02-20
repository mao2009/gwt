package main

import (
	"gwt/cmd"
	"os"
)

func main() {
	if err := cmd.Execute().Execute(); err != nil {
		os.Exit(1)
	}
}
