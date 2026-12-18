//go:build ignore

package main

import (
	"encoding/csv"
	"fmt"
	"io"
	"strings"
)

func main() {
	csvString := "Farkhan,Muhammad,Ganteng\n" +
		"michael,william,gendut\n" +
		"haikal,adit,tolongin"

	reader := csv.NewReader(strings.NewReader(csvString))

	for {
		record, err := reader.Read()

		if err == io.EOF {
			break
		}

		fmt.Println(record)
	}
}
