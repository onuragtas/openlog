// Command fakeclaude stands in for the Claude Code CLI in test/reviewer/run.sh.
package main

import (
	"os"

	"github.com/onuragtas/openlog/internal/reviewer/reviewertest"
)

func main() { os.Exit(reviewertest.Main(os.Args[1:])) }
