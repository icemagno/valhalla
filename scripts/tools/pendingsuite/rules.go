package main

import (
	"regexp"
	"sort"
)

// CheckRules applies rule 6.6.2 to each quarantined test: clause of IEEE 1516.1-2010 or 1516.2-2010,
// target (sprint or task) and citation of the test name, as a whole word, in the matrix. The
// pre-English keywords of the quarantine are rejected with their own violation.
func CheckRules(tests []PendingTest, matrix string) []Violation {
	var viols []Violation
	for _, pt := range tests {
		add := func(msg string) {
			viols = append(viols, Violation{File: pt.File, Line: pt.Line, Test: pt.Name, Msg: msg})
		}
		if len(pt.OldKeywords) > 0 {
			add("uses the pre-English quarantine keywords; write 'Clause: IEEE 1516.1-2010 n.m' and 'Target: Sprint N' instead (6.6.2)")
		}
		if len(pt.Clauses) == 0 {
			add("no 'Clause: IEEE 1516.1-2010 n.m' (or 1516.2-2010) line in the test comment (6.6.2)")
		}
		if pt.Target == "" {
			add("no 'Target: Sprint N' (or Na) or 'Target: TN.M' (or TNa.M) line in the test comment (6.6.2)")
		}
		word := regexp.MustCompile(`(^|[^\pL\pN_])` + regexp.QuoteMeta(pt.Name) + `($|[^\pL\pN_])`)
		if !word.MatchString(matrix) {
			add("not cited in CONFORMANCE-MATRIX.md (6.6.2)")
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
