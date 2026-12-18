//go:build ignore

package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	input := strings.NewReader("the quick brown fox jumps over the lazy dog")
	reader := bufio.NewReader(input)
	scanner := bufio.NewScanner(reader)
	scanner.Split(bufio.ScanWords)

	count := 0

	for scanner.Scan() {
		word := scanner.Text()
		if len(word) > 4 {
			count++
		}
	}

	// scanner.Split(bufio.ScanRunes)

	// oCount := 0
	// for scanner.Scan() {
	// 	char := scanner.Text()
	// 	if char == "o" {
	// 		oCount++
	// 	}
	// }

	if err := scanner.Err(); err != nil {
		fmt.Fprintln(os.Stderr, "reading input:", err)
	}

	fmt.Println("More than 4 chars:", count)
	// fmt.Println("Total o:", oCount)
}
