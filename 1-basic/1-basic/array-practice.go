//go:build ignore

package main

import "fmt"

func modifyArray(arr [3]int) {
	arr[0] = 999
}

func modifySlice(s []int) {
	s[0] = 999
}

func copyGrid(g [3][3]int) [3][3]int {
	g[0][0] = 99
	return g
}

func mutateGrid(g *[3][3]int) {
	g[0][0] = 11
}

func addToCart(cart []string, item string) []string {
	return append(cart, item)
}

func main() {
	arr := [3]int{1, 2, 3}
	sl := []int{1, 2, 3}

	modifyArray(arr) // arr is copied here
	modifySlice(sl)  // Slice is referenced (affects the original)

	fmt.Println(arr) // [1 2 3]
	fmt.Println(sl)  // [999 2 3]

	staffs := [...]string{"Farkhan", "Eric", "Chris", "Daffa", "Michael"}
	slice1 := staffs[1:4]

	slice1[0] = "Updated"
	slice1 = append(slice1, "Extra")
	fmt.Println(staffs) // [Farkhan Updated Chris Daffa Extra]

	s := make([]int, 0)

	for i := 1; i <= 20; i++ {
		s = append(s, i)
		fmt.Println("len:", len(s), "cap:", cap(s)) // Go automatically allocate 4 (defaults. depends on 3rd parameter of make function) at first for capacity. x2 of current capacity if its not fit anymore. (As far as I observer). Please explain more if I wrong
	}

	base := [...]int{10, 20, 30, 40, 50, 60}
	s2 := base[1:3:4]             // starts from index 1, ends before index 3, max index is 4
	fmt.Println(len(s2), cap(s2)) // length is 2, cap is 3 (max - start)
	s2 = append(s2, 70)
	s2 = append(s2, 80)
	fmt.Println("Base:", base) // base[4] will be 70. base[5] will remain the same because s2 max index is 4 from base[1:3:4]

	var grid [3][3]int

	counter := 1

	for i := range grid {
		for j := range grid[i] {
			grid[i][j] = counter
			counter++
		}
	}

	fmt.Println("Original", grid)
	copyGrid(grid)
	fmt.Println("Copy", grid) // [[1 2 3] [4 5 6] [7 8 9]].

	mutateGrid(&grid)
	fmt.Println("Mutated", grid) // [[11 2 3] [4 5 6] [7 8 9]]. using pointer update the original

	products := [5]string{
		"iPhone",
		"Samsung",
		"Nvidia",
		"Google",
		"Amazon",
	}

	var cart []string

	cart = addToCart(cart, products[0])
	fmt.Println(len(cart), cap(cart))

	cart = addToCart(cart, products[1])
	fmt.Println(len(cart), cap(cart))

	cart = addToCart(cart, products[2])
	fmt.Println(len(cart), cap(cart))

	subSlice := cart[len(cart)-2:]
	subSlice[0] = "Netflix"

	fmt.Println("\n-- After mutating subSlice[0] --")
	fmt.Printf("Sub-slice:     %v\n", subSlice)
	fmt.Printf("Original cart: %v\n", cart)             // cart[1] reflects the change
	fmt.Println("Capacity of cart:", cap(cart))         // 4
	fmt.Println("Capacity of subSlice:", cap(subSlice)) // 3
}
