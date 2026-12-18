//go:build ignore

package main

import (
	"flag"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

func RoundToDecimalPlaces(value float64, places int) float64 {
	shift := math.Pow(10, float64(places))
	return math.Round(value*shift) / shift
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "expected op or nums subcommand")
		os.Exit(1)
	}

	opFlag := flag.String("op", "add", "Operations")
	numsFlag := flag.String("nums", "0", "Numbers")

	flag.Parse()

	numSlice := func() []float64 {
		var nums []float64
		for v := range strings.SplitSeq(*numsFlag, ",") {
			result, err := strconv.ParseFloat(v, 64)
			if err != nil {
				fmt.Fprintln(os.Stderr, "failed to parse", v)
				os.Exit(1)
			}
			nums = append(nums, result)
		}

		return nums
	}()

	switch *opFlag {
	case "add":
		var result float64 = 0
		for _, v := range numSlice {
			result += v
		}
		fmt.Printf("Result:  %10.2f\n", result)
	case "sub":
		var result float64 = numSlice[0]
		for i := 1; i < len(numSlice); i++ {
			result -= numSlice[i]
		}
		fmt.Printf("Result:  %10.2f\n", result)
	case "mul":
		var result float64 = 1
		for _, v := range numSlice {
			result *= v
		}
		fmt.Printf("Result:  %10.2f\n", result)
	case "div":
		var result float64 = numSlice[0]
		for i := 1; i < len(numSlice); i++ {
			if numSlice[i] == 0 {
				fmt.Fprintln(os.Stderr, "Cannot divide by 0")
				os.Exit(1)
			}
			result /= numSlice[i]
		}
		fmt.Printf("Result:  %10.2f\n", result)

	default:
		fmt.Fprintf(os.Stderr, "unknown operation: %q\n", *opFlag)
		os.Exit(1)
	}
}
