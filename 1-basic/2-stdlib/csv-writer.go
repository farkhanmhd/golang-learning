//go:build ignore

package main

import (
	"encoding/csv"
	"os"
)

func main() {
	writer := csv.NewWriter(os.Stdout)

	_ = writer.Write([]string{"Farkhan", "Muhammad", "Ganteng"})
	_ = writer.Write([]string{"Michael", "William", "Gendut"})
	_ = writer.Write([]string{"Haikal", "Adit", "Tolongin"})

	writer.Flush()
}
