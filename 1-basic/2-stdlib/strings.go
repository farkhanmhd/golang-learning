//go:build ignore

package main

import (
	"fmt"
	"strings"
)

func main() {
	fmt.Println(strings.Contains("Test strings", "Test"))
	fmt.Println(strings.Split("Test strings", " "))
	fmt.Println(strings.ToLower("Test Strings"))
	fmt.Println(strings.Trim("    Test Strings       ", " "))
	fmt.Println(strings.ReplaceAll("Test Strings Test Strings2", "Test", "Updated"))
}
