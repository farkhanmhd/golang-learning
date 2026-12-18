//go:build ignore

package main

import "fmt"

type Customer struct {
	Name, Address string
	Age           int
}

type Address struct {
	City, Province, Country string
}

func main() {
	days := [...]string{"Senin", "Selasa", "Rabu", "Kamis", "Jumat", "Sabtu", "Minggu"}
	daySlice1 := days[5:]

	daySlice2 := append(daySlice1, "Libur Baru")
	daySlice2[0] = "Sabtu Lama"

	fmt.Println(days[5])
}
