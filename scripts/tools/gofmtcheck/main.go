// Command gofmtcheck fails when a Go file of the repository is not formatted as gofmt formats it,
// including CRLF line endings, which gofmt rewrites to LF. Internal development tool: never part of
// a distributed binary (enforced by scripts/tools/distguard). Sprint 0 task T0.4.0.9
// (TECHNICAL-MEMORY.md, TM-033).
//
// Usage (from the repository root):
//
//	go run ./scripts/tools/gofmtcheck          (checks the module under the current directory)
//	go run ./scripts/tools/gofmtcheck -root D  (checks the tree under D)
//
// Rules:
//   - every .go file is compared byte by byte with the output of go/format, the formatter of gofmt;
//   - directories named testdata (fixtures, some invalid on purpose), docs, .git and node_modules
//     are skipped;
//   - findings are listed one per line, sorted by path: "<path>: <reason>".
//
// Exit code: 0 all files formatted; 1 findings; 2 operation error.
package main

import (
	"bytes"
	"flag"
	"fmt"
	"go/format"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
)

// Reasons reported for a file.
const (
	ReasonNotFormatted = "not gofmt-formatted"
	ReasonCRLF         = "CRLF line endings"
	ReasonSyntaxError  = "syntax error"
)

// Finding is a Go file that fails the check. Path is relative to the root, with forward slashes.
type Finding struct {
	Path   string
	Reason string
	Detail string
}

var skippedDirs = map[string]bool{"testdata": true, "docs": true, ".git": true, "node_modules": true}

// Check walks root and returns the Go files that are not gofmt-formatted, sorted by path.
func Check(root string) ([]Finding, error) {
	info, err := os.Stat(root)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("%s is not a directory", root)
	}
	var findings []Finding
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if path != root && skippedDirs[d.Name()] {
				return filepath.SkipDir
			}
			return nil
		}
		if filepath.Ext(path) != ".go" {
			return nil
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		formatted, err := format.Source(src)
		switch {
		case err != nil:
			findings = append(findings, Finding{Path: rel, Reason: ReasonSyntaxError, Detail: err.Error()})
		case bytes.Contains(src, []byte("\r\n")):
			findings = append(findings, Finding{Path: rel, Reason: ReasonCRLF})
		case !bytes.Equal(src, formatted):
			findings = append(findings, Finding{Path: rel, Reason: ReasonNotFormatted})
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Slice(findings, func(i, j int) bool { return findings[i].Path < findings[j].Path })
	return findings, nil
}

func run(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("gofmtcheck", flag.ContinueOnError)
	flags.SetOutput(stderr)
	root := flags.String("root", ".", "root of the tree to check")
	if err := flags.Parse(args); err != nil {
		return 2
	}
	if flags.NArg() != 0 {
		fmt.Fprintf(stderr, "gofmtcheck: unexpected arguments: %v\n", flags.Args())
		return 2
	}
	findings, err := Check(*root)
	if err != nil {
		fmt.Fprintf(stderr, "gofmtcheck: %v\n", err)
		return 2
	}
	for _, f := range findings {
		line := fmt.Sprintf("%s: %s", f.Path, f.Reason)
		if f.Detail != "" {
			line += " (" + f.Detail + ")"
		}
		fmt.Fprintln(stdout, line)
	}
	if len(findings) > 0 {
		fmt.Fprintf(stdout, "gofmtcheck: %d Go file(s) not formatted; run gofmt -w on them\n", len(findings))
		return 1
	}
	fmt.Fprintln(stdout, "gofmtcheck: all Go files formatted")
	return 0
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
