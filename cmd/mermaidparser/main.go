package main

import (
	"fmt"
	"os"

	mermaid "github.com/betaros/mermaid_parser/internal/mermaid"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "Usage: mermaid_parser <diagram.mmd>")
		os.Exit(1)
	}

	data, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading file: %v\n", err)
		os.Exit(1)
	}

	diagram := mermaid.Parse(string(data))
	fmt.Print(mermaid.PrettyPrint(diagram))
}
