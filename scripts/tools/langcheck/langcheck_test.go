package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestIsPortuguese(t *testing.T) {
	for _, c := range []struct {
		text string
		want bool
	}{
		{"falha ao criar listener", true},
		{"esperava ErrX, obteve %v", true},
		{"Vazio", true},
		{"cliente nao deveria estar conectado", true},
		{"// Decisão I-2", true},
		{"preambulo nativo", true},
		{" * Projeto Valhalla - Run-Time Infrastructure", true},
		{"expected ErrX, got %v", false},
		{"failed to create the listener", false},
		{"github.com/icemagno/valhalla/pkg/common", false},
		{"DecodeMorton3D de-interleaves a 63-bit Morton code", false},
		{"Lead Developer: Carlos Magno Oliveira de Abreu", false},
		{"rem quarantine \\u00e9", false},
		{"handler", false},
		{"", false},
	} {
		if got := isPortuguese(c.text); got != c.want {
			t.Errorf("isPortuguese(%q) = %v, want %v", c.text, got, c.want)
		}
	}
}

// writeTree creates the files under a temporary root and returns it.
func writeTree(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for rel, content := range files {
		path := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func findingLines(fs []Finding) []string {
	var out []string
	for _, f := range fs {
		out = append(out, f.String())
	}
	return out
}

// Go files: comments and string literals are checked, with the line of each line of a multi-line literal;
// identifiers and import paths are not. Scripts: every line. Other extensions are not checked.
func TestCheck_FilesAndLines(t *testing.T) {
	root := writeTree(t, map[string]string{
		"a.go":   "package a\n\n// fine comment\nvar x = \"falha ao ler\"\n\n/* line one\nainda em portugues */\nvar y = `ok\nmensagem`\n",
		"b.sh":   "#!/usr/bin/env bash\necho \"done\"\n# envia o pacote\n",
		"c.bat":  "@echo off\r\nrem cabecalho\r\n",
		"d.md":   "falha em documento de gestao\n",
		"e.svg":  "<!-- comentario do logo -->\n",
		"f.html": "<p>mensagem</p>\n",
	})
	got := findingLines(mustCheck(t, root, nil))
	want := []string{
		"a.go:4: \"falha ao ler\"",
		"a.go:7: ainda em portugues */",
		"a.go:9: mensagem`",
		"b.sh:3: # envia o pacote",
		"c.bat:2: rem cabecalho",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("findings:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

func mustCheck(t *testing.T, root string, exceptions []Exception) []Finding {
	t.Helper()
	fs, err := Check(root, exceptions)
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	return fs
}

func TestCheck_SkipsDirectories(t *testing.T) {
	root := writeTree(t, map[string]string{
		".git/hooks/x.sh":       "# falha\n",
		"node_modules/m/x.go":   "package m // falha\n",
		"docs/x.go":             "package d // falha\n",
		"pkg/testdata/fix_x.go": "package f // falha\n",
		"pkg/ok.go":             "package p\n",
	})
	got := findingLines(mustCheck(t, root, nil))
	if len(got) != 1 || got[0] != "pkg/testdata/fix_x.go:1: // falha" {
		t.Fatalf("findings %v, want only the testdata file (testdata is checked; exceptions are explicit)", got)
	}
}

// An exception excuses only the lines of its file that contain its text (or the whole file, with an empty
// text); an exception that excuses nothing is reported, so the list cannot grow stale.
func TestCheck_Exceptions(t *testing.T) {
	root := writeTree(t, map[string]string{
		"k.go": "package k\n\n// Destino: Sprint 3\n// falha nova\n",
		"w.go": "package w // falha\n// mensagem\n",
	})
	got := findingLines(mustCheck(t, root, []Exception{
		{Path: "k.go", Contains: "Destino:", Reason: "old keyword"},
		{Path: "w.go", Reason: "whole file"},
		{Path: "gone.go", Reason: "stale"},
		{Path: "k.go", Contains: "nunca aparece", Reason: "stale text"},
	}))
	want := []string{
		"gone.go: stale exception (stale): it excuses nothing",
		"k.go: stale exception (stale text): it excuses nothing",
		"k.go:4: // falha nova",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("findings:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

func TestCheck_MissingRoot(t *testing.T) {
	if _, err := Check(filepath.Join(t.TempDir(), "missing"), nil); err == nil {
		t.Fatal("Check of a missing root returned no error")
	}
}

func TestRun_ExitCodes(t *testing.T) {
	clean := writeTree(t, map[string]string{"a.go": "package a // fine\n"})
	dirty := writeTree(t, map[string]string{"a.go": "package a // falha\n"})
	for _, c := range []struct {
		name string
		args []string
		code int
		out  string
	}{
		{"clean", []string{"-root", clean, "-no-exceptions"}, 0, "langcheck: no Portuguese found"},
		{"dirty", []string{"-root", dirty, "-no-exceptions"}, 1, "a.go:1: // falha"},
		{"missing root", []string{"-root", filepath.Join(clean, "missing")}, 2, ""},
		{"extra argument", []string{"x"}, 2, ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			if code := run(c.args, &stdout, &stderr); code != c.code {
				t.Fatalf("exit %d, want %d; stdout %q stderr %q", code, c.code, stdout.String(), stderr.String())
			}
			if !strings.Contains(stdout.String(), c.out) {
				t.Fatalf("stdout %q does not contain %q", stdout.String(), c.out)
			}
		})
	}
}

// The repository itself has no Portuguese in code, outside the recorded exceptions.
func TestRepositoryHasNoPortuguese(t *testing.T) {
	root, err := filepath.Abs("../../..")
	if err != nil {
		t.Fatal(err)
	}
	if fs := mustCheck(t, root, repoExceptions); len(fs) != 0 {
		t.Fatalf("Portuguese in code:\n%s", strings.Join(findingLines(fs), "\n"))
	}
}
