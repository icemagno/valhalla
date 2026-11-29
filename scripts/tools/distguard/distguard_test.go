// Package distguard garante que as ferramentas internas de scripts/tools nunca façam parte do produto
// (decisão Q1 da Sprint 0): nenhum pacote do produto as importa, os scripts de build não as compilam e
// nenhum binário delas pode ser versionado.
package distguard

import (
	"bufio"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const modulePath = "github.com/icemagno/valhalla"

func repoRoot(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs(filepath.Join("..", "..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil {
		t.Fatalf("go.mod da raiz: %v", err)
	}
	if !strings.Contains(string(data), "module "+modulePath) {
		t.Fatalf("%s não é a raiz do módulo %s", root, modulePath)
	}
	return root
}

func goList(t *testing.T, root string, args ...string) []string {
	t.Helper()
	cmd := exec.Command("go", append([]string{"list"}, args...)...)
	cmd.Dir = root
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go list %v: %v\n%s", args, err, out)
	}
	var lines []string
	sc := bufio.NewScanner(strings.NewReader(string(out)))
	for sc.Scan() {
		if l := strings.TrimSpace(sc.Text()); l != "" {
			lines = append(lines, l)
		}
	}
	return lines
}

func assertNoTools(t *testing.T, deps []string) {
	t.Helper()
	if len(deps) == 0 {
		t.Fatal("go list não retornou dependências")
	}
	for _, d := range deps {
		if strings.HasPrefix(d, modulePath+"/scripts") {
			t.Errorf("dependência proibida do produto: %s", d)
		}
	}
}

// O binário distribuído do CRC não contém nenhum pacote de scripts/.
func TestCRCBinaryDoesNotContainTools(t *testing.T) {
	root := repoRoot(t)
	assertNoTools(t, goList(t, root, "-deps", "./cmd/valhalla-crc"))
}

// Nenhum pacote do produto (cmd/ e pkg/), nem os testes deles, importa scripts/.
func TestProductPackagesDoNotImportTools(t *testing.T) {
	root := repoRoot(t)
	assertNoTools(t, goList(t, root, "-deps", "-test", "./cmd/...", "./pkg/..."))
}

// Os scripts de build compilam só pacotes de cmd/ e não mencionam scripts/tools.
func TestBuildScriptsDoNotBuildTools(t *testing.T) {
	root := repoRoot(t)
	for _, name := range []string{"build-crc.sh", "build-crc.bat"} {
		data, err := os.ReadFile(filepath.Join(root, "scripts", name))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		text := string(data)
		if strings.Contains(text, "scripts/tools") || strings.Contains(text, `scripts\tools`) {
			t.Errorf("%s menciona scripts/tools", name)
		}
		builds := 0
		for i, line := range strings.Split(text, "\n") {
			if !strings.Contains(line, "go build") {
				continue
			}
			builds++
			var targets []string
			for _, f := range strings.Fields(line) {
				f = strings.Trim(f, `"`)
				if strings.HasPrefix(f, "./") || strings.HasPrefix(f, `.\`) {
					targets = append(targets, f)
				}
			}
			if len(targets) == 0 {
				t.Errorf("%s:%d: go build sem pacote explícito: %s", name, i+1, line)
			}
			for _, tg := range targets {
				if !strings.HasPrefix(filepath.ToSlash(tg), "./cmd/") {
					t.Errorf("%s:%d: go build de pacote fora de cmd/: %s", name, i+1, tg)
				}
			}
		}
		if builds == 0 {
			t.Errorf("%s: nenhum go build encontrado; a verificação não teria efeito", name)
		}
	}
}

// Os invólucros executam as ferramentas com go run (sem gerar binário) e o .gitignore impede versionar
// qualquer binário dentro de scripts/tools, sem esconder o código-fonte nem as fixtures.
func TestToolsAreNotBuiltIntoRepo(t *testing.T) {
	root := repoRoot(t)
	toolsDir := filepath.Join(root, "scripts", "tools")
	entries, err := os.ReadDir(toolsDir)
	if err != nil {
		t.Fatal(err)
	}
	var tools []string
	for _, e := range entries {
		if e.IsDir() {
			if _, err := os.Stat(filepath.Join(toolsDir, e.Name(), "main.go")); err == nil {
				tools = append(tools, e.Name())
			}
		}
	}
	if len(tools) == 0 {
		t.Fatal("nenhuma ferramenta com main.go encontrada em scripts/tools")
	}

	gitIgnored := func(rel string) bool {
		cmd := exec.Command("git", "check-ignore", "-q", "--no-index", rel)
		cmd.Dir = root
		err := cmd.Run()
		if err == nil {
			return true
		}
		if ee, ok := err.(*exec.ExitError); ok && ee.ExitCode() == 1 {
			return false
		}
		t.Fatalf("git check-ignore %s: %v", rel, err)
		return false
	}
	for _, tool := range tools {
		for _, bin := range []string{tool, tool + ".exe"} {
			rel := "scripts/tools/" + tool + "/" + bin
			if !gitIgnored(rel) {
				t.Errorf("binário %s não é ignorado pelo .gitignore", rel)
			}
		}
		for _, src := range []string{"main.go", "testdata/x/go.mod", "testdata/x/a_test.go"} {
			rel := "scripts/tools/" + tool + "/" + src
			if gitIgnored(rel) {
				t.Errorf("fonte %s está sendo ignorado pelo .gitignore", rel)
			}
		}
	}

	wrappers, err := filepath.Glob(filepath.Join(root, "scripts", "*"))
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range wrappers {
		if !strings.HasSuffix(w, ".sh") && !strings.HasSuffix(w, ".bat") {
			continue
		}
		data, err := os.ReadFile(w)
		if err != nil {
			t.Fatal(err)
		}
		text := filepath.ToSlash(string(data))
		if !strings.Contains(text, "scripts/tools/") {
			continue
		}
		if !strings.Contains(text, "go run ") {
			t.Errorf("%s chama scripts/tools sem go run", filepath.Base(w))
		}
		if strings.Contains(text, "go build") || strings.Contains(text, "go install") {
			t.Errorf("%s compila ou instala uma ferramenta", filepath.Base(w))
		}
	}
}
