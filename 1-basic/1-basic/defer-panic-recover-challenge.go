//go:build ignore

// Disclaimer. My explanation might be wrong or my code might be inefficient. Just tell me why its wrong, and how to fix it

package main

import (
	"errors"
	"fmt"
	"os"
)

// Task 1.
// Defer execute in reverse orders because it use stack data structure. Stack data structure chosen for defer because defer is designed for cleaning up (as far as I understand) thats why the cleaning up is from the last defer (as far as I understand)
func deferTest() {
	defer fmt.Println("first deferred")
	defer fmt.Println("second deferred")
	defer fmt.Println("third deferred")

	fmt.Println("main body")
}

func trap() {
	x := 10
	defer fmt.Println("deferred x:", x)
	defer func() {
		fmt.Println("closure x:", x)
	}()
	x = 999
	fmt.Println("current x:", x)
}

func mustRecoverDirectly() {
	defer func() {
		message := recover()
		fmt.Println("recovered inside direct defer. message:", message)
	}()
	panic("boom")
}

func helper() {
	innerHelper()
}

func innerHelper() {
	message := recover()
	fmt.Println(message)
}

func wontRecover() {
	defer helper()
	panic("boom")
}

func level3() {
	panic("failure at level 3")
}

func level2() {
	level3()
	fmt.Println("The app will never reach this statement")
}

func level1() {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("recovered at level1:", r)
		}
	}()

	// 1. the function starts here that basically call panic by calling level3()
	level2()
}

func safeDivide(a, b int) (result int, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("recovered: %v", r)
		}
	}()

	result = a / b
	// in main()
	// result1, err1 := safeDivide(10, 0)
	// result2, err2 := safeDivide(10, 2)

	// fmt.Println(result1, err1) // 0, panic message
	// fmt.Println(result2, err2) // 5, nil
	return
}

func riskyFunction() {
	panic("boom")
}

func logAndRepanic() {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("logging panic:", r)

			panic(r)
		}
	}()
	riskyFunction()
}

func processFiles(names []string) { // error
	for _, name := range names {
		func(n string) {
			defer fmt.Println("closing:", n)
			fmt.Println("processing:", n)
		}(name)

		// if err := processSinggleFile(name); err != nil {
		// 		return fmt.Errorf("failed processing %s: %w", name, err)
		// }
	}
	// return nill
}

func processSingleFile(name string) (err error) {
	f, openErr := os.Open(name)
	if openErr != nil {
		return openErr
	}

	defer func() {
		closeErr := f.Close()
		if closeErr != nil {
			err = errors.Join(err, fmt.Errorf("close error: %w", closeErr))
		}
	}()

	if err := doWork(f); err != nil {
		return err
	}

	return nil
}

func doWork(f *os.File) error {
	// implementation
	return nil
}

func cleanUp(name string) {
	fmt.Println("cleanup for job", name)
}

func runJob(name string) (err error) {
	defer cleanUp(name)
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("%v", r)
		}
	}()

	if name == "bad" {
		panic("job failed " + name)
	}

	fmt.Println("job succeeded:", name)

	return nil
}

func main() {
	jobs := []string{"job1", "bad", "job3", "bad", "job5"}
	for _, job := range jobs {
		err := runJob(job)
		if err != nil {
			fmt.Println("error returned to main:", err)
		}
		fmt.Println("---")
	}
}
