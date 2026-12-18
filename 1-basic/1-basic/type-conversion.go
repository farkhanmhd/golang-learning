//go:build ignore

package main

import "fmt"

func main() {
	// var value32 int32 = 32768
	// var value64 int64 = int64(value32)
	// var value16 int16 = int16(value32)

	// fmt.Println(value32)
	// fmt.Println(value64)
	// fmt.Println(value16) // Will print negative value (Exceed max value)

	// var name = "Farkhan"
	// var a uint8 = name[1]
	// var aString = string(a)
	// fmt.Println(name)
	// fmt.Println(a)
	// fmt.Println(aString)

	// var c int32 = 2147483647
	// var d int32 = int32(int64(c) + 1)
	// fmt.Println(d)

	// var f1 float64 = 9.99
	// var f2 float64 = -9.99
	// var f3 float64 = 1e20

	// var x int8 = -1
	// var y uint8 = uint8(x)
	// var z uint32 = uint32(x)

	// fmt.Println(y, z)

	// name := "Medan Baru"
	// emoji := "Halo 🚀"

	// fmt.Println(len(name), len(emoji))

	// for i, r := range emoji {
	// 	fmt.Println(i, r, string(r))
	// }

	// var b byte = emoji[5]
	// fmt.Println(b, string(b))

	// s := "日本語"
	// bs := []byte(s)
	// rs := []rune(s)

	// fmt.Println(len(s), len(bs), len(rs))

	var i int = 65
	s1 := string(i)
	s2 := fmt.Sprint(i)

	fmt.Println(s1, s2)
}
