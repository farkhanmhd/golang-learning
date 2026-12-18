//go:build ignore

package main

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"reflect"
)

type User struct {
	Name string
	Age  int
}

func StructsToCSV(w io.Writer, records any) error {
	reflectedSlice := reflect.ValueOf(records)

	if reflectedSlice.Kind() != reflect.Slice {
		return fmt.Errorf("Records must be a slice")
	}

	if reflectedSlice.Len() == 0 {
		return fmt.Errorf("no records to write")
	}

	csvWriter := csv.NewWriter(w)
	firstElement := reflectedSlice.Index(0)
	structType := firstElement.Type()

	if structType.Kind() != reflect.Struct {
		return fmt.Errorf("elements must be structs")
	}

	var headerRow []string

	for field := range structType.Fields() {
		headerRow = append(headerRow, field.Name)
	}

	if err := csvWriter.Write(headerRow); err != nil {
		return err
	}

	for i := range reflectedSlice.Len() {
		element := reflectedSlice.Index(i)
		var dataRow []string
		for _, fieldValue := range element.Fields() {
			dataRow = append(dataRow, fmt.Sprintf("%v", fieldValue.Interface()))
		}

		if err := csvWriter.Write(dataRow); err != nil {
			return err
		}
	}

	csvWriter.Flush()
	return csvWriter.Error()
}

func main() {
	StructsToCSV(os.Stdout, []User{{"Farkhan", 28}, {"Doni", 27}})
}
