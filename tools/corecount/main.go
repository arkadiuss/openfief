// Command corecount prints the two counts of cmd/core that CI shows
// (docs/dev/code-organization.md#the-composition-root): its lines outside tests, and its
// functions that branch or loop three times or more, error checks aside. Neither has a ceiling. It
// is a development tool, never shipped.
//
//	corecount [dir]
//
// dir is cmd/core when none is given. It writes Markdown, for a CI job's summary.
package main

import (
	"fmt"
	"io"
	"os"
)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "corecount:", err)
		os.Exit(1)
	}
}

// run counts the directory args name and writes the counts.
func run(args []string, out io.Writer) error {
	dir := "cmd/core"
	if len(args) > 0 {
		dir = args[0]
	}
	c, err := count(os.DirFS(dir))
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "### %s\n\n| Count | |\n|---|---|\n| Lines outside tests | %d |\n| Functions with %d or more branches or loops, error checks aside | %d |\n",
		dir, c.Lines, branchingFrom, c.Branching)
	if err != nil {
		return fmt.Errorf("write: %w", err)
	}
	return nil
}
