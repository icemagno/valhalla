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

// Outcome é o resultado de um teste em quarentena.
type Outcome string

const (
	OutcomeFail     Outcome = "fail"
	OutcomePass     Outcome = "pass"
	OutcomeSkip     Outcome = "skip"
	OutcomeNoResult Outcome = "noresult"
)

// TestResult associa um teste em quarentena ao seu resultado.
type TestResult struct {
	Test    PendingTest
	Outcome Outcome
}

// BuildError registra um pacote em quarentena que não compilou, com a saída do compilador.
type BuildError struct {
	ImportPath string
	Output     string
}

// RunResult é o resultado da execução da suíte em quarentena.
type RunResult struct {
	Results     []TestResult
	BuildErrors []BuildError
}

// testEvent é o subconjunto usado dos eventos de "go test -json" (cmd/test2json).
type testEvent struct {
	Action      string
	Package     string
	ImportPath  string
	Test        string
	Output      string
	FailedBuild string
}

// runPattern monta a expressão de -run que casa exatamente os nomes dados (nível superior).
func runPattern(names []string) string {
	sorted := append([]string(nil), names...)
	sort.Strings(sorted)
	quoted := make([]string, len(sorted))
	for i, n := range sorted {
		quoted[i] = regexp.QuoteMeta(n)
	}
	return "^(" + strings.Join(quoted, "|") + ")$"
}

// RunPending executa, pacote por pacote, somente os testes em quarentena, com
// go test -race -count=1 -json -tags conformance_pending, e classifica cada teste.
// A saída bruta do go vai para raw (pode ser nil). Os erros de escrita em raw não interrompem a
// execução: quem chama passa um writer que os guarda (Execute usa stickyWriter e os devolve).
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
				return RunResult{}, fmt.Errorf("lendo a saída de go test %s: %w", pkg, err)
			}
		}
		raw.Write(stderr.Bytes())

		if !buildFailed && runErr != nil && len(outcome) == 0 {
			// go test falhou sem compilar nem executar nada (ex.: erro de configuração): trata como erro de compilação.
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

// RunVet executa go vet -tags conformance_pending ./... na raiz: o código em quarentena também
// precisa compilar e passar no vet. Erros de escrita em raw seguem a regra de RunPending.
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
