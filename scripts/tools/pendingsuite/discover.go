package main

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"go/ast"
	"go/build"
	"go/build/constraint"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

// PendingTag is the build tag of the quarantine (PLANO-HLA-EVOLVED.md, section 6.6).
const PendingTag = "conformance_pending"

// utf8BOM is the byte order mark that may start a source file.
const utf8BOM = string(rune(0xFEFF))

// maxConstraintTags limits the enumeration of assignments used to compare build expressions.
const maxConstraintTags = 12

// PendingTest is a test function declared in a file that compiles only with the conformance_pending tag.
type PendingTest struct {
	ImportPath  string   // import path of the package
	File        string   // path relative to the root, with forward slashes
	Line        int      // line of the function declaration
	Name        string   // name of the test function
	Clauses     []string // "Clause: IEEE 1516.x-2010 n.m" lines of the comment
	Target      string   // "Target: Sprint N" (or Na) or "Target: TN.M" (or TNa.M) line of the comment
	OldKeywords []string // lines of the comment that still use the pre-English keywords (rejected)
}

// Violation is a breach of a section 6.6 rule. An empty Test means a violation of the file.
type Violation struct {
	File string
	Line int
	Test string
	Msg  string
}

var (
	clauseRe = regexp.MustCompile(`(?m)^Clause:\s*(IEEE 1516\.[12]-2010 \d+(?:\.\d+)*)\b`)
	targetRe = regexp.MustCompile(`(?m)^Target:\s*(Sprint \d+[a-z]?|T\d+[a-z]?\.\d+(?:\.\d+)?)\b`)
	// oldKeywordRe matches the pre-English keywords of the quarantine (Portuguese words for clause
	// and target), rejected since T0.4.0.10.1. Written with escapes so that the source stays English.
	oldKeywordRe = regexp.MustCompile(`(?m)^(?:Cl[\x{e1}a]usula|Destino):`)
)

// Discover walks the module at root with the same exclusions as the ./... pattern (testdata, vendor,
// directories starting with "." or "_", nested modules) and returns the quarantined tests, sorted by
// package, file and line, and the violations of the build tag rules.
// A quarantined file that cannot be parsed is an error, never a partial result.
func Discover(root string, bctx build.Context) ([]PendingTest, []Violation, error) {
	modPath, err := readModulePath(filepath.Join(root, "go.mod"))
	if err != nil {
		return nil, nil, err
	}
	var tests []PendingTest
	var viols []Violation
	walkErr := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		name := d.Name()
		if d.IsDir() {
			if p == root {
				return nil
			}
			if name == "testdata" || name == "vendor" || strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_") {
				return filepath.SkipDir
			}
			if _, err := os.Stat(filepath.Join(p, "go.mod")); err == nil {
				return filepath.SkipDir
			} else if !errors.Is(err, fs.ErrNotExist) {
				return err
			}
			return nil
		}
		if !strings.HasSuffix(name, "_test.go") || strings.HasPrefix(name, "_") || strings.HasPrefix(name, ".") {
			return nil
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		ft, fv, err := inspectFile(p, rel, importPathFor(modPath, path.Dir(rel)), bctx)
		if err != nil {
			return err
		}
		tests = append(tests, ft...)
		viols = append(viols, fv...)
		return nil
	})
	if walkErr != nil {
		return nil, nil, walkErr
	}
	sort.SliceStable(tests, func(i, j int) bool { return lessTest(tests[i], tests[j]) })
	sortViolations(viols)
	return tests, viols, nil
}

func lessTest(a, b PendingTest) bool {
	if a.ImportPath != b.ImportPath {
		return a.ImportPath < b.ImportPath
	}
	if a.File != b.File {
		return a.File < b.File
	}
	if a.Line != b.Line {
		return a.Line < b.Line
	}
	return a.Name < b.Name
}

func importPathFor(modPath, relDir string) string {
	if relDir == "." || relDir == "" {
		return modPath
	}
	return modPath + "/" + relDir
}

func readModulePath(goMod string) (string, error) {
	data, err := os.ReadFile(goMod)
	if err != nil {
		return "", fmt.Errorf("root go.mod: %w", err)
	}
	sc := bufio.NewScanner(bytes.NewReader(data))
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) == 2 && f[0] == "module" {
			return strings.Trim(f[1], `"`), nil
		}
	}
	if err := sc.Err(); err != nil {
		return "", fmt.Errorf("%s: %w", goMod, err)
	}
	return "", fmt.Errorf("%s: missing module directive", goMod)
}

type constraintLine struct {
	line int
	text string
	expr constraint.Expr
}

// headerConstraints returns the //go:build and // +build lines of the header (before the package
// clause), as go/build considers them: only line comments and blank lines may precede them.
func headerConstraints(data []byte, rel string) (goBuild, plusBuild []constraintLine, err error) {
	sc := bufio.NewScanner(bytes.NewReader(data))
	sc.Buffer(make([]byte, 64*1024), 1<<20)
	n := 0
	for sc.Scan() {
		n++
		line := strings.TrimSpace(sc.Text())
		if n == 1 {
			line = strings.TrimPrefix(line, utf8BOM)
		}
		if line == "" {
			continue
		}
		if !strings.HasPrefix(line, "//") {
			break
		}
		isGo, isPlus := constraint.IsGoBuild(line), constraint.IsPlusBuild(line)
		if !isGo && !isPlus {
			continue
		}
		expr, perr := constraint.Parse(line)
		if perr != nil {
			return nil, nil, fmt.Errorf("%s:%d: invalid build constraint: %w", rel, n, perr)
		}
		cl := constraintLine{line: n, text: line, expr: expr}
		if isGo {
			goBuild = append(goBuild, cl)
		} else {
			plusBuild = append(plusBuild, cl)
		}
	}
	if err := sc.Err(); err != nil {
		return nil, nil, fmt.Errorf("%s: %w", rel, err)
	}
	return goBuild, plusBuild, nil
}

func exprTags(e constraint.Expr, set map[string]bool) {
	switch x := e.(type) {
	case *constraint.TagExpr:
		set[x.Tag] = true
	case *constraint.NotExpr:
		exprTags(x.X, set)
	case *constraint.AndExpr:
		exprTags(x.X, set)
		exprTags(x.Y, set)
	case *constraint.OrExpr:
		exprTags(x.X, set)
		exprTags(x.Y, set)
	}
}

func sortedTags(exprs ...constraint.Expr) []string {
	set := map[string]bool{}
	for _, e := range exprs {
		exprTags(e, set)
	}
	out := make([]string, 0, len(set))
	for t := range set {
		out = append(out, t)
	}
	sort.Strings(out)
	return out
}

// forEachAssignment calls fn for each boolean assignment of the tags; it stops early if fn returns true.
func forEachAssignment(tags []string, fn func(map[string]bool) bool) bool {
	for mask := 0; mask < 1<<len(tags); mask++ {
		a := make(map[string]bool, len(tags))
		for i, t := range tags {
			a[t] = mask&(1<<i) != 0
		}
		if fn(a) {
			return true
		}
	}
	return false
}

func eval(e constraint.Expr, a map[string]bool) bool {
	return e.Eval(func(tag string) bool { return a[tag] })
}

func andAll(lines []constraintLine) constraint.Expr {
	e := lines[0].expr
	for _, l := range lines[1:] {
		e = &constraint.AndExpr{X: e, Y: l.expr}
	}
	return e
}

// requiresPendingSomewhere reports whether some combination of the other tags makes the file compile
// with conformance_pending and not without it.
func requiresPendingSomewhere(e constraint.Expr) (bool, error) {
	var others []string
	for _, t := range sortedTags(e) {
		if t != PendingTag {
			others = append(others, t)
		}
	}
	if len(others) > maxConstraintTags {
		return false, fmt.Errorf("constraint with %d tags exceeds the limit of %d", len(others), maxConstraintTags)
	}
	return forEachAssignment(others, func(a map[string]bool) bool {
		a[PendingTag] = true
		with := eval(e, a)
		a[PendingTag] = false
		return with && !eval(e, a)
	}), nil
}

func withTag(bctx build.Context, on bool) build.Context {
	c := bctx
	c.BuildTags = nil
	for _, t := range bctx.BuildTags {
		if t != PendingTag {
			c.BuildTags = append(c.BuildTags, t)
		}
	}
	if on {
		c.BuildTags = append(c.BuildTags, PendingTag)
	}
	return c
}

func inspectFile(abs, rel, importPath string, bctx build.Context) ([]PendingTest, []Violation, error) {
	data, err := os.ReadFile(abs)
	if err != nil {
		return nil, nil, err
	}
	goBuild, plusBuild, err := headerConstraints(data, rel)
	if err != nil {
		return nil, nil, err
	}
	mentions := false
	for _, l := range append(append([]constraintLine{}, goBuild...), plusBuild...) {
		for _, t := range sortedTags(l.expr) {
			if t == PendingTag {
				mentions = true
			}
		}
	}
	if !mentions {
		return nil, nil, nil
	}
	fileViol := func(line int, msg string) []Violation {
		return []Violation{{File: rel, Line: line, Msg: msg}}
	}
	if len(goBuild) == 0 {
		return nil, fileViol(plusBuild[0].line, "// +build without //go:build: use //go:build "+PendingTag), nil
	}
	if len(goBuild) > 1 {
		return nil, fileViol(goBuild[1].line, "more than one //go:build line"), nil
	}
	if len(plusBuild) > 0 {
		gb, pb := goBuild[0].expr, andAll(plusBuild)
		tags := sortedTags(gb, pb)
		if len(tags) > maxConstraintTags {
			return nil, fileViol(goBuild[0].line, fmt.Sprintf("constraint with %d tags exceeds the limit of %d", len(tags), maxConstraintTags)), nil
		}
		if forEachAssignment(tags, func(a map[string]bool) bool { return eval(gb, a) != eval(pb, a) }) {
			return nil, fileViol(plusBuild[0].line, "//go:build and // +build diverge"), nil
		}
	}

	dir, name := filepath.Split(abs)
	withCtx, withoutCtx := withTag(bctx, true), withTag(bctx, false)
	mWith, err := withCtx.MatchFile(dir, name)
	if err != nil {
		return nil, nil, fmt.Errorf("%s: %w", rel, err)
	}
	mWithout, err := withoutCtx.MatchFile(dir, name)
	if err != nil {
		return nil, nil, fmt.Errorf("%s: %w", rel, err)
	}
	switch {
	case mWith && mWithout:
		return nil, fileViol(goBuild[0].line, "the constraint does not isolate the file from the default suite: it also compiles without "+PendingTag), nil
	case !mWith && !mWithout:
		positive, err := requiresPendingSomewhere(goBuild[0].expr)
		if err != nil {
			return nil, fileViol(goBuild[0].line, err.Error()), nil
		}
		if positive {
			return nil, fileViol(goBuild[0].line, "quarantined file is never compiled on this platform: the quarantine cannot depend on the platform or on other tags"), nil
		}
		return nil, nil, nil
	case !mWith && mWithout:
		return nil, nil, nil // file with !conformance_pending: it belongs to the default suite
	}

	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, abs, data, parser.ParseComments)
	if err != nil {
		return nil, nil, fmt.Errorf("%s: malformed quarantined file: %w", rel, err)
	}
	testingName := ""
	for _, imp := range f.Imports {
		if strings.Trim(imp.Path.Value, `"`) != "testing" {
			continue
		}
		testingName = "testing"
		if imp.Name != nil {
			testingName = imp.Name.Name
		}
	}
	if testingName == "" || testingName == "_" {
		return nil, nil, nil
	}
	var tests []PendingTest
	for _, decl := range f.Decls {
		fd, ok := decl.(*ast.FuncDecl)
		if !ok || !isTestFunc(fd, testingName) {
			continue
		}
		pt := PendingTest{
			ImportPath: importPath,
			File:       rel,
			Line:       fset.Position(fd.Pos()).Line,
			Name:       fd.Name.Name,
		}
		if fd.Doc != nil {
			doc := fd.Doc.Text()
			for _, m := range clauseRe.FindAllStringSubmatch(doc, -1) {
				pt.Clauses = append(pt.Clauses, m[1])
			}
			if m := targetRe.FindStringSubmatch(doc); m != nil {
				pt.Target = m[1]
			}
			pt.OldKeywords = oldKeywordRe.FindAllString(doc, -1)
		}
		tests = append(tests, pt)
	}
	return tests, nil, nil
}

// isTestFunc applies the go test rule: func TestXxx(t *testing.T), without receiver or type
// parameters, with Xxx not starting with a lower case letter.
func isTestFunc(fd *ast.FuncDecl, testingName string) bool {
	if fd.Recv != nil || fd.Type.TypeParams != nil || !strings.HasPrefix(fd.Name.Name, "Test") {
		return false
	}
	if rest := fd.Name.Name[len("Test"):]; rest != "" {
		r, _ := utf8.DecodeRuneInString(rest)
		if unicode.IsLower(r) {
			return false
		}
	}
	if fd.Type.Results != nil && len(fd.Type.Results.List) > 0 {
		return false
	}
	params := fd.Type.Params.List
	if len(params) != 1 || len(params[0].Names) > 1 {
		return false
	}
	star, ok := params[0].Type.(*ast.StarExpr)
	if !ok {
		return false
	}
	if testingName == "." {
		id, ok := star.X.(*ast.Ident)
		return ok && id.Name == "T"
	}
	sel, ok := star.X.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "T" {
		return false
	}
	pkg, ok := sel.X.(*ast.Ident)
	return ok && pkg.Name == testingName
}
