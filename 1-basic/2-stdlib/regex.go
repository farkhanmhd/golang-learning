//go:build ignore

package main

import (
	"fmt"
	"regexp"
)

func main() {
	var regex *regexp.Regexp = regexp.MustCompile(`f[a-z]n`)

	fmt.Println(regex.MatchString("faasdasdn"))
	fmt.Println(regex.MatchString("fdn"))
	fmt.Println(regex.MatchString("fXn"))

	fmt.Println(regex.FindAllString("fan fbn fcn fdn f3n ffn fGn", 10))
}
