//go:build ignore

package main

import (
	"encoding/csv"
	"fmt"
	"io"
	"log"
	"strconv"
	"strings"
)

type User struct {
	Name string
	Age  int
}

func CsvToUser(csvString string) []User {
	var users []User
	reader := csv.NewReader(strings.NewReader(csvString))
	rowIndex := 0

	for {
		record, err := reader.Read()

		if err == io.EOF {
			break
		}

		if err != nil {
			log.Fatal(err)
		}

		rowIndex++

		if record[0] == "" {
			fmt.Printf("skipping row %d: empty name\n", rowIndex)
			continue
		}

		age, err := strconv.Atoi(record[1])

		if err != nil {
			fmt.Printf("skipping row %d: invalid age format\n", rowIndex)
			continue
		}

		if age <= 0 {
			fmt.Printf("skipping row %d: age must be positive\n", rowIndex)
			continue
		}

		users = append(users, User{record[0], age})
	}

	return users
}

func main() {
	csvUsers := "Farkhan,28\n" + "Doni,abc\n" + "Haikal,-24\n" + ",30"
	users := CsvToUser(csvUsers)
	fmt.Println(users)
}
