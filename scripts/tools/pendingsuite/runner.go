package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"regexp"
	"sort"
	"strings"
)

// Outcome is the result of a quarantined test.
type Outcome string

const (
	OutcomeFail     Outcome = "fail"
	OutcomePass     Outcome = "pass"
	OutcomeSkip     Outcome = "skip"
	OutcomeNoResult Outcome = "noresult"
)

// TestResult associates a quarantined test with its result.
type TestResult struct {
	Test    PendingTest
	Outcome Outcome
}

// BuildError records a quarantined package that did not compile, with the compiler output.
type BuildError struct {
	ImportPath string
	Output     string
}

// RunResult is the result of running the quarantined suite.
type RunResult struct {
	Results     []TestResult
	BuildErrors []BuildError
}

// testEvent is the subset of the "go test -json" events (cmd/test2json) that is used.
type testEvent struct {
	Action      string
	Package     string
	ImportPath  string
	Test        string
	Output      string
	FailedBuild string
}

// runPattern builds the -run expression that matches exactly the given (top-level) names.
func runPattern(names []string) string {
	sorted := append([]string(nil), names...)
	sort.Strings(sorted)
	quoted := make([]string, len(sorted))
	for i, n := range sorted {
		quoted[i] = regexp.QuoteMeta(n)
	}
	return "^(" + strings.Join(quoted, "|") + ")$"
}

// RunPending runs, package by package, only the quarantined tests, with
// go test -race -count=1 -json -tags conformance_pending, and classifies each test.
// The raw go output goes to raw (may be nil). Write errors on raw do not stop the run: the caller
// passes a writer that keeps them (Execute uses stickyWriter and returns them).
func RunPending(root string, tests []PendingTest, raw io.Writer) (RunResult, error) {
	if raw == nil {
		raw = io.Discard
	}
	byPkg := map[string][]PendingTest{}
	for _, pt := range tests {
		byPkg[pt.ImportPath] = append(byPkg[pt.ImportPath], pt)
	}
	pkgs := make([]string, 0, len(byPkg))
	for p := range byPkg {
		pkgs = append(pkgs, p)
	}
	sort.Strings(pkgs)

	var res RunResult
	for _, pkg := range pkgs {
		group := byPkg[pkg]
		names := make([]string, len(group))
		for i, pt := range group {
			names[i] = pt.Name
		}
		cmd := exec.Command("go", "test", "-race", "-count=1", "-json", "-tags", PendingTag, "-run", runPattern(names), pkg)
		cmd.Dir = root
		var stdout, stderr bytes.Buffer
		cmd.Stdout = &stdout
		cmd.Stderr = &stderr
		runErr := cmd.Run()
		var exitErr *exec.ExitError
		if runErr != nil && !errors.As(runErr, &exitErr) {
			return RunResult{}, fmt.Errorf("go test %s: %w", pkg, runErr)
		}

		outcome := map[string]Outcome{}
		var buildOut strings.Builder
		buildFailed := false
		rd := bufio.NewReader(&stdout)
		for {
			line, err := rd.ReadBytes('\n')
			if len(bytes.TrimSpace(line)) > 0 {
				var ev testEvent
				if jerr := json.Unmarshal(line, &ev); jerr != nil {
					fmt.Fprintf(raw, "%s", line)
				} else {
					switch {
					case ev.Action == "build-output":
						buildOut.WriteString(ev.Output)
						fmt.Fprint(raw, ev.Output)
					case ev.Action == "build-fail":
						buildFailed = true
					case ev.Action == "output":
						fmt.Fprint(raw, ev.Output)
					case ev.Test == "" && ev.Action == "fail" && ev.FailedBuild != "":
						buildFailed = true
					case ev.Test != "" && !strings.Contains(ev.Test, "/"):
						switch ev.Action {
						case "pass":
							outcome[ev.Test] = OutcomePass
						case "fail":
							outcome[ev.Test] = OutcomeFail
						case "skip":
							outcome[ev.Test] = OutcomeSkip
						}
					}
				}
			}
			if err == io.EOF {
				break
			}
			if err != nil {
				return RunResult{}, fmt.Errorf("reading the output of go test %s: %w", pkg, err)
			}
		}
		raw.Write(stderr.Bytes())

		if !buildFailed && runErr != nil && len(outcome) == 0 {
			// go test failed without compiling or running anything (e.g. configuration error): treat it as a compile error.
			buildFailed = true
			buildOut.Write(stderr.Bytes())
		}
		if buildFailed {
			out := buildOut.String()
			if out == "" {
				out = stderr.String()
			}
			res.BuildErrors = append(res.BuildErrors, BuildError{ImportPath: pkg, Output: out})
		}
		for _, pt := range group {
			o, ok := outcome[pt.Name]
			if !ok {
				o = OutcomeNoResult
			}
			res.Results = append(res.Results, TestResult{Test: pt, Outcome: o})
		}
	}
	return res, nil
}

// RunVet runs go vet -tags conformance_pending ./... at the root: the quarantined code also has to
// compile and pass vet. Write errors on raw follow the RunPending rule.
func RunVet(root string, raw io.Writer) (bool, string, error) {
	if raw == nil {
		raw = io.Discard
	}
	cmd := exec.Command("go", "vet", "-tags", PendingTag, "./...")
	cmd.Dir = root
	out, err := cmd.CombinedOutput()
	raw.Write(out)
	if err == nil {
		return true, "", nil
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		return false, string(out), nil
	}
	return false, "", fmt.Errorf("go vet: %w", err)
}
