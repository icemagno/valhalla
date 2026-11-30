package main

// Tests of the gofmt check used by scripts/test-all (T0.4.0.9, TM-033). Fixtures are written to a
// temporary directory so that the repository .gitattributes cannot normalize their line endings.

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

const (
	formattedSrc   = "package p\n\nfunc F() int { return 1 }\n"
	unformattedSrc = "package p\n\nfunc F()  int {\nreturn 1\n}\n"
)

func writeFile(t *testing.T, root, rel, content string) {
	t.Helper()
	path := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestCheck_ReportsUnformattedAndCRLF(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "a/ok.go", formattedSrc)
	writeFile(t, root, "a/ok_test.go", formattedSrc)
	writeFile(t, root, "b/bad.go", unformattedSrc)
	writeFile(t, root, "c/crlf.go", strings.ReplaceAll(formattedSrc, "\n", "\r\n"))
	writeFile(t, root, "d/broken.go", "package p\nfunc {")
	// Skipped directories: fixtures under testdata/, the docs and the git metadata.
	writeFile(t, root, "e/testdata/fixture.go", unformattedSrc)
	writeFile(t, root, "docs/x.go", unformattedSrc)
	writeFile(t, root, ".git/y.go", unformattedSrc)
	writeFile(t, root, "f/notgo.txt", unformattedSrc)

	got, err := Check(root)
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	want := []Finding{
		{Path: "b/bad.go", Reason: ReasonNotFormatted},
		{Path: "c/crlf.go", Reason: ReasonCRLF},
		{Path: "d/broken.go", Reason: ReasonSyntaxError},
	}
	if len(got) == len(want) {
		for i := range got {
			got[i].Detail = "" // the syntax error text comes from go/format
		}
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("findings = %+v, want %+v", got, want)
	}
}

func TestCheck_CleanTree(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "a/ok.go", formattedSrc)
	got, err := Check(root)
	if err != nil || len(got) != 0 {
		t.Fatalf("Check = (%v, %v), want no findings", got, err)
	}
}

func TestCheck_MissingRoot(t *testing.T) {
	if _, err := Check(filepath.Join(t.TempDir(), "missing")); err == nil {
		t.Fatal("missing root accepted")
	}
}

// Exit codes: 0 clean, 1 findings, 2 operation error; findings are listed one per line.
func TestRun_ExitCodes(t *testing.T) {
	clean := t.TempDir()
	writeFile(t, clean, "ok.go", formattedSrc)
	var out, errOut bytes.Buffer
	if code := run([]string{"-root", clean}, &out, &errOut); code != 0 {
		t.Fatalf("clean tree: exit %d (stderr %q)", code, errOut.String())
	}

	dirty := t.TempDir()
	writeFile(t, dirty, "bad.go", unformattedSrc)
	out.Reset()
	errOut.Reset()
	if code := run([]string{"-root", dirty}, &out, &errOut); code != 1 {
		t.Fatalf("dirty tree: exit %d, want 1", code)
	}
	if !strings.Contains(out.String(), "bad.go") || !strings.Contains(out.String(), ReasonNotFormatted) {
		t.Fatalf("dirty tree output %q does not list bad.go", out.String())
	}

	if code := run([]string{"-root", filepath.Join(dirty, "missing")}, &out, &errOut); code != 2 {
		t.Fatalf("missing root: exit %d, want 2", code)
	}
	if code := run([]string{"-unknown"}, &out, &errOut); code != 2 {
		t.Fatalf("unknown flag: exit %d, want 2", code)
	}
	if code := run([]string{"extra"}, &out, &errOut); code != 2 {
		t.Fatalf("extra argument: exit %d, want 2", code)
	}
}

// The repository itself passes the check (the T0.4.0.9 formatting commit is in place).
func TestRepositoryIsFormatted(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", "..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "go.mod")); err != nil {
		t.Fatalf("module root: %v", err)
	}
	got, err := Check(root)
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("repository has %d unformatted Go files: %+v", len(got), got)
	}
}
