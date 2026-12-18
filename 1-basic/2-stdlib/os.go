//go:build ignore

package main

import (
	"fmt"
	"os"
)

func main() {
	// args := os.Args
	// for _, arg := range args {
	// 	fmt.Println(arg)
	// }

	hostname, err := os.Hostname()

	if err == nil {
		fmt.Printf("Hostname: %s", hostname)
	} else {
		fmt.Printf("Error %s", err.Error())
	}
}
