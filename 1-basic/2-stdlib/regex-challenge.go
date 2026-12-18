//go:build ignore

package main

import (
	"fmt"
	"regexp"
)

var emailPattern *regexp.Regexp = regexp.MustCompile(`^([a-zA-Z0-9._]+)@([a-zA-Z0-9.-]+)$`)

func ParseEmail(email string) (user string, domain string, err error) {
	resultSlice := emailPattern.FindStringSubmatch(email)

	if len(resultSlice) != 3 {
		return "", "", fmt.Errorf("invalid email format")
	}

	return resultSlice[1], resultSlice[2], nil
}

func main() {
	testCases := []string{"farkhan@example.com", "not-an-email"}
	for i := range testCases {
		username, domain, err := ParseEmail(testCases[i])

		if err != nil {
			fmt.Println(err)
		} else {
			fmt.Println(username, domain)
		}
	}
}
