package scriptguard

// The check of Portuguese in code runs in both test-all scripts (T0.4.0.10.6).

import (
	"strings"
	"testing"
)

const langcheckStep = "go run ./scripts/tools/langcheck"

// Both test-all scripts run the language check before the tests; the .bat stops when it fails.
func TestTestAllRunsLangCheck(t *testing.T) {
	root := repoRoot(t)
	for _, name := range []string{"scripts/test-all.sh", "scripts/test-all.bat"} {
		lines := strings.Split(strings.ReplaceAll(string(readRepoFile(t, root, name)), "\r\n", "\n"), "\n")
		// The command line itself, not the echo that announces the step.
		step, tests := -1, -1
		for i, l := range lines {
			l = strings.TrimSpace(l)
			if step < 0 && l == langcheckStep {
				step = i
			}
			if tests < 0 && strings.HasPrefix(l, "go test ") {
				tests = i
			}
		}
		if step < 0 {
			t.Errorf("%s does not run %q", name, langcheckStep)
			continue
		}
		if tests < 0 || step > tests {
			t.Errorf("%s runs the language check after go test (or has no go test)", name)
		}
		if strings.HasSuffix(name, ".bat") {
			if step+1 >= len(lines) || strings.TrimSpace(lines[step+1]) != "if errorlevel 1 goto :fail" {
				t.Errorf("%s does not stop with goto :fail right after the language check", name)
			}
		}
	}
}
