package main

// Testes do executor da suíte conformance_pending (PLANO-HLA-EVOLVED.md, seção 6.6).
// As fixtures em testdata/ são módulos Go independentes; nenhuma delas faz parte de ./... do repositório.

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
		t.Fatalf("caminho da fixture %s: %v", name, err)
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
	t.Fatalf("teste %s não descoberto; descobertos: %v", name, names(tests))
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

// 6.6.1: só arquivos que exigem a tag conformance_pending entram na quarentena.
func TestDiscover_FindsOnlyTaggedFiles(t *testing.T) {
	tests, viols, err := Discover(fixture(t, "discover"), build.Default)
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}
	if len(viols) != 0 {
		t.Fatalf("violações inesperadas: %+v", viols)
	}
	got := names(tests)
	want := []string{"TestAliased", "TestCombined", "TestReleaseTag", "TestTagged"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("testes descobertos = %v, esperado %v", got, want)
	}
}

// Diretórios que o padrão ./... ignora (testdata, vendor, ".", "_", módulos aninhados) e arquivos "_"
// também ficam fora da quarentena.
func TestDiscover_SkipsDirectoriesIgnoredByGoTool(t *testing.T) {
	tests, _, err := Discover(fixture(t, "discover"), build.Default)
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}
	for _, n := range names(tests) {
		if n == "TestMustBeIgnored" || n == "TestInNestedModule" || n == "TestUnderscoreFile" {
			t.Fatalf("teste de diretório/arquivo ignorado pelo go foi descoberto: %s", n)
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
		t.Errorf("local = %s:%d, esperado a/tagged_test.go:12", tg.File, tg.Line)
	}
	if want := []string{"IEEE 1516.1-2010 7.17", "IEEE 1516.1-2010 7.18"}; !reflect.DeepEqual(tg.Clauses, want) {
		t.Errorf("Clauses = %v, esperado %v", tg.Clauses, want)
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
		t.Errorf("TestReleaseTag (pacote externo _test): ImportPath=%q Target=%q", rl.ImportPath, rl.Target)
	}
}

// 6.6.2: o destino aceita sprints com sufixo de letra (Sprint 2a, Sprint 2b) e tarefas como T2b.4,
// e continua rejeitando formatos incompletos.
func TestDiscover_TargetAcceptsSprintSuffix(t *testing.T) {
	cases := []struct {
		line string
		want string // "" = rejeitado
	}{
		{"Destino: Sprint 2a", "Sprint 2a"},
		{"Destino: Sprint 2b", "Sprint 2b"},
		{"Destino: Sprint 12", "Sprint 12"},
		{"Destino: T2b.4", "T2b.4"},
		{"Destino: T2a.1", "T2a.1"},
		{"Destino: T0.4.2", "T0.4.2"},
		{"Destino: T5.3", "T5.3"},
		{"Destino: Sprint", ""},
		{"Destino: Sprint 2ab", ""},
		{"Destino: T2a", ""},
		{"Destino: Tb.1", ""},
	}
	for _, c := range cases {
		got := ""
		if m := targetRe.FindStringSubmatch(c.line); m != nil {
			got = m[1]
		}
		if got != c.want {
			t.Errorf("%q: destino = %q, esperado %q", c.line, got, c.want)
		}
	}
}

// 6.6.1: o arquivo em quarentena precisa ser compilado com a tag e não pode ser restrito a uma plataforma;
// a tag precisa isolá-lo da suíte padrão; //go:build e // +build não podem divergir.
func TestDiscover_ConstraintViolations(t *testing.T) {
	_, viols, err := Discover(fixture(t, "violations"), build.Default)
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}
	cases := []struct{ file, part string }{
		{"v/platform_test.go", "nunca é compilado"},
		{"v/plusonly_test.go", "// +build sem //go:build"},
		{"v/mismatch_test.go", "divergem"},
		{"v/notisolating_test.go", "não isola"},
	}
	for _, c := range cases {
		if !violationFor(viols, c.file, "", c.part) {
			t.Errorf("violação esperada em %s contendo %q; violações: %+v", c.file, c.part, viols)
		}
	}
	for _, v := range viols {
		if strings.HasSuffix(v.File, "negplatform_test.go") {
			t.Errorf("arquivo com !conformance_pending não pode gerar violação: %+v", v)
		}
	}
}

// Arquivo malformado em quarentena: erro explícito com o nome do arquivo, nunca lista parcial silenciosa.
func TestDiscover_MalformedPendingFile_Error(t *testing.T) {
	tests, _, err := Discover(fixture(t, "malformed"), build.Default)
	if err == nil {
		t.Fatalf("esperado erro para arquivo malformado; testes: %v", names(tests))
	}
	if !strings.Contains(err.Error(), "bad_test.go") {
		t.Fatalf("o erro precisa citar o arquivo: %v", err)
	}
}

func TestDiscover_MissingGoMod_Error(t *testing.T) {
	if _, _, err := Discover(t.TempDir(), build.Default); err == nil {
		t.Fatal("esperado erro sem go.mod na raiz")
	}
}

// 6.6.2: cláusula da IEEE 1516.1-2010 ou 1516.2-2010, destino e citação na matriz.
func TestRules_Violations(t *testing.T) {
	root := fixture(t, "violations")
	tests, _, err := Discover(root, build.Default)
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}
	matrix := mustRead(t, filepath.Join(root, "CONFORMANCE-MATRIX.md"))
	viols := CheckRules(tests, matrix)
	cases := []struct{ test, part string }{
		{"TestNoClause", "Cláusula"},
		{"TestNoTarget", "Destino"},
		{"TestWrongStandard", "Cláusula"},
		{"TestNotInMatrix", "CONFORMANCE-MATRIX.md"},
		{"TestPrefixOnly", "CONFORMANCE-MATRIX.md"},
	}
	for _, c := range cases {
		if !violationFor(viols, "v/rules_test.go", c.test, c.part) {
			t.Errorf("violação esperada para %s contendo %q; violações: %+v", c.test, c.part, viols)
		}
	}
	for _, v := range viols {
		if v.Test == "TestCompliant" {
			t.Errorf("TestCompliant cumpre a 6.6.2 e não pode gerar violação: %+v", v)
		}
	}
}

func TestRunPattern_QuotesNames(t *testing.T) {
	got := runPattern([]string{"TestB", "TestA", "Test.Weird"})
	want := `^(Test\.Weird|TestA|TestB)$`
	if got != want {
		t.Fatalf("runPattern = %q, esperado %q", got, want)
	}
}

func outcomes(r RunResult) map[string]Outcome {
	m := map[string]Outcome{}
	for _, tr := range r.Results {
		m[tr.Test.Name] = tr.Outcome
	}
	return m
}

// Executa só os testes em quarentena e classifica cada um; um teste fora da quarentena no mesmo pacote
// não roda; pânico deixa os testes seguintes sem resultado.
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
		t.Fatalf("erros de compilação inesperados: %+v", res.BuildErrors)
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
		t.Fatalf("resultados = %v, esperado %v", got, want)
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
		t.Fatalf("esperado 1 erro de compilação em example.com/compileerr/a; obtido %+v", res.BuildErrors)
	}
	if !strings.Contains(res.BuildErrors[0].Output, "undefinedSymbol") {
		t.Fatalf("a saída do erro de compilação precisa ser preservada: %q", res.BuildErrors[0].Output)
	}
	if got := outcomes(res)["TestDoesNotCompile"]; got != OutcomeNoResult {
		t.Fatalf("teste de pacote que não compila = %q, esperado %q", got, OutcomeNoResult)
	}
}

// Códigos de saída (6.6.4): falha esperada → 0; passou inesperadamente → 0 com destaque;
// violação de regra, compilação, vet, pulado ou sem resultado → 1.
func TestExecute_ExitCodes(t *testing.T) {
	cases := []struct {
		fixture  string
		exit     int
		contains []string
	}{
		{"clean", 0, []string{"Testes em quarentena: 1", "falhando (esperado): 1", "[FALHA ESPERADA] example.com/clean/a TestCleanPendingFails"}},
		{"unexpectedpass", 0, []string{"passando inesperadamente: 1", "[PASSOU INESPERADAMENTE] example.com/unexpectedpass/a TestNowPasses", "regra de parada"}},
		{"empty", 0, []string{"Testes em quarentena: 0"}},
		{"run", 1, []string{"pulados: 1", "sem resultado: 1"}},
		{"compileerr", 1, []string{"Erros de compilação: 1"}},
		{"violations", 1, []string{"Violações das regras da seção 6.6:"}},
	}
	for _, c := range cases {
		t.Run(c.fixture, func(t *testing.T) {
			root := fixture(t, c.fixture)
			report, code, err := Execute(Options{Root: root, Matrix: filepath.Join(root, "CONFORMANCE-MATRIX.md")}, nil)
			if err != nil {
				t.Fatalf("Execute: %v", err)
			}
			if code != c.exit {
				t.Errorf("código de saída = %d, esperado %d\n%s", code, c.exit, report)
			}
			for _, s := range c.contains {
				if !strings.Contains(report, s) {
					t.Errorf("relatório sem %q:\n%s", s, report)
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
	if code != 1 || !strings.Contains(report, "go vet -tags conformance_pending: FALHOU") {
		t.Fatalf("falha do vet não reportada (código %d):\n%s", code, report)
	}
}

func TestExecute_MissingMatrix_Error(t *testing.T) {
	root := fixture(t, "clean")
	if _, _, err := Execute(Options{Root: root, Matrix: filepath.Join(root, "NAO-EXISTE.md")}, nil); err == nil {
		t.Fatal("esperado erro com a matriz ausente")
	}
}

func TestExecute_MalformedFile_Error(t *testing.T) {
	root := fixture(t, "malformed")
	if _, _, err := Execute(Options{Root: root, Matrix: filepath.Join(root, "CONFORMANCE-MATRIX.md")}, nil); err == nil {
		t.Fatal("esperado erro com arquivo malformado em quarentena")
	}
}

// Determinismo do relatório: 10 montagens com as entradas embaralhadas (sementes fixas) produzem bytes idênticos.
// A regra das 100 execuções da seção 6.3 vale só para serialização e protocolo.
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
			t.Fatalf("iteração %d: relatório diferente\n--- primeiro\n%s\n--- obtido\n%s", i, first, got)
		}
	}
}

// Determinismo da execução completa (subprocessos reais do go): duas execuções idênticas byte a byte.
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
		t.Fatalf("segunda execução diferente\n--- primeira\n%s\n--- segunda\n%s", first, second)
	}
}

func TestReport_NoAbsolutePathsOrTimings(t *testing.T) {
	root := fixture(t, "run")
	report, _, err := Execute(Options{Root: root, Matrix: filepath.Join(root, "CONFORMANCE-MATRIX.md")}, nil)
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if strings.Contains(report, filepath.ToSlash(root)) || strings.Contains(report, root) {
		t.Fatalf("o relatório contém caminho absoluto:\n%s", report)
	}
	for _, bad := range []string{"(0.0", "elapsed", "Elapsed"} {
		if strings.Contains(report, bad) {
			t.Fatalf("o relatório contém tempo (%q):\n%s", bad, report)
		}
	}
}

type failingWriter struct{}

func (failingWriter) Write(p []byte) (int, error) { return 0, errors.New("escrita recusada") }

// Erro de escrita na saída de diagnóstico (-v) não pode ser engolido.
func TestExecute_DiagnosticWriteError_Reported(t *testing.T) {
	root := fixture(t, "clean")
	_, code, err := Execute(Options{Root: root, Matrix: filepath.Join(root, "CONFORMANCE-MATRIX.md")}, failingWriter{})
	if err == nil || !strings.Contains(err.Error(), "escrita recusada") || code != 2 {
		t.Fatalf("esperado erro de escrita com código 2; obtido código %d, erro %v", code, err)
	}
}

// Erro ao escrever o relatório em stdout não pode ser engolido.
func TestRun_StdoutWriteError_ExitCode2(t *testing.T) {
	root := fixture(t, "empty")
	var stderr strings.Builder
	code := run([]string{"-root", root}, failingWriter{}, &stderr)
	if code != 2 || !strings.Contains(stderr.String(), "escrita recusada") {
		t.Fatalf("esperado código 2 com o erro em stderr; obtido %d, stderr %q", code, stderr.String())
	}
}

func mustRead(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ler %s: %v", path, err)
	}
	return string(data)
}

func shuffled[T any](rng *rand.Rand, in []T) []T {
	out := append([]T(nil), in...)
	rng.Shuffle(len(out), func(i, j int) { out[i], out[j] = out[j], out[i] })
	return out
}
