package main

import (
	"fmt"
	"sort"
	"strings"
)

// Report reúne tudo o que o relatório da suíte em quarentena apresenta.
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

// ExitCode segue a seção 6.6: falhas dos testes em quarentena são esperadas (0); teste passando
// inesperadamente é reportado, sem falhar (0); violação de regra, erro de compilação, falha do vet,
// teste pulado ou sem resultado escondem o estado real e falham (1).
func (r Report) ExitCode() int {
	if len(r.Violations) > 0 || !r.VetOK || len(r.Run.BuildErrors) > 0 ||
		r.count(OutcomeSkip) > 0 || r.count(OutcomeNoResult) > 0 {
		return 1
	}
	return 0
}

var outcomeLabel = map[Outcome]string{
	OutcomeFail:     "FALHA ESPERADA",
	OutcomePass:     "PASSOU INESPERADAMENTE",
	OutcomeSkip:     "PULADO",
	OutcomeNoResult: "SEM RESULTADO",
}

var outcomeOrder = map[Outcome]int{OutcomePass: 0, OutcomeNoResult: 1, OutcomeSkip: 2, OutcomeFail: 3}

// FormatReport produz o relatório. A saída é determinística: tudo é ordenado aqui, e o relatório
// não contém tempos nem caminhos absolutos.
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
	fmt.Fprintf(&b, "Suíte %s (PLANO-HLA-EVOLVED.md, seção 6.6)\n", PendingTag)
	fmt.Fprintf(&b, "Testes em quarentena: %d (%d pacote(s))\n", len(r.Tests), len(pkgs))
	fmt.Fprintf(&b, "  falhando (esperado): %d\n", r.count(OutcomeFail))
	fmt.Fprintf(&b, "  passando inesperadamente: %d\n", r.count(OutcomePass))
	fmt.Fprintf(&b, "  pulados: %d\n", r.count(OutcomeSkip))
	fmt.Fprintf(&b, "  sem resultado: %d\n", r.count(OutcomeNoResult))
	fmt.Fprintf(&b, "Violações das regras da seção 6.6: %d\n", len(viols))
	fmt.Fprintf(&b, "Erros de compilação: %d\n", len(builds))
	if r.VetOK {
		fmt.Fprintf(&b, "go vet -tags %s: ok\n", PendingTag)
	} else {
		fmt.Fprintf(&b, "go vet -tags %s: FALHOU\n", PendingTag)
	}

	if len(results) > 0 {
		b.WriteString("\nTestes:\n")
		for _, tr := range results {
			pt := tr.Test
			fmt.Fprintf(&b, "[%s] %s %s (%s:%d) Cláusula: %s; Destino: %s\n",
				outcomeLabel[tr.Outcome], pt.ImportPath, pt.Name, pt.File, pt.Line,
				orNone(strings.Join(pt.Clauses, ", ")), orNone(pt.Target))
		}
	}
	if n := r.count(OutcomePass); n > 0 {
		fmt.Fprintf(&b, "\nATENÇÃO: %d teste(s) em quarentena passaram inesperadamente. A sprint não pode ser aprovada até cada um ser explicado e resolvido pela regra de parada (6.5, 6.6.4).\n", n)
	}
	if len(viols) > 0 {
		b.WriteString("\nViolações:\n")
		for _, v := range viols {
			who := ""
			if v.Test != "" {
				who = " " + v.Test
			}
			fmt.Fprintf(&b, "%s:%d%s: %s\n", v.File, v.Line, who, v.Msg)
		}
	}
	if len(builds) > 0 {
		b.WriteString("\nErros de compilação:\n")
		for _, be := range builds {
			fmt.Fprintf(&b, "--- %s\n%s", be.ImportPath, ensureNewline(be.Output))
		}
	}
	if !r.VetOK && r.VetOutput != "" {
		fmt.Fprintf(&b, "\nSaída do go vet:\n%s", ensureNewline(r.VetOutput))
	}
	if r.ExitCode() == 0 {
		b.WriteString("\nResultado: OK\n")
	} else {
		b.WriteString("\nResultado: FALHA (violação de regra, compilação, vet, teste pulado ou sem resultado)\n")
	}
	return b.String()
}

func orNone(s string) string {
	if s == "" {
		return "(ausente)"
	}
	return s
}

func ensureNewline(s string) string {
	if s == "" || strings.HasSuffix(s, "\n") {
		return s
	}
	return s + "\n"
}
