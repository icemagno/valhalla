package main

import (
	"fmt"
	"sort"
	"strings"
)

// Report gathers everything that the report of the quarantined suite shows.
type Report struct {
	Tests      []PendingTest
	Violations []Violation
	VetOK      bool
	VetOutput  string
	Run        RunResult
}

func (r Report) count(o Outcome) int {
	n := 0
	for _, tr := range r.Run.Results {
		if tr.Outcome == o {
			n++
		}
	}
	return n
}

// ExitCode follows section 6.6: failures of quarantined tests are expected (0); an unexpectedly
// passing test is reported without failing (0); a rule violation, compile error, vet failure,
// skipped test or test without result hides the real state and fails (1).
func (r Report) ExitCode() int {
	if len(r.Violations) > 0 || !r.VetOK || len(r.Run.BuildErrors) > 0 ||
		r.count(OutcomeSkip) > 0 || r.count(OutcomeNoResult) > 0 {
		return 1
	}
	return 0
}

var outcomeLabel = map[Outcome]string{
	OutcomeFail:     "EXPECTED FAILURE",
	OutcomePass:     "UNEXPECTED PASS",
	OutcomeSkip:     "SKIPPED",
	OutcomeNoResult: "NO RESULT",
}

var outcomeOrder = map[Outcome]int{OutcomePass: 0, OutcomeNoResult: 1, OutcomeSkip: 2, OutcomeFail: 3}

// FormatReport produces the report. The output is deterministic: everything is sorted here, and the
// report contains neither timings nor absolute paths.
func FormatReport(r Report) string {
	results := append([]TestResult(nil), r.Run.Results...)
	sort.SliceStable(results, func(i, j int) bool {
		a, b := results[i], results[j]
		if outcomeOrder[a.Outcome] != outcomeOrder[b.Outcome] {
			return outcomeOrder[a.Outcome] < outcomeOrder[b.Outcome]
		}
		return lessTest(a.Test, b.Test)
	})
	viols := append([]Violation(nil), r.Violations...)
	sortViolations(viols)
	builds := append([]BuildError(nil), r.Run.BuildErrors...)
	sort.SliceStable(builds, func(i, j int) bool { return builds[i].ImportPath < builds[j].ImportPath })
	pkgs := map[string]bool{}
	for _, pt := range r.Tests {
		pkgs[pt.ImportPath] = true
	}

	var b strings.Builder
	fmt.Fprintf(&b, "Suite %s (PLANO-HLA-EVOLVED.md, section 6.6)\n", PendingTag)
	fmt.Fprintf(&b, "Quarantined tests: %d (%d package(s))\n", len(r.Tests), len(pkgs))
	fmt.Fprintf(&b, "  failing (expected): %d\n", r.count(OutcomeFail))
	fmt.Fprintf(&b, "  passing unexpectedly: %d\n", r.count(OutcomePass))
	fmt.Fprintf(&b, "  skipped: %d\n", r.count(OutcomeSkip))
	fmt.Fprintf(&b, "  no result: %d\n", r.count(OutcomeNoResult))
	fmt.Fprintf(&b, "Violations of the section 6.6 rules: %d\n", len(viols))
	fmt.Fprintf(&b, "Compile errors: %d\n", len(builds))
	if r.VetOK {
		fmt.Fprintf(&b, "go vet -tags %s: ok\n", PendingTag)
	} else {
		fmt.Fprintf(&b, "go vet -tags %s: FAILED\n", PendingTag)
	}

	if len(results) > 0 {
		b.WriteString("\nTests:\n")
		for _, tr := range results {
			pt := tr.Test
			fmt.Fprintf(&b, "[%s] %s %s (%s:%d) Clause: %s; Target: %s\n",
				outcomeLabel[tr.Outcome], pt.ImportPath, pt.Name, pt.File, pt.Line,
				orNone(strings.Join(pt.Clauses, ", ")), orNone(pt.Target))
		}
	}
	if n := r.count(OutcomePass); n > 0 {
		fmt.Fprintf(&b, "\nWARNING: %d quarantined test(s) passed unexpectedly. The sprint cannot be approved until each one is explained and resolved by the stop rule (6.5, 6.6.4).\n", n)
	}
	if len(viols) > 0 {
		b.WriteString("\nViolations:\n")
		for _, v := range viols {
			who := ""
			if v.Test != "" {
				who = " " + v.Test
			}
			fmt.Fprintf(&b, "%s:%d%s: %s\n", v.File, v.Line, who, v.Msg)
		}
	}
	if len(builds) > 0 {
		b.WriteString("\nCompile errors:\n")
		for _, be := range builds {
			fmt.Fprintf(&b, "--- %s\n%s", be.ImportPath, ensureNewline(be.Output))
		}
	}
	if !r.VetOK && r.VetOutput != "" {
		fmt.Fprintf(&b, "\ngo vet output:\n%s", ensureNewline(r.VetOutput))
	}
	if r.ExitCode() == 0 {
		b.WriteString("\nResult: OK\n")
	} else {
		b.WriteString("\nResult: FAILED (rule violation, compile error, vet, skipped test or test without result)\n")
	}
	return b.String()
}

func orNone(s string) string {
	if s == "" {
		return "(missing)"
	}
	return s
}

func ensureNewline(s string) string {
	if s == "" || strings.HasSuffix(s, "\n") {
		return s
	}
	return s + "\n"
}
