//go:build ignore

package main

import "fmt"

func FormatReportRow(name string, score int, passed bool) string {
	mark := "✗"
	if passed {
		mark = "✓"
	}
	return fmt.Sprintf("%-10s %5d %s", name, score, mark)
}

func main() {
	fmt.Println(FormatReportRow("Test Name", 100, true))
	fmt.Println(FormatReportRow("Test", 80, true))
	fmt.Println(FormatReportRow("a", 7, true))
}
