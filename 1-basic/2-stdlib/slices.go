//go:build ignore

package main

import (
	"fmt"
	"slices"
)

func main() {
	names := []string{"Farkhan", "Michael", "Chris", "Eric", "Doni", "Haikal", "Daffa"}
	values := []int{100, 95, 80, 90}

	fmt.Println(slices.Min(names))
	fmt.Println(slices.Min(values))
	fmt.Println(slices.Max(names))
	fmt.Println(slices.Contains(names, "Michael"))
	fmt.Println(slices.Index(names, "Ujang"))
	fmt.Println(slices.Index(names, "Doni"))
}
