package main

import (
	"fmt"
	"os"

	"github.com/containernetworking/cni/cnitool/cmd"
)

func main() {
	if err := cmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "%s\n", err)
		os.Exit(1)
	}
}
