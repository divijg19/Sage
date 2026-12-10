package main

import (
	"fmt"
	"os"

	"github.com/divijg19/sage/internal/cli"
)

func main() {
	if err := cli.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "sage:", err)
		os.Exit(1)
	}
}
