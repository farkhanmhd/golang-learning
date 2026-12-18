//go:build ignore

// Disclaimer. My explanation might be wrong or my code might be inefficient. Just tell me why its wrong, and how to fix it

package main

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

// Go does not have try/catch and errors are just values. it is like golang providing clarity that we should check if this function has an error first before processing it.
func divide(a, b int) (int, int, error) {
	if b == 0 {
		return 0, 0, errors.New("Cannot divide by zero")
	}

	return a / b, a % b, nil
}

func splitFullName(full string) (first, last string) {
	nameSlice := strings.Fields(full)
	if len(nameSlice) > 0 {
		first = nameSlice[0]
		if len(nameSlice) > 1 {
			last = nameSlice[len(nameSlice)-1]
		}
	}

	return
}

// named returns are just like declared variables. when declared (not assigned), golang will act as if it was creating new variable on the same scope. in function below, first will return default value "" because its redeclared inside if statement. the first inside if statement will not affect the named return.
func splitFullNameBuggy(full string) (first, last string) {
	nameSlice := strings.Fields(full)
	if len(nameSlice) > 0 {
		first := nameSlice[0]
		if len(nameSlice) > 1 {
			last = nameSlice[len(nameSlice)-1]
		}
		_ = first
	}

	return
}

func sumAll(numbers ...int) int {
	total := 0
	for _, number := range numbers {
		total += number
	}

	return total
}

func combineAndSum(a, b []int) int {
	// here I combine the 2 slice
	combinedSlices := slices.Concat(a, b)

	return sumAll(combinedSlices...)
}

// I think, what "closes over" means closure refers to the closest scope of the variable/state declared on a function. in this case counter is declared inside the outer function where the inner function increments and returns it. if we redeclare the count inside the inner function, it will make the count on the outer function never updated. I think, its holding a reference for counter when makeCounter() called. thats why when makeCounter()() it updates the counter and not reset it (as far as I understand might be wrong)
func makeCounter() func() int {
	count := 0
	return func() int {
		count++
		return count
	}
}

type Transformer func(int) int

func double(num int) int {
	return num * 2
}

func square(num int) int {
	return num * num
}

func addTen(num int) int {
	num += 10
	return num
}

func compose(fns ...Transformer) Transformer {
	return func(x int) int {
		result := x
		for _, fn := range fns {
			result = fn(result)
		}
		return result
	}
}

func recursiveFactorial(value int) int {
	// infinite loop if value == 1. because there is no base case to stop it. fixed
	if value <= 1 {
		return 1
	}
	return value * recursiveFactorial(value-1)
}

// Here, accumulator act as result that about to be returned when base case reached. when value is 10000, it returns 0 because it is already more than max value of int64 and when n is 66, the bit added 0 on the right and causes overflow and the whole bit is now 0
func factorialAcc(value, acc int) int {
	if value <= 1 {
		return acc
	}

	return factorialAcc(value-1, acc*value)
}

type Middleware func(string) string

func whitespace(input string) string {
	return strings.ReplaceAll(input, " ", "")
}

func uppercase(input string) string {
	return strings.ToUpper(input)
}

func trim(input string) string {
	return strings.TrimSpace(input)
}

func makeRateLimiter(maxCalls int) func() bool {
	callCount := 0

	return func() bool {
		if callCount < maxCalls {
			callCount++
			return true
		}

		return false
	}
}

func runPipeline(input string, middlewares ...Middleware) string {

	result := input
	for _, f := range middlewares {
		result = f(result)
	}

	return result
}

func main() {
	fmt.Println("--TASK 1: START--")
	divResult, modulo, err := divide(16, 5)
	if err != nil {
		fmt.Println(err.Error())
	} else {
		fmt.Println(divResult, modulo)
	}
	fmt.Println("--TASK 1: END--")

	fmt.Println("--TASK 2: START--")
	first, last := splitFullNameBuggy("Farkhan")
	fmt.Println("First name:", first)
	fmt.Println("Last name:", last)

	fmt.Println("--TASK 2: END--")

	fmt.Println("--TASK 3: START--")
	var slice1 []int
	var slice2 []int

	// testing nil slice with variadic function. it is like looping with range 0 which not happening at all so the runtime wont cause panic
	total2 := sumAll(slice1...)
	fmt.Println(total2)

	total := combineAndSum(slice1, slice2)
	fmt.Println(total)
	fmt.Println("--TASK 3: END--")
	fmt.Println("--TASK 4: START--")
	counter1 := makeCounter()
	counter2 := makeCounter()

	fmt.Println("Counter 1", counter1())
	fmt.Println("Counter 2", counter2())
	fmt.Println("Counter 1", counter1())
	fmt.Println("Counter 2", counter2())
	fmt.Println("Counter 1", counter1())
	fmt.Println("Counter 2", counter2())

	fmt.Println("--TASK 4: END--")

	fmt.Println("--TASK 5: START--")
	funcs := make([]func(), 0)

	for i := range 3 {
		funcs = append(funcs, func() {
			fmt.Println("Counter 1", i)
		})
	}

	// go 1.26.5
	// should print
	// 0
	// 1
	// 2
	//

	for _, f := range funcs {
		f()
	}

	// On pre go 1.22 the code above produces:
	// 3
	// 3
	// 3
	// Fixed by the code below
	funcs2 := make([]func(int), 0)

	for range 3 {
		funcs2 = append(funcs2, func(i int) {
			fmt.Println(i)
		})
	}

	for i, f := range funcs2 {
		f(i)
	}
	fmt.Println("--TASK 5: END--")
	fmt.Println("--TASK 6: START--")
	result := compose(double, square, addTen)(3)
	fmt.Println(result)
	fmt.Println("--TASK 6: END--")

	fmt.Println("--TASK 7: START--")
	// fmt.Println(recursiveFactorial(5))
	fmt.Println(factorialAcc(5, 1))
	fmt.Println("--TASK 7: END--")
	fmt.Println("--TASK 8: START--")

	limiter := makeRateLimiter(3)
	messages := []string{
		"  hello world  ",
		"  golang pipeline  ",
		"  concurrency rocks  ",
		"  fourth message  ",
		"  fifth message  ",
	}

	for i, msg := range messages {
		if limiter() {
			processed := runPipeline(msg, trim, uppercase)
			fmt.Printf("[PROCESSED] Msg %d: %q -> %q\n", i+1, msg, processed)
		} else {
			fmt.Printf("[RATE-LIMITED] Msg %d: %q dropped\n", i+1, msg)
		}
	}

	fmt.Println("--TASK 8: END--")
}
