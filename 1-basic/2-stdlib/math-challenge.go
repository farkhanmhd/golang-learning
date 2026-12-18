//go:build ignore

package main

import (
	"fmt"
	"math"
)

func RoundToDecimalPlaces(value float64, places int) float64 {
	shift := math.Pow(10, float64(places))
	return math.Round(value*shift) / shift
}

func CalculateDiscount(price float64, percentage float64) float64 {
	discounted := price * (1 - (percentage / 100))
	return RoundToDecimalPlaces(discounted, 2)
}

func main() {
	fmt.Println(CalculateDiscount(19.995, 15))
	fmt.Println(RoundToDecimalPlaces(3.14159, 3))
}
