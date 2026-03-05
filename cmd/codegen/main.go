package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	codegen "github.com/betaros/mermaid_parser/internal/codegen"
	mermaid "github.com/betaros/mermaid_parser/internal/mermaid"
)

func main() {
	input := flag.String("input", "", "Path to .mmd Mermaid diagram file  (required)")
	outDir := flag.String("out", "output", "Output directory for generated project")
	module := flag.String("module", "", "Go module path, e.g. github.com/acme/myapp  (required)")
	flag.Parse()

	if *input == "" || *module == "" {
		fmt.Fprintln(os.Stderr, "usage: codegen -input diagram.mmd -module github.com/acme/myapp [-out output]")
		flag.PrintDefaults()
		os.Exit(1)
	}

	// ── parse diagram ──────────────────────────────────────────────────────
	src, err := os.ReadFile(*input)
	if err != nil {
		log.Fatalf("read %s: %v", *input, err)
	}
	diagram := mermaid.Parse(string(src))
	log.Printf("parsed  classes=%d  relations=%d", len(diagram.Classes), len(diagram.Relations))

	// ── build IR ──────────────────────────────────────────────────────────
	proj := codegen.Build(diagram, *module)
	log.Printf("models=%d  enums=%d  interfaces=%d",
		len(proj.Models), len(proj.Enums), len(proj.Interfaces))

	// ── generate ──────────────────────────────────────────────────────────
	files, err := codegen.Generate(proj)
	if err != nil {
		log.Fatalf("generate: %v", err)
	}

	// ── write output ──────────────────────────────────────────────────────
	for _, f := range files {
		full := filepath.Join(*outDir, f.Path)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			log.Fatalf("mkdir %s: %v", filepath.Dir(full), err)
		}
		if err := os.WriteFile(full, []byte(f.Content), 0o644); err != nil {
			log.Fatalf("write %s: %v", full, err)
		}
		log.Printf("  wrote  %s", strings.TrimPrefix(full, *outDir+"/"))
	}
	log.Printf("done — %d files in %s/", len(files), *outDir)
}
