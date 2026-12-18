//go:build ignore

package main

import "fmt"

type ValidationError struct {
	Message string
}

func (v *ValidationError) Error() string {
	return v.Message
}

type NotFoundError struct {
	Message string
}

func (n *NotFoundError) Error() string {
	return n.Message
}

func SaveData(id string, data any) error {
	if id == "" {
		return &ValidationError{"Validation Error"}
	}

	if id != "name" {
		return &NotFoundError{"Not Found"}
	}

	return nil
}

func main() {
	err := SaveData("", nil)

	if err != nil {
		// if validationErr, ok := err.(*ValidationError); ok {
		// 	fmt.Println(validationErr.Error())
		// } else if notFoundErr, ok := err.(*NotFoundError); ok {
		// 	fmt.Println(notFoundErr.Error())
		// } else {
		// 	fmt.Println("Unknown error:", err.Error())
		// }

		switch finalError := err.(type) {
		case *ValidationError:
			fmt.Println("Validation Error:", finalError.Error())
		case *NotFoundError:
			fmt.Println("Not Found Error:", finalError.Error())
		default:
			fmt.Println("Unknown Error:", finalError.Error())
		}
	} else {
		fmt.Println("Success")
	}
}
