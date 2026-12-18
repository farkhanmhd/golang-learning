//go:build ignore

package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func SafeCreate(name string, message string) error {
	file, err := os.OpenFile(name, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0666)

	if err != nil {
		return err
	}

	defer file.Close()
	file.WriteString(message)
	return err
}

func OverwriteOrCreate(name string, message string) error {
	file, err := os.OpenFile(name, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0666)

	if err != nil {
		return err
	}

	defer file.Close()
	file.WriteString(message)
	return err
}

func ProcessInventoryFile(path string) (map[int]string, []string) {
	var errs []string
	mappedInventories := make(map[int]string)
	file, err := os.Open(path)

	if err != nil {
		return mappedInventories, append(errs, fmt.Sprintf("failed to open file: %v", err))
	}

	defer file.Close()

	scanner := bufio.NewScanner(file)
	lineNum := 0

	for scanner.Scan() {
		lineNum++
		line := strings.TrimSpace(scanner.Text())

		if line == "" {
			continue
		}

		parts := strings.Split(line, ",")

		if len(parts) != 2 {
			errs = append(errs, fmt.Sprintf("line %d: expected 2 columns, got %d", lineNum, len(parts)))
			continue
		}

		id, err := strconv.Atoi(parts[0])
		if err != nil {
			errs = append(errs, fmt.Sprintf("line %d: invalid ID %q: %v", lineNum, parts[0], err))
			continue
		}

		mappedInventories[id] = parts[1]
	}

	if err := scanner.Err(); err != nil {
		errs = append(errs, fmt.Sprintf("scanner error: %v", err))
	}

	return mappedInventories, errs
}

func main() {
	mappedInv, err := ProcessInventoryFile("inventories.csv")

	fmt.Println(mappedInv, err)
}
