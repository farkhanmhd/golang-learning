//go:build ignore

package main

import "fmt"

type Address struct {
	City, Province, Country string
}

func main() {
	var address1 Address = Address{"Siantar", "North Sumatera", "Indonesia"}
	var address2 *Address = &address1

	address2.City = "Medan"

	*address2 = Address{"Jakarta", "DKI Jakarta", "Indonesia"}

	fmt.Println(address1)
	fmt.Println(address2)
}
