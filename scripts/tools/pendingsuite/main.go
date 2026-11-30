// Command pendingsuite runs and checks the conformance_pending quarantined suite
// (PLANO-HLA-EVOLVED.md, section 6.6). Internal development tool: never part of any distributed
// binary (enforced by the scripts/tools/distguard tests).
//
// Usage (from the repository root):
//
//	scripts\test-conformance-pending.bat [-v]
//	scripts/test-conformance-pending.sh  [-v]
//	go run ./scripts/tools/pendingsuite [-root DIR] [-matrix FILE] [-v]
//
// Options:
//
//	-root    module root (default: the directory with go.mod closest to the current directory)
//	-matrix  conformance matrix (default: <root>/CONFORMANCE-MATRIX.md)
//	-v       sends the raw output of go vet and go test to stderr
//
// What it does:
//
//  1. Finds the _test.go files that compile only with the conformance_pending tag and their test
//     functions, with the same exclusions as the ./... pattern.
//  2. Checks the 6.6 rules: the tag isolates the file from the default suite and does not depend on
//     the platform; //go:build and // +build do not diverge; each test has, in the comment before
//     it, a "Clause: IEEE 1516.1-2010 n.m" (or 1516.2-2010) line and a "Target: Sprint N" (or Na) or
//     "Target: TN.M" (or TNa.M) line; the pre-English keywords are rejected; the test name appears
//     in CONFORMANCE-MATRIX.md.
//  3. Runs go vet -tags conformance_pending ./... .
//  4. Runs, package by package, only the quarantined tests:
//     go test -race -count=1 -json -tags conformance_pending -run '^(...)$' <package>.
//  5. Prints a deterministic report to stdout (without timings or absolute paths).
//
// Exit code: 0 when the rules hold and everything compiles (failures of quarantined tests are
// expected; a test that passes unexpectedly is highlighted and needs resolution by the stop rule
// before the sprint is approved); 1 on rule violation, compile error, vet failure, skipped test or
// test without result; 2 on operation error (missing go.mod or matrix, malformed file).
// Through the "go run" wrapper, any code other than 0 arrives as 1.
package main

import (
	"errors"
	"flag"
	"fmt"
	"go/build"
	"io"
	"os"
	"path/filepath"
)

// Options configures a run.
type Options struct {
	Root   string
	Matrix string
}

// stickyWriter keeps the first write error of the diagnostic output. RunVet and RunPending write to
// it without stopping the run; Execute returns the kept error at the end.
type stickyWriter struct {
	w   io.Writer
	err error
}

func (s *stickyWriter) Write(p []byte) (int, error) {
	if s.err != nil {
		return 0, s.err
	}
	n, err := s.w.Write(p)
	if err == nil && n < len(p) {
		err = io.ErrShortWrite
	}
	s.err = err
	return n, err
}

// Execute runs the full check and returns the report and the exit code.
// raw receives the raw output of go vet and go test (nil discards it); a write error on raw is an
// operation error.
func Execute(opts Options, raw io.Writer) (string, int, error) {
	var sticky *stickyWriter
	if raw != nil {
		sticky = &stickyWriter{w: raw}
		raw = sticky
	}
	report, code, err := execute(opts, raw)
	if err == nil && sticky != nil && sticky.err != nil {
		return "", 2, fmt.Errorf("diagnostic output: %w", sticky.err)
	}
	return report, code, err
}

func execute(opts Options, raw io.Writer) (string, int, error) {
	matrix, err := os.ReadFile(opts.Matrix)
	if err != nil {
		return "", 2, fmt.Errorf("conformance matrix: %w", err)
	}
	tests, viols, err := Discover(opts.Root, build.Default)
	if err != nil {
		return "", 2, err
	}
	viols = append(viols, CheckRules(tests, string(matrix))...)
	sortViolations(viols)

	vetOK, vetOut, err := RunVet(opts.Root, raw)
	if err != nil {
		return "", 2, err
	}
	var run RunResult
	if len(tests) > 0 {
		if run, err = RunPending(opts.Root, tests, raw); err != nil {
			return "", 2, err
		}
	}
	r := Report{Tests: tests, Violations: viols, VetOK: vetOK, VetOutput: vetOut, Run: run}
	return FormatReport(r), r.ExitCode(), nil
}

func findModuleRoot(start string) (string, error) {
	dir := start
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		} else if !errors.Is(err, os.ErrNotExist) {
			return "", err
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("no go.mod found from %s", start)
		}
		dir = parent
	}
}

// run executes the tool. Error messages go to stderr; if writing to stderr itself fails there is no
// channel left to report it, and the non-zero exit code still signals it.
func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("pendingsuite", flag.ContinueOnError)
	fs.SetOutput(stderr)
	root := fs.String("root", "", "module root")
	matrix := fs.String("matrix", "", "conformance matrix")
	verbose := fs.Bool("v", false, "raw output of go vet and go test on stderr")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() != 0 {
		fmt.Fprintf(stderr, "pendingsuite: unexpected arguments: %v\n", fs.Args())
		return 2
	}
	if *root == "" {
		wd, err := os.Getwd()
		if err != nil {
			fmt.Fprintf(stderr, "pendingsuite: %v\n", err)
			return 2
		}
		if *root, err = findModuleRoot(wd); err != nil {
			fmt.Fprintf(stderr, "pendingsuite: %v\n", err)
			return 2
		}
	}
	if *matrix == "" {
		*matrix = filepath.Join(*root, "CONFORMANCE-MATRIX.md")
	}
	var raw io.Writer
	if *verbose {
		raw = stderr
	}
	report, code, err := Execute(Options{Root: *root, Matrix: *matrix}, raw)
	if err != nil {
		fmt.Fprintf(stderr, "pendingsuite: %v\n", err)
		return code
	}
	if _, err := io.WriteString(stdout, report); err != nil {
		fmt.Fprintf(stderr, "pendingsuite: writing the report: %v\n", err)
		return 2
	}
	return code
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
