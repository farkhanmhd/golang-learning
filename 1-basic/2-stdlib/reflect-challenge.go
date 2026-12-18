//go:build ignore

package main

import (
	"fmt"
	"reflect"
	"strconv"
)

type Person struct {
	Name    string `required:"true" min:"3" max:"10"`
	Address string `required:"true" min:"3" max:"10"`
	Email   string `required:"true" max:"10"`
	Age     int    `required:"true" min:"18"`
}

func Validation(value any) []string {
	var violations []string

	t := reflect.TypeOf(value)
	v := reflect.ValueOf(value)

	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		fieldValue := v.Field(i)

		if field.Tag.Get("required") == "true" {
			if fieldValue.Kind() == reflect.String && fieldValue.String() == "" {
				violations = append(violations, field.Name+" is required")
			}
		}

		if minTag := field.Tag.Get("min"); minTag != "" {
			minVal, _ := strconv.Atoi(minTag)
			if fieldValue.Kind() == reflect.Int {
				if fieldValue.Int() < int64(minVal) {
					violations = append(violations, fmt.Sprintf("%s must be at least %d", field.Name, minVal))
				}
			}

			if fieldValue.Kind() == reflect.String {
				if len(fieldValue.String()) < int(minVal) {
					violations = append(violations, fmt.Sprintf("%s must have at least %d character(s)", field.Name, minVal))
				}
			}
		}

		if maxTag := field.Tag.Get("max"); maxTag != "" {
			maxVal, _ := strconv.Atoi(maxTag)

			if fieldValue.Kind() == reflect.Int {
				if fieldValue.Int() > int64(maxVal) {
					violations = append(violations, fmt.Sprintf("%s must be less than %d", field.Name, maxVal))
				}
			}

			if fieldValue.Kind() == reflect.String {
				if len(fieldValue.String()) > int(maxVal) {
					violations = append(violations, fmt.Sprintf("%s must less than %d character(s)", field.Name, maxVal))
				}
			}
		}
	}

	return violations
}

func main() {

	person := Person{
		Name:    "",
		Address: "",
		Email:   "asdlasldisadlsias",
	}

	violations := Validation(person)

	for i := range violations {
		fmt.Println(violations[i])
	}

}
