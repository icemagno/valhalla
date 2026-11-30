// Command langcheck fails when it finds Portuguese in the code of the repository (rule of English for all
// software, plan section 3; Sprint 0 task T0.4.0.10.6). Internal development tool: never part of a
// distributed binary (enforced by scripts/tools/distguard).
//
// Usage (from the repository root):
//
//	go run ./scripts/tools/langcheck                  (checks the tree under the current directory)
//	go run ./scripts/tools/langcheck -root D          (checks the tree under D)
//	go run ./scripts/tools/langcheck -no-exceptions   (ignores the recorded exceptions)
//
// What is checked:
//   - .go files: every line of every comment and string literal (identifiers and import paths are not
//     checked; the review of T0.4.0.10.6 found them in English);
//   - .sh, .bat and .cmd files: every line;
//   - other files (management documents in Portuguese, Markdown, HTML, SVG) are not checked.
//
// A line is Portuguese when it has a Portuguese accented letter or one of the words of words.go. The
// directories .git, node_modules and docs are skipped; testdata is checked, and the fixtures that are
// Portuguese on purpose are recorded exceptions. Each exception names a file and, optionally, a text of
// the line; an exception that excuses nothing is itself a finding, so the list cannot grow stale.
//
// Output: one finding per line, sorted by path and line ("<path>:<line>: <text>").
// Exit code: 0 no Portuguese found; 1 findings; 2 operation error.
package main

import (
	"flag"
	"fmt"
	"go/scanner"
	"go/token"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// Finding is a line with Portuguese, or a stale exception (Line 0). Path is relative to the root, with
// forward slashes.
type Finding struct {
	Path string
	Line int
	Text string
}

func (f Finding) String() string {
	if f.Line == 0 {
		return fmt.Sprintf("%s: %s", f.Path, f.Text)
	}
	return fmt.Sprintf("%s:%d: %s", f.Path, f.Line, f.Text)
}

// Exception excuses the lines of Path that contain Contains, or the whole file when Contains is empty.
type Exception struct {
	Path     string
	Contains string
	Reason   string
}

var (
	accented    = regexp.MustCompile(accentClass)
	wordPattern = regexp.MustCompile(`(?i)\b(` + strings.Join(portugueseWords, "|") + `)\b`)
	skippedDirs = map[string]bool{".git": true, "node_modules": true, "docs": true}
)

// isPortuguese reports whether a line of text is Portuguese.
func isPortuguese(text string) bool {
	return accented.MatchString(text) || wordPattern.MatchString(text)
}

// Check walks root and returns the lines with Portuguese that no exception excuses, plus the stale
// exceptions, sorted by path and line.
func Check(root string, exceptions []Exception) ([]Finding, error) {
	info, err := os.Stat(root)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("%s is not a directory", root)
	}
	used := make([]bool, len(exceptions))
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
		var lines []Finding
		switch strings.ToLower(filepath.Ext(path)) {
		case ".go":
			lines, err = goTextLines(path)
		case ".sh", ".bat", ".cmd":
			lines, err = scriptLines(path)
		default:
			return nil
		}
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		for _, l := range lines {
			if !isPortuguese(l.Text) {
				continue
			}
			excused := false
			for i, e := range exceptions {
				if e.Path == rel && strings.Contains(l.Text, e.Contains) {
					used[i] = true
					excused = true
				}
			}
			if !excused {
				findings = append(findings, Finding{Path: rel, Line: l.Line, Text: l.Text})
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	for i, e := range exceptions {
		if !used[i] {
			findings = append(findings, Finding{Path: e.Path, Text: fmt.Sprintf("stale exception (%s): it excuses nothing", e.Reason)})
		}
	}
	sort.SliceStable(findings, func(i, j int) bool {
		if findings[i].Path != findings[j].Path {
			return findings[i].Path < findings[j].Path
		}
		return findings[i].Line < findings[j].Line
	})
	return findings, nil
}

// goTextLines returns every line of every comment and string literal of a Go file, with its line number.
func goTextLines(path string) ([]Finding, error) {
	src, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	fset := token.NewFileSet()
	file := fset.AddFile(path, fset.Base(), len(src))
	var s scanner.Scanner
	var scanErr error
	s.Init(file, src, func(pos token.Position, msg string) {
		if scanErr == nil {
			scanErr = fmt.Errorf("%s: %s", pos, msg)
		}
	}, scanner.ScanComments)
	var out []Finding
	for {
		pos, tok, lit := s.Scan()
		if tok == token.EOF {
			break
		}
		if tok != token.COMMENT && tok != token.STRING {
			continue
		}
		start := fset.Position(pos).Line
		for i, l := range strings.Split(lit, "\n") {
			out = append(out, Finding{Line: start + i, Text: strings.TrimSpace(strings.TrimSuffix(l, "\r"))})
		}
	}
	return out, scanErr
}

// scriptLines returns every line of a script, with its line number.
func scriptLines(path string) ([]Finding, error) {
	src, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var out []Finding
	for i, l := range strings.Split(string(src), "\n") {
		out = append(out, Finding{Line: i + 1, Text: strings.TrimSpace(strings.TrimSuffix(l, "\r"))})
	}
	return out, nil
}

func run(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("langcheck", flag.ContinueOnError)
	flags.SetOutput(stderr)
	root := flags.String("root", ".", "root of the tree to check")
	noExceptions := flags.Bool("no-exceptions", false, "ignore the recorded exceptions")
	if err := flags.Parse(args); err != nil {
		return 2
	}
	if flags.NArg() != 0 {
		fmt.Fprintf(stderr, "langcheck: unexpected arguments: %v\n", flags.Args())
		return 2
	}
	exceptions := repoExceptions
	if *noExceptions {
		exceptions = nil
	}
	findings, err := Check(*root, exceptions)
	if err != nil {
		fmt.Fprintf(stderr, "langcheck: %v\n", err)
		return 2
	}
	for _, f := range findings {
		fmt.Fprintln(stdout, f.String())
	}
	if len(findings) > 0 {
		fmt.Fprintf(stdout, "langcheck: %d finding(s); software must be in English (plan, section 3)\n", len(findings))
		return 1
	}
	fmt.Fprintln(stdout, "langcheck: no Portuguese found")
	return 0
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
