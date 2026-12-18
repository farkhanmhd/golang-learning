//go:build ignore

package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "expected 'greet' or 'add' subcommands")
		os.Exit(1)
	}

	switch os.Args[1] {
	case "greet":
		greetCmd := flag.NewFlagSet("greet", flag.ExitOnError)
		name := greetCmd.String("name", "World", "name to greet")

		greetCmd.Parse(os.Args[2:])
		fmt.Printf("Hello, %s!\n", *name)

	case "add":
		addCmd := flag.NewFlagSet("add", flag.ExitOnError)
		a := addCmd.Int("a", 0, "first number")
		b := addCmd.Int("b", 0, "second number")
		addCmd.Parse(os.Args[2:])
		fmt.Println(*a + *b)

	default:
		fmt.Fprintf(os.Stderr, "unknown subcommand: %q\n", os.Args[1])
		fmt.Fprintln(os.Stderr, "usage: <app> [greet|add] [flags]")
		os.Exit(1)
	}
}
