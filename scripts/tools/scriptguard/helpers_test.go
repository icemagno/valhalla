package scriptguard

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

const modulePath = "github.com/icemagno/valhalla"

// Position locates a byte in a file: line and column counted in bytes, from 1.
type Position struct {
	Line   int
	Column int
	Byte   byte
}

// firstNonASCII returns the position of the first byte >= 0x80. ASCII control characters are accepted.
func firstNonASCII(data []byte) (Position, bool) {
	line, col := 1, 0
	for _, b := range data {
		col++
		if b >= 0x80 {
			return Position{Line: line, Column: col, Byte: b}, true
		}
		if b == '\n' {
			line++
			col = 0
		}
	}
	return Position{}, false
}

func isBatchFile(name string) bool {
	ext := strings.ToLower(filepath.Ext(name))
	return ext == ".bat" || ext == ".cmd"
}

func repoRoot(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs(filepath.Join("..", "..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil {
		t.Fatalf("root go.mod: %v", err)
	}
	if !strings.Contains(string(data), "module "+modulePath) {
		t.Fatalf("%s is not the root of module %s", root, modulePath)
	}
	return root
}

// batchFiles lists, with relative paths and forward slashes, the versioned .bat/.cmd files and the not
// yet versioned ones that are not in .gitignore, in order.
func batchFiles(t *testing.T, root string) []string {
	t.Helper()
	cmd := exec.Command("git", "ls-files", "-z", "--cached", "--others", "--exclude-standard")
	cmd.Dir = root
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("git ls-files: %v\n%s", err, stderr.String())
	}
	seen := map[string]bool{}
	var files []string
	for _, f := range strings.Split(string(out), "\x00") {
		if f == "" || !isBatchFile(f) || seen[f] {
			continue
		}
		if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(f))); err != nil {
			continue // versioned but deleted in the working tree: nothing to check
		}
		seen[f] = true
		files = append(files, f)
	}
	sort.Strings(files)
	return files
}

func readRepoFile(t *testing.T, root, rel string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
	if err != nil {
		t.Fatalf("read %s: %v", rel, err)
	}
	return data
}

// firstBareLF returns the line (from 1) of the first LF not preceded by CR.
func firstBareLF(data []byte) (int, bool) {
	line := 1
	for i, b := range data {
		if b != '\n' {
			continue
		}
		if i == 0 || data[i-1] != '\r' {
			return line, true
		}
		line++
	}
	return 0, false
}

// gitEOLAttributes returns the eol attribute from .gitattributes for each file (empty when not set).
func gitEOLAttributes(t *testing.T, root string, files []string) map[string]string {
	t.Helper()
	attrs := map[string]string{}
	if len(files) == 0 {
		return attrs
	}
	cmd := exec.Command("git", append([]string{"check-attr", "-z", "eol", "--"}, files...)...)
	cmd.Dir = root
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("git check-attr: %v\n%s", err, stderr.String())
	}
	// -z format: <file> NUL <attribute> NUL <value> NUL, repeated.
	parts := strings.Split(string(out), "\x00")
	for i := 0; i+2 < len(parts); i += 3 {
		value := parts[i+2]
		if value == "unspecified" || value == "unset" {
			value = ""
		}
		attrs[parts[i]] = value
	}
	return attrs
}
