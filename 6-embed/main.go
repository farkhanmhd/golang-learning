package main

import (
	"embed"
	"fmt"
	"io/fs"
	"os"
)

var (
	//go:embed version.txt
	version string

	//go:embed vim-cheatsheet.jpg
	img []byte

	//go:embed files/*.txt
	path embed.FS
)

func main() {
	fmt.Println(version)

	err := os.WriteFile("vim-cheatsheet-new.jpg", img, fs.ModePerm)

	if err != nil {
		panic(err)
	}

	dirEntries, _ := path.ReadDir("files")

	for _, entry := range dirEntries {
		if !entry.IsDir() {
			fmt.Println(entry.Name())
			file, _ := path.ReadFile("files/" + entry.Name())
			fmt.Println(string(file))
		}
	}
}
