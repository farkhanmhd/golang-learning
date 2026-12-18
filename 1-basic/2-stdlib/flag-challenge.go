//go:build ignore

package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	var port *int = flag.Int("port", 0, "Port")

	flag.Parse()

	if *port <= 0 || *port > 65535 {
		fmt.Fprintf(os.Stderr, "error: invalid port %d (must be between 1 and 65536)\n", *port)
		os.Exit(1)
	}

	fmt.Printf("Listening on port: %d\n", *port)
}
