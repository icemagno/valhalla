package common

// Guard for the VAL4 exception codes (T0.4.0.8, TM-020, TM-032): outside the generated table no
// production code turns a loose number into an ExceptionCode, closing the type gap opened by the
// transitional sendNativeError. Rules, checked on the syntax tree:
//   - outside pkg/common, no conversion to ExceptionCode at all (codes come from the Exc* constants);
//   - inside pkg/common, no conversion of a numeric literal (the table and the decoder convert variables);
//   - anywhere, no numeric literal as ErrorCode in a composite literal, as the code argument of
//     sendNativeException, or as the value of a declaration typed ExceptionCode.
// Test files and *_gen.go files are not checked: tests use invalid codes on purpose.

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func isExceptionCodeName(e ast.Expr) bool {
	switch x := e.(type) {
	case *ast.Ident:
		return x.Name == "ExceptionCode"
	case *ast.SelectorExpr:
		return x.Sel.Name == "ExceptionCode"
	}
	return false
}

func isNumericLiteral(e ast.Expr) bool {
	switch x := e.(type) {
	case *ast.BasicLit:
		return x.Kind == token.INT || x.Kind == token.FLOAT || x.Kind == token.CHAR
	case *ast.ParenExpr:
		return isNumericLiteral(x.X)
	case *ast.UnaryExpr:
		return isNumericLiteral(x.X)
	case *ast.BinaryExpr:
		return isNumericLiteral(x.X) && isNumericLiteral(x.Y)
	}
	return false
}

// looseExceptionCodes returns one message per violation in file. inCommon tells whether the file
// belongs to package pkg/common.
func looseExceptionCodes(fset *token.FileSet, file *ast.File, inCommon bool) []string {
	var found []string
	report := func(n ast.Node, what string) {
		found = append(found, fmt.Sprintf("%s: %s", fset.Position(n.Pos()), what))
	}
	ast.Inspect(file, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.CallExpr:
			if isExceptionCodeName(x.Fun) && len(x.Args) == 1 {
				if !inCommon {
					report(x, "conversion to ExceptionCode outside pkg/common")
				} else if isNumericLiteral(x.Args[0]) {
					report(x, "conversion of a numeric literal to ExceptionCode")
				}
			}
			if id, ok := x.Fun.(*ast.Ident); ok && id.Name == "sendNativeException" && len(x.Args) >= 3 && isNumericLiteral(x.Args[2]) {
				report(x, "numeric literal as the sendNativeException code")
			}
		case *ast.KeyValueExpr:
			if k, ok := x.Key.(*ast.Ident); ok && k.Name == "ErrorCode" && isNumericLiteral(x.Value) {
				report(x, "numeric literal as ErrorCode")
			}
		case *ast.ValueSpec:
			if x.Type != nil && isExceptionCodeName(x.Type) {
				for _, v := range x.Values {
					if isNumericLiteral(v) {
						report(v, "numeric literal in a declaration typed ExceptionCode")
					}
				}
			}
		}
		return true
	})
	return found
}

func parseSample(t *testing.T, src string) (*token.FileSet, *ast.File) {
	t.Helper()
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "sample.go", src, 0)
	if err != nil {
		t.Fatalf("sample: %v", err)
	}
	return fset, f
}

// The guard detects each forbidden form and accepts the allowed ones (not circular: fixed samples).
func TestExceptionCodeGuard_DetectsLooseNumbers(t *testing.T) {
	const bad = `package crc
var a = common.ExceptionCode(404)
var b = common.ExceptionCode(code)
var c common.ExceptionCode = 500
var d = common.ErrorResponsePayload{ErrorCode: 409}
func f() { _ = sendNativeException(s, 1, 400, err) }
`
	fset, f := parseSample(t, bad)
	if got := looseExceptionCodes(fset, f, false); len(got) != 5 {
		t.Fatalf("outside pkg/common: %d violations, want 5:\n%s", len(got), strings.Join(got, "\n"))
	}

	const commonSrc = `package common
var a = ExceptionCode(404)
var b = ExceptionCode(i)
var c = ExceptionCode(Uint16FromBytes(data[0:2]))
`
	fset, f = parseSample(t, commonSrc)
	if got := looseExceptionCodes(fset, f, true); len(got) != 1 {
		t.Fatalf("inside pkg/common: %d violations, want 1 (only the literal):\n%s", len(got), strings.Join(got, "\n"))
	}

	const good = `package crc
var a = common.ErrorResponsePayload{ErrorCode: common.ExcRTIinternalError}
func f() { _ = sendNativeException(s, 1, common.ExcObjectInstanceNotKnown, err) }
var c common.ExceptionCode = common.ExcNameNotFound
`
	fset, f = parseSample(t, good)
	if got := looseExceptionCodes(fset, f, false); len(got) != 0 {
		t.Fatalf("allowed forms rejected:\n%s", strings.Join(got, "\n"))
	}
}

// No production file of the module turns a loose number into an ExceptionCode.
func TestExceptionCodeGuard_NoLooseNumbersInProduction(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "go.mod")); err != nil {
		t.Fatalf("module root: %v", err)
	}
	commonDir := filepath.Join(root, "pkg", "common")
	var found []string
	checked := 0
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			switch d.Name() {
			case ".git", "docs", "testdata", "node_modules":
				return filepath.SkipDir
			}
			return nil
		}
		name := d.Name()
		if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") || strings.HasSuffix(name, "_gen.go") {
			return nil
		}
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		checked++
		found = append(found, looseExceptionCodes(fset, f, filepath.Dir(path) == commonDir)...)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if checked == 0 {
		t.Fatal("no production file checked")
	}
	if len(found) > 0 {
		t.Fatalf("loose numbers turned into ExceptionCode (%d):\n%s", len(found), strings.Join(found, "\n"))
	}
}
