//go:build ignore

package main

import (
	"fmt"
	"path"
	"slices"
)

func ResolveStaticFile(baseDir, requestedPath string) (string, error) {
	joinedPath := path.Join(baseDir, requestedPath)
	allowedExtensions := []string{".html", ".css", ".js"}
	if !slices.Contains(allowedExtensions, path.Ext(joinedPath)) {
		return "", fmt.Errorf("file type not allowed")
	}

	return joinedPath, nil
}

func main() {
	resolvedPath, err := ResolveStaticFile("static", "css/main.css")

	if err != nil {
		fmt.Println(err)
	} else {
		fmt.Println(resolvedPath)
	}
}
