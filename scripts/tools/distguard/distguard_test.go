// Package distguard garante que as ferramentas internas de scripts/tools nunca façam parte do produto
// (decisão Q1 da Sprint 0): nenhum pacote do produto as importa, os scripts de build não as compilam e
// nenhum binário delas pode ser versionado.
package distguard

import (
	"bufio"
	"fmt"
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
		text := strings.ReplaceAll(string(data), `\`, "/")
		if !strings.Contains(text, "scripts/tools/") {
			continue
		}
		if !strings.Contains(text, "go run ") {
			t.Errorf("%s chama scripts/tools sem go run", filepath.Base(w))
		}
		for _, v := range toolBuildViolations(text) {
			t.Errorf("%s: %s", filepath.Base(w), v)
		}
	}
}

// goFlagsWithValue are the go build and go install flags whose value may come as the next argument.
var goFlagsWithValue = map[string]bool{
	"-o": true, "-tags": true, "-ldflags": true, "-gcflags": true, "-asmflags": true, "-gccgoflags": true,
	"-p": true, "-mod": true, "-modfile": true, "-overlay": true, "-pkgdir": true, "-toolexec": true,
	"-buildmode": true, "-compiler": true, "-installsuffix": true, "-pgo": true, "-C": true,
	"-covermode": true, "-coverpkg": true,
}

// commandSegments splits a script line into the commands separated by &&, ||, ;, & and |, outside
// quotes. Backslashes are already normalized to forward slashes.
func commandSegments(line string) []string {
	var segments []string
	var cur strings.Builder
	quote := byte(0)
	for i := 0; i < len(line); i++ {
		c := line[i]
		switch {
		case quote != 0:
			if c == quote {
				quote = 0
			}
			cur.WriteByte(c)
		case c == '"' || c == '\'':
			quote = c
			cur.WriteByte(c)
		case c == '&' || c == '|' || c == ';':
			segments = append(segments, cur.String())
			cur.Reset()
			if i+1 < len(line) && line[i+1] == c && c != ';' {
				i++ // && and ||
			}
		default:
			cur.WriteByte(c)
		}
	}
	return append(segments, cur.String())
}

// commandFields splits a command into arguments; a quoted value is a single argument, without quotes.
func commandFields(segment string) []string {
	var fields []string
	var cur strings.Builder
	quote := byte(0)
	inField := false
	for i := 0; i < len(segment); i++ {
		c := segment[i]
		switch {
		case quote != 0:
			if c == quote {
				quote = 0
			} else {
				cur.WriteByte(c)
			}
		case c == '"' || c == '\'':
			quote = c
			inField = true
		case c == ' ' || c == '\t':
			if inField {
				fields = append(fields, cur.String())
				cur.Reset()
				inField = false
			}
		default:
			cur.WriteByte(c)
			inField = true
		}
	}
	if inField {
		fields = append(fields, cur.String())
	}
	return fields
}

// isNonCommand reports a command that is a comment or an echo.
func isNonCommand(fields []string) bool {
	if len(fields) == 0 {
		return true
	}
	first := strings.ToLower(fields[0])
	return first == "echo" || first == "@echo" || first == "rem" || strings.HasPrefix(first, "echo.") ||
		strings.HasPrefix(first, "#") || strings.HasPrefix(first, "::")
}

// isGoTool reports the go command in any letter case, with or without .exe (cmd.exe accepts both).
func isGoTool(field string) bool {
	f := strings.ToLower(field)
	return f == "go" || f == "go.exe"
}

// mentionsTools reports an argument that names scripts/tools in any letter case (Windows paths are
// case-insensitive).
func mentionsTools(arg string) bool {
	return strings.Contains(strings.ToLower(arg), "scripts/tools")
}

// toolBuildViolations lists the commands of a script that calls tools (scripts/tools) that could
// turn a tool into a binary (decision D7, TM-033). Each line is split into commands (&&, ||, ;, &, |)
// and each command is checked on its own; only commands that are comments or echo are skipped.
// The go command, build and install are matched in any letter case, and go.exe is accepted.
// A command is a violation when it:
//   - runs go install, with any argument (go install ./... would install the tools too);
//   - runs go build naming scripts/tools in any argument (backslashes are normalized);
//   - runs go build with -o, pointing anywhere (go build -o writes binaries, also for ./...);
//   - runs go build without a package pattern (it would build the current directory).
//
// A package pattern is an argument that starts with "." or contains "/" and is not the value of a
// flag; quoted values are single arguments. go build ./... without -o writes no binary. Known limit:
// commands assembled from variables (%GO% build, $GO build) are not detected by this text analysis.
func toolBuildViolations(text string) []string {
	var found []string
	for i, raw := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		line := strings.TrimSpace(strings.ReplaceAll(raw, `\`, "/"))
		for _, segment := range commandSegments(line) {
			fields := commandFields(segment)
			if isNonCommand(fields) {
				continue
			}
			for j := 0; j+1 < len(fields); j++ {
				sub := strings.ToLower(fields[j+1])
				if !isGoTool(fields[j]) || (sub != "build" && sub != "install") {
					continue
				}
				where := fmt.Sprintf("line %d: %q", i+1, strings.TrimSpace(segment))
				if sub == "install" {
					found = append(found, where+" runs go install")
					break
				}
				patterns := 0
				args := fields[j+2:]
				for k := 0; k < len(args); k++ {
					a := args[k]
					if mentionsTools(a) {
						found = append(found, where+" builds a tool")
					}
					if strings.HasPrefix(a, "-") {
						name, _, hasValue := strings.Cut(a, "=")
						if name == "-o" {
							found = append(found, where+" runs go build -o")
						}
						if !hasValue && goFlagsWithValue[name] && k+1 < len(args) {
							k++ // the next argument is the value of the flag
							if mentionsTools(args[k]) {
								found = append(found, where+" builds a tool")
							}
						}
						continue
					}
					if strings.HasPrefix(a, ".") || strings.Contains(a, "/") {
						patterns++
					}
				}
				if patterns == 0 {
					found = append(found, where+" runs go build without a package pattern")
				}
				break
			}
		}
	}
	return found
}

// toolBuildViolations detects every way a script that calls tools could build or install one, and
// accepts the product build (decision D7, TM-033).
func TestToolBuildViolations(t *testing.T) {
	bad := []string{
		"go build ./scripts/tools/...",
		"go build ./scripts/tools/gofmtcheck",
		`go build .\scripts\tools\gofmtcheck`,
		`go build .\scripts\tools\...`,
		`go build .\Scripts\Tools\gofmtcheck`,
		"go install ./scripts/tools/gofmtcheck",
		`go install .\scripts\tools\gofmtcheck`,
		"go install ./...",
		"go build -o bin/x ./cmd/valhalla-crc",
		`go build -o dist\bin\x.exe ./...`,
		"go build -o=out ./...",
		`go build -ldflags "-s -w" -o out ./cmd/x`,
		"go build",
		"cd x && go build -o y .",
		// Compound commands: each command is checked on its own.
		"echo ok && go build -o y .",
		"cd x & go install ./...",
		"go test ./... ; go build -o z ./cmd/x",
		"go vet ./... || go build ./scripts/tools/x",
		"go list ./... | go install ./...",
		// Flag values are not package patterns.
		"go build -tags foo",
		`go build -ldflags "-s -w"`,
		"go build -o out",
		"go build -C scripts/tools/gofmtcheck .",
		// Letter case and go.exe (cmd.exe accepts both).
		"GO BUILD -o x ./...",
		"go.exe build -o x ./...",
		"Go Install ./...",
	}
	for _, line := range bad {
		if got := toolBuildViolations("go run ./scripts/tools/gofmtcheck\n" + line + "\n"); len(got) == 0 {
			t.Errorf("not detected: %q", line)
		}
	}
	good := []string{
		"go build ./...",
		"go build -tags foo ./...",
		`go build -ldflags "-s -w" ./...`,
		"go run ./scripts/tools/gofmtcheck",
		"go test -race -count=1 -cover ./...",
		"echo [3/4] Running go build ./...",
		`echo "go build -o x"`,
		`echo "a && go build -o x"`,
		"rem go install ./...",
		":: go build -o x",
		"# go build ./scripts/tools/x",
		"@echo off",
		"go build ./... && echo done",
		"if errorlevel 1 goto :fail",
	}
	for _, line := range good {
		if got := toolBuildViolations(line + "\n"); len(got) != 0 {
			t.Errorf("false positive for %q: %v", line, got)
		}
	}
}
