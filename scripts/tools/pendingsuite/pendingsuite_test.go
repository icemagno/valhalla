package main

// Tests of the runner of the conformance_pending suite (PLANO-HLA-EVOLVED.md, section 6.6).
// The fixtures in testdata/ are independent Go modules; none of them is part of ./... of the repository.

import (
	"errors"
	"go/build"
	"math/rand"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func fixture(t *testing.T, name string) string {
	t.Helper()
	p, err := filepath.Abs(filepath.Join("testdata", name))
	if err != nil {
		t.Fatalf("fixture path %s: %v", name, err)
	}
	return p
}

func names(tests []PendingTest) []string {
	out := make([]string, 0, len(tests))
	for _, pt := range tests {
		out = append(out, pt.Name)
	}
	return out
}

func findTest(t *testing.T, tests []PendingTest, name string) PendingTest {
	t.Helper()
	for _, pt := range tests {
		if pt.Name == name {
			return pt
		}
	}
	t.Fatalf("test %s not discovered; discovered: %v", name, names(tests))
	return PendingTest{}
}

func violationFor(viols []Violation, file, test, msgPart string) bool {
	for _, v := range viols {
		if strings.HasSuffix(v.File, file) && v.Test == test && strings.Contains(v.Msg, msgPart) {
			return true
		}
	}
	return false
}

// 6.6.1: only files that require the conformance_pending tag enter the quarantine.
func TestDiscover_FindsOnlyTaggedFiles(t *testing.T) {
	tests, viols, err := Discover(fixture(t, "discover"), build.Default)
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}
	if len(viols) != 0 {
		t.Fatalf("unexpected violations: %+v", viols)
	}
	got := names(tests)
	want := []string{"TestAliased", "TestCombined", "TestReleaseTag", "TestTagged"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("discovered tests = %v, want %v", got, want)
	}
}

// Directories that the ./... pattern ignores (testdata, vendor, ".", "_", nested modules) and "_" files
// also stay out of the quarantine.
func TestDiscover_SkipsDirectoriesIgnoredByGoTool(t *testing.T) {
	tests, _, err := Discover(fixture(t, "discover"), build.Default)
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}
	for _, n := range names(tests) {
		if n == "TestMustBeIgnored" || n == "TestInNestedModule" || n == "TestUnderscoreFile" {
			t.Fatalf("test from a directory or file ignored by go was discovered: %s", n)
		}
	}
}

func TestDiscover_ExtractsLocationClausesAndTarget(t *testing.T) {
	tests, _, err := Discover(fixture(t, "discover"), build.Default)
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}
	tg := findTest(t, tests, "TestTagged")
	if tg.ImportPath != "example.com/discover/a" {
		t.Errorf("ImportPath = %q", tg.ImportPath)
	}
	if tg.File != "a/tagged_test.go" || tg.Line != 12 {
		t.Errorf("location = %s:%d, want a/tagged_test.go:12", tg.File, tg.Line)
	}
	if want := []string{"IEEE 1516.1-2010 7.17", "IEEE 1516.1-2010 7.18"}; !reflect.DeepEqual(tg.Clauses, want) {
		t.Errorf("Clauses = %v, want %v", tg.Clauses, want)
	}
	if tg.Target != "Sprint 7" {
		t.Errorf("Target = %q", tg.Target)
	}
	cb := findTest(t, tests, "TestCombined")
	if !reflect.DeepEqual(cb.Clauses, []string{"IEEE 1516.2-2010 4.2"}) || cb.Target != "T5.3" {
		t.Errorf("TestCombined: Clauses=%v Target=%q", cb.Clauses, cb.Target)
	}
	rl := findTest(t, tests, "TestReleaseTag")
	if rl.ImportPath != "example.com/discover/a" || rl.Target != "T0.4.2" {
		t.Errorf("TestReleaseTag (external _test package): ImportPath=%q Target=%q", rl.ImportPath, rl.Target)
	}
}

// 6.6.2: the target accepts sprints with a letter suffix (Sprint 2a, Sprint 2b) and tasks such as
// T2b.4, and still rejects incomplete formats and the pre-English keyword.
func TestDiscover_TargetAcceptsSprintSuffix(t *testing.T) {
	cases := []struct {
		line string
		want string // "" = rejected
	}{
		{"Target: Sprint 2a", "Sprint 2a"},
		{"Target: Sprint 2b", "Sprint 2b"},
		{"Target: Sprint 12", "Sprint 12"},
		{"Target: T2b.4", "T2b.4"},
		{"Target: T2a.1", "T2a.1"},
		{"Target: T0.4.2", "T0.4.2"},
		{"Target: T5.3", "T5.3"},
		{"Target: Sprint", ""},
		{"Target: Sprint 2ab", ""},
		{"Target: T2a", ""},
		{"Target: Tb.1", ""},
		{"Destino: Sprint 2a", ""},
		{"target: Sprint 2a", ""},
	}
	for _, c := range cases {
		got := ""
		if m := targetRe.FindStringSubmatch(c.line); m != nil {
			got = m[1]
		}
		if got != c.want {
			t.Errorf("%q: target = %q, want %q", c.line, got, c.want)
		}
	}
}

// 6.6.2: the clause line uses the "Clause:" keyword; the pre-English keyword is not a clause.
func TestDiscover_ClauseKeyword(t *testing.T) {
	cases := []struct {
		line string
		want string // "" = rejected
	}{
		{"Clause: IEEE 1516.1-2010 4.5", "IEEE 1516.1-2010 4.5"},
		{"Clause: IEEE 1516.2-2010 4.2.1", "IEEE 1516.2-2010 4.2.1"},
		{"Clause: IEEE 1516-2025 4.2", ""},
		{"Cláusula: IEEE 1516.1-2010 4.5", ""},
		{"Clausula: IEEE 1516.1-2010 4.5", ""},
		{"clause: IEEE 1516.1-2010 4.5", ""},
	}
	for _, c := range cases {
		got := ""
		if m := clauseRe.FindStringSubmatch(c.line); m != nil {
			got = m[1]
		}
		if got != c.want {
			t.Errorf("%q: clause = %q, want %q", c.line, got, c.want)
		}
	}
}

// 6.6.1: the quarantined file has to compile with the tag and cannot be restricted to a platform;
// the tag has to isolate it from the default suite; //go:build and // +build cannot diverge.
func TestDiscover_ConstraintViolations(t *testing.T) {
	_, viols, err := Discover(fixture(t, "violations"), build.Default)
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}
	cases := []struct{ file, part string }{
		{"v/platform_test.go", "never compiled"},
		{"v/plusonly_test.go", "// +build without //go:build"},
		{"v/mismatch_test.go", "diverge"},
		{"v/notisolating_test.go", "does not isolate"},
	}
	for _, c := range cases {
		if !violationFor(viols, c.file, "", c.part) {
			t.Errorf("expected violation in %s containing %q; violations: %+v", c.file, c.part, viols)
		}
	}
	for _, v := range viols {
		if strings.HasSuffix(v.File, "negplatform_test.go") {
			t.Errorf("a file with !conformance_pending cannot produce a violation: %+v", v)
		}
	}
}

// Malformed quarantined file: explicit error naming the file, never a silent partial list.
func TestDiscover_MalformedPendingFile_Error(t *testing.T) {
	tests, _, err := Discover(fixture(t, "malformed"), build.Default)
	if err == nil {
		t.Fatalf("expected an error for a malformed file; tests: %v", names(tests))
	}
	if !strings.Contains(err.Error(), "bad_test.go") {
		t.Fatalf("the error has to name the file: %v", err)
	}
}

func TestDiscover_MissingGoMod_Error(t *testing.T) {
	if _, _, err := Discover(t.TempDir(), build.Default); err == nil {
		t.Fatal("expected an error without go.mod at the root")
	}
}

// 6.6.2: clause of IEEE 1516.1-2010 or 1516.2-2010, target and citation in the matrix; the
// pre-English keywords are rejected with their own violation.
func TestRules_Violations(t *testing.T) {
	root := fixture(t, "violations")
	tests, _, err := Discover(root, build.Default)
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}
	matrix := mustRead(t, filepath.Join(root, "CONFORMANCE-MATRIX.md"))
	viols := CheckRules(tests, matrix)
	cases := []struct{ test, part string }{
		{"TestNoClause", "Clause:"},
		{"TestNoTarget", "Target:"},
		{"TestWrongStandard", "Clause:"},
		{"TestNotInMatrix", "CONFORMANCE-MATRIX.md"},
		{"TestPrefixOnly", "CONFORMANCE-MATRIX.md"},
		{"TestOldKeywords", "pre-English"},
		{"TestOldKeywords", "Clause:"},
		{"TestOldKeywords", "Target:"},
	}
	for _, c := range cases {
		if !violationFor(viols, "v/rules_test.go", c.test, c.part) {
			t.Errorf("expected violation for %s containing %q; violations: %+v", c.test, c.part, viols)
		}
	}
	for _, v := range viols {
		if v.Test == "TestCompliant" {
			t.Errorf("TestCompliant follows 6.6.2 and cannot produce a violation: %+v", v)
		}
	}
}

func TestRunPattern_QuotesNames(t *testing.T) {
	got := runPattern([]string{"TestB", "TestA", "Test.Weird"})
	want := `^(Test\.Weird|TestA|TestB)$`
	if got != want {
		t.Fatalf("runPattern = %q, want %q", got, want)
	}
}

func outcomes(r RunResult) map[string]Outcome {
	m := map[string]Outcome{}
	for _, tr := range r.Results {
		m[tr.Test.Name] = tr.Outcome
	}
	return m
}

// Runs only the quarantined tests and classifies each one; a test outside the quarantine in the same
// package does not run; a panic leaves the following tests without a result.
func TestRun_ClassifiesOutcomes(t *testing.T) {
	root := fixture(t, "run")
	tests, viols, err := Discover(root, build.Default)
	if err != nil || len(viols) != 0 {
		t.Fatalf("Discover: err=%v viols=%+v", err, viols)
	}
	res, err := RunPending(root, tests, nil)
	if err != nil {
		t.Fatalf("RunPending: %v", err)
	}
	if len(res.BuildErrors) != 0 {
		t.Fatalf("unexpected compile errors: %+v", res.BuildErrors)
	}
	want := map[string]Outcome{
		"TestPendingFails":        OutcomeFail,
		"TestPendingPasses":       OutcomePass,
		"TestPendingSkips":        OutcomeSkip,
		"TestPendingWithSubtests": OutcomeFail,
		"TestPendingPanics":       OutcomeFail,
		"TestPendingAfterPanic":   OutcomeNoResult,
	}
	if got := outcomes(res); !reflect.DeepEqual(got, want) {
		t.Fatalf("results = %v, want %v", got, want)
	}
}

func TestRun_CompileError(t *testing.T) {
	root := fixture(t, "compileerr")
	tests, _, err := Discover(root, build.Default)
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}
	res, err := RunPending(root, tests, nil)
	if err != nil {
		t.Fatalf("RunPending: %v", err)
	}
	if len(res.BuildErrors) != 1 || res.BuildErrors[0].ImportPath != "example.com/compileerr/a" {
		t.Fatalf("expected 1 compile error in example.com/compileerr/a; got %+v", res.BuildErrors)
	}
	if !strings.Contains(res.BuildErrors[0].Output, "undefinedSymbol") {
		t.Fatalf("the compiler output has to be kept: %q", res.BuildErrors[0].Output)
	}
	if got := outcomes(res)["TestDoesNotCompile"]; got != OutcomeNoResult {
		t.Fatalf("test of a package that does not compile = %q, want %q", got, OutcomeNoResult)
	}
}

// Exit codes (6.6.4): expected failure → 0; unexpected pass → 0, highlighted;
// rule violation, compile error, vet, skipped or no result → 1.
func TestExecute_ExitCodes(t *testing.T) {
	cases := []struct {
		fixture  string
		exit     int
		contains []string
	}{
		{"clean", 0, []string{"Quarantined tests: 1", "failing (expected): 1", "[EXPECTED FAILURE] example.com/clean/a TestCleanPendingFails"}},
		{"unexpectedpass", 0, []string{"passing unexpectedly: 1", "[UNEXPECTED PASS] example.com/unexpectedpass/a TestNowPasses", "stop rule"}},
		{"empty", 0, []string{"Quarantined tests: 0"}},
		{"run", 1, []string{"skipped: 1", "no result: 1"}},
		{"compileerr", 1, []string{"Compile errors: 1"}},
		{"violations", 1, []string{"Violations of the section 6.6 rules:"}},
	}
	for _, c := range cases {
		t.Run(c.fixture, func(t *testing.T) {
			root := fixture(t, c.fixture)
			report, code, err := Execute(Options{Root: root, Matrix: filepath.Join(root, "CONFORMANCE-MATRIX.md")}, nil)
			if err != nil {
				t.Fatalf("Execute: %v", err)
			}
			if code != c.exit {
				t.Errorf("exit code = %d, want %d\n%s", code, c.exit, report)
			}
			for _, s := range c.contains {
				if !strings.Contains(report, s) {
					t.Errorf("report without %q:\n%s", s, report)
				}
			}
		})
	}
}

func TestExecute_VetFailureIsReported(t *testing.T) {
	root := fixture(t, "compileerr")
	report, code, err := Execute(Options{Root: root, Matrix: filepath.Join(root, "CONFORMANCE-MATRIX.md")}, nil)
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if code != 1 || !strings.Contains(report, "go vet -tags conformance_pending: FAILED") {
		t.Fatalf("vet failure not reported (exit code %d):\n%s", code, report)
	}
}

func TestExecute_MissingMatrix_Error(t *testing.T) {
	root := fixture(t, "clean")
	if _, _, err := Execute(Options{Root: root, Matrix: filepath.Join(root, "MISSING.md")}, nil); err == nil {
		t.Fatal("expected an error with the matrix missing")
	}
}

func TestExecute_MalformedFile_Error(t *testing.T) {
	root := fixture(t, "malformed")
	if _, _, err := Execute(Options{Root: root, Matrix: filepath.Join(root, "CONFORMANCE-MATRIX.md")}, nil); err == nil {
		t.Fatal("expected an error with a malformed quarantined file")
	}
}

// Report determinism: 10 assemblies with shuffled inputs (fixed seeds) produce identical bytes.
// The 100-run rule of section 6.3 applies only to serialization and protocol.
func TestReport_Deterministic10(t *testing.T) {
	root := fixture(t, "run")
	tests, _, err := Discover(root, build.Default)
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}
	res, err := RunPending(root, tests, nil)
	if err != nil {
		t.Fatalf("RunPending: %v", err)
	}
	viols := []Violation{
		{File: "b/x_test.go", Line: 3, Test: "TestZ", Msg: "m2"},
		{File: "a/x_test.go", Line: 9, Test: "TestY", Msg: "m1"},
		{File: "a/x_test.go", Line: 2, Test: "", Msg: "m0"},
	}
	base := Report{Tests: tests, Violations: viols, VetOK: true, Run: res}
	first := FormatReport(base)
	for i := range 10 {
		rng := rand.New(rand.NewSource(int64(i + 1)))
		r := Report{
			Tests:      shuffled(rng, base.Tests),
			Violations: shuffled(rng, base.Violations),
			VetOK:      true,
			Run:        RunResult{Results: shuffled(rng, base.Run.Results), BuildErrors: shuffled(rng, base.Run.BuildErrors)},
		}
		if got := FormatReport(r); got != first {
			t.Fatalf("iteration %d: different report\n--- first\n%s\n--- got\n%s", i, first, got)
		}
	}
}

// Determinism of the full run (real go subprocesses): two identical runs, byte by byte.
func TestExecute_RepeatedRunsIdentical(t *testing.T) {
	root := fixture(t, "run")
	opts := Options{Root: root, Matrix: filepath.Join(root, "CONFORMANCE-MATRIX.md")}
	first, _, err := Execute(opts, nil)
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}
	second, _, err := Execute(opts, nil)
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if second != first {
		t.Fatalf("second run differs\n--- first\n%s\n--- second\n%s", first, second)
	}
}

func TestReport_NoAbsolutePathsOrTimings(t *testing.T) {
	root := fixture(t, "run")
	report, _, err := Execute(Options{Root: root, Matrix: filepath.Join(root, "CONFORMANCE-MATRIX.md")}, nil)
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if strings.Contains(report, filepath.ToSlash(root)) || strings.Contains(report, root) {
		t.Fatalf("the report contains an absolute path:\n%s", report)
	}
	for _, bad := range []string{"(0.0", "elapsed", "Elapsed"} {
		if strings.Contains(report, bad) {
			t.Fatalf("the report contains a timing (%q):\n%s", bad, report)
		}
	}
}

type failingWriter struct{}

func (failingWriter) Write(p []byte) (int, error) { return 0, errors.New("write refused") }

// A write error on the diagnostic output (-v) cannot be swallowed.
func TestExecute_DiagnosticWriteError_Reported(t *testing.T) {
	root := fixture(t, "clean")
	_, code, err := Execute(Options{Root: root, Matrix: filepath.Join(root, "CONFORMANCE-MATRIX.md")}, failingWriter{})
	if err == nil || !strings.Contains(err.Error(), "write refused") || code != 2 {
		t.Fatalf("expected a write error with exit code 2; got exit code %d, error %v", code, err)
	}
}

// An error writing the report to stdout cannot be swallowed.
func TestRun_StdoutWriteError_ExitCode2(t *testing.T) {
	root := fixture(t, "empty")
	var stderr strings.Builder
	code := run([]string{"-root", root}, failingWriter{}, &stderr)
	if code != 2 || !strings.Contains(stderr.String(), "write refused") {
		t.Fatalf("expected exit code 2 with the error on stderr; got %d, stderr %q", code, stderr.String())
	}
}

func mustRead(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return string(data)
}

func shuffled[T any](rng *rand.Rand, in []T) []T {
	out := append([]T(nil), in...)
	rng.Shuffle(len(out), func(i, j int) { out[i], out[j] = out[j], out[i] })
	return out
}
