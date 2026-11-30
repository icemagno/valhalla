package scriptguard

// The gofmt check runs in both test-all scripts, and every Go file keeps LF line endings
// (T0.4.0.9, TM-033).

import (
	"bytes"
	"os/exec"
	"strings"
	"testing"
)

const gofmtStep = "go run ./scripts/tools/gofmtcheck"

// Both test-all scripts run the gofmt check before the tests; the .bat stops when it fails.
func TestTestAllRunsGofmtCheck(t *testing.T) {
	root := repoRoot(t)
	for _, name := range []string{"scripts/test-all.sh", "scripts/test-all.bat"} {
		lines := strings.Split(strings.ReplaceAll(string(readRepoFile(t, root, name)), "\r\n", "\n"), "\n")
		// The command line itself, not the echo that announces the step.
		step, tests := -1, -1
		for i, l := range lines {
			l = strings.TrimSpace(l)
			if step < 0 && l == gofmtStep {
				step = i
			}
			if tests < 0 && strings.HasPrefix(l, "go test ") {
				tests = i
			}
		}
		if step < 0 {
			t.Errorf("%s does not run %q", name, gofmtStep)
			continue
		}
		if tests < 0 || step > tests {
			t.Errorf("%s runs the gofmt check after go test (or has no go test)", name)
		}
		if strings.HasSuffix(name, ".bat") {
			if step+1 >= len(lines) || strings.TrimSpace(lines[step+1]) != "if errorlevel 1 goto :fail" {
				t.Errorf("%s does not stop with goto :fail right after the gofmt check", name)
			}
		}
	}
}

// Every tracked Go file gets eol=lf from .gitattributes, whatever core.autocrlf says.
func TestGoFilesHaveLFAttribute(t *testing.T) {
	root := repoRoot(t)
	cmd := exec.Command("git", "ls-files", "-z", "--", "*.go")
	cmd.Dir = root
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("git ls-files: %v\n%s", err, stderr.String())
	}
	var files []string
	for _, f := range strings.Split(string(out), "\x00") {
		if f != "" {
			files = append(files, f)
		}
	}
	if len(files) == 0 {
		t.Fatal("no tracked Go file found")
	}
	attrs := gitEOLAttributes(t, root, files)
	for _, f := range files {
		if got := attrs[f]; got != "lf" {
			t.Errorf("%s: eol attribute = %q, want \"lf\" (.gitattributes)", f, got)
		}
	}
}
