//go:build ignore

package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func createNewFile(name string, message string) error {
	file, err := os.OpenFile(name, os.O_CREATE|os.O_WRONLY, 0666)
	if err != nil {
		return err
	}

	defer file.Close()
	file.WriteString(message)
	return nil
}

func readFile(name string) string {

	// file, err := os.OpenFile(name, os.O_RDONLY, 0666)
	file, err := os.Open(name)

	if err != nil {
		return "Failed to Read File. " + err.Error()
	}

	defer file.Close()
	var sb strings.Builder
	// reader := bufio.NewReader(file)
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		// line, _, err := reader.ReadLine()
		// if err == io.EOF {
		// 	break
		// }

		// if err != nil {
		// 	return "", err
		// }

		// sb.Write(line)
		sb.Write(scanner.Bytes())
		sb.WriteByte('\n')
	}

	if err := scanner.Err(); err != nil {
		return "Failed to Read File. " + err.Error()
	}

	return sb.String()
}

func appendFile(name string, message string) error {
	file, err := os.OpenFile(name, os.O_RDWR|os.O_APPEND, 0666)
	if err != nil {
		return err
	}

	defer file.Close()
	file.WriteString(message)
	return nil
}

func main() {
	// createNewFile("readme.md", "Never gonna give you up")
	fmt.Println(readFile("readme.md"))
	// appendFile("readme.md", "Never Gonna Let You Down")
}
