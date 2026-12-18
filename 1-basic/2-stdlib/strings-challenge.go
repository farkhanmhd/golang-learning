//go:build ignore

package main

import (
	"fmt"
	"strings"
)

func ParseConfigLine(line string) (key, value string, err error) {
	splitted := strings.SplitN(line, "=", 2)

	if len(splitted) != 2 {
		return "", "", fmt.Errorf("invalid config line %q", line)
	}

	key = strings.ToLower(strings.TrimSpace(splitted[0]))
	value = strings.TrimSpace(splitted[1])

	if key == "" {
		return "", "", fmt.Errorf("config line missing key: %q", line)
	}

	return key, value, nil
}

func main() {
	testCases := []string{
		"   Username = admin",
		"password=secret=123",
		"broken-line",
		"=value=123",
	}

	for _, line := range testCases {
		key, value, err := ParseConfigLine(line)
		if err != nil {
			fmt.Printf("ERROR: %v\n", err)
			continue
		}
		fmt.Printf("KEY: %q | VALUE: %q\n", key, value)
	}
}
