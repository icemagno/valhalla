package main

import (
	"regexp"
	"sort"
)

// CheckRules aplica a regra 6.6.2 a cada teste em quarentena: cláusula da IEEE 1516.1-2010 ou
// 1516.2-2010, destino (sprint ou tarefa) e citação do nome do teste, como palavra inteira, na matriz.
func CheckRules(tests []PendingTest, matrix string) []Violation {
	var viols []Violation
	for _, pt := range tests {
		add := func(msg string) {
			viols = append(viols, Violation{File: pt.File, Line: pt.Line, Test: pt.Name, Msg: msg})
		}
		if len(pt.Clauses) == 0 {
			add("sem linha 'Cláusula: IEEE 1516.1-2010 n.m' (ou 1516.2-2010) no comentário do teste (6.6.2)")
		}
		if pt.Target == "" {
			add("sem linha 'Destino: Sprint N' (ou Na) ou 'Destino: TN.M' (ou TNa.M) no comentário do teste (6.6.2)")
		}
		word := regexp.MustCompile(`(^|[^\pL\pN_])` + regexp.QuoteMeta(pt.Name) + `($|[^\pL\pN_])`)
		if !word.MatchString(matrix) {
			add("não citado na CONFORMANCE-MATRIX.md (6.6.2)")
		}
	}
	sortViolations(viols)
	return viols
}

func sortViolations(v []Violation) {
	sort.SliceStable(v, func(i, j int) bool {
		a, b := v[i], v[j]
		if a.File != b.File {
			return a.File < b.File
		}
		if a.Line != b.Line {
			return a.Line < b.Line
		}
		if a.Test != b.Test {
			return a.Test < b.Test
		}
		return a.Msg < b.Msg
	})
}
