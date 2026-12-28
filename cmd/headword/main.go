// Command headword: Look up the terms of a repository's glossary, and check the glossary in CI.
//
// All logic lives under internal/; main only maps the CLI's resolved exit code
// to the process.
package main

import (
	"os"

	"github.com/akira-toriyama/headword/internal/cli"
)

func main() {
	os.Exit(cli.Execute())
}
