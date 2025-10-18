package main

import (
	"fmt"
	"os"

	"jeannie/cmd"
)

var version = "0.1.0"

func main() {
	if err := cmd.Execute(version); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
