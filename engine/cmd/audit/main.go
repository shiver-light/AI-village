package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"between-mountains/engine/internal/audit"
)

func main() {
	rootFlag := flag.String("root", "..", "Project root directory")
	outFlag := flag.String("out", "", "Output directory (default: <root>/reports/psychology)")
	flag.Parse()

	rootDir, err := filepath.Abs(*rootFlag)
	if err != nil {
		fmt.Fprintf(os.Stderr, "abs root: %v\n", err)
		os.Exit(1)
	}
	outDir := *outFlag
	if outDir == "" {
		outDir = filepath.Join(rootDir, "reports", "psychology")
	}

	entries, sum, err := audit.RunASTAudit(rootDir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "ast audit failed: %v\n", err)
		os.Exit(1)
	}
	if err := audit.WriteReports(outDir, entries, sum); err != nil {
		fmt.Fprintf(os.Stderr, "write reports failed: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("AST Audit complete: %d modules, %d properties -> %s\n", sum.TotalModules, sum.TotalProperties, outDir)
}
