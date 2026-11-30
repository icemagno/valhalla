// Package scriptguard checks rules of the repository scripts. Rule from T0.1.4: every .bat or .cmd file
// is pure ASCII, because cmd.exe misparses multi-byte UTF-8 in batch files (with LF line endings it
// even looped in T0.1.2; see TECHNICAL-MEMORY.md, TM-006).
package scriptguard

import "testing"

// Every .bat and .cmd of the repository, versioned or not yet versioned (outside .gitignore), is
// pure ASCII.
func TestBatchFilesAreASCII(t *testing.T) {
	root := repoRoot(t)
	files := batchFiles(t, root)
	for _, rel := range files {
		data := readRepoFile(t, root, rel)
		if pos, bad := firstNonASCII(data); bad {
			t.Errorf("%s:%d:%d: byte 0x%02X outside ASCII (.bat/.cmd files must be pure ASCII)", rel, pos.Line, pos.Column, pos.Byte)
		}
	}
}

// The listing cannot be empty: a test that checks nothing would pass silently.
func TestBatchFilesAreASCII_FindsFiles(t *testing.T) {
	root := repoRoot(t)
	files := batchFiles(t, root)
	if len(files) == 0 {
		t.Fatal("no .bat/.cmd file found; the check would have no effect")
	}
	want := "scripts/test-all.bat"
	found := false
	for _, f := range files {
		if f == want {
			found = true
		}
	}
	if !found {
		t.Fatalf("%s is not in the listing %v", want, files)
	}
}

// The detector reports the exact position of the first byte outside ASCII and accepts ASCII with LF and CRLF.
func TestBatchFilesAreASCII_DetectsNonASCII(t *testing.T) {
	cases := []struct {
		name    string
		data    string
		bad     bool
		line    int
		column  int
		badByte byte
	}{
		{"ascii LF", "@echo off\nrem ok\n", false, 0, 0, 0},
		{"ascii CRLF", "@echo off\r\nrem ok\r\n", false, 0, 0, 0},
		{"empty", "", false, 0, 0, 0},
		{"accented comment", "@echo off\nrem quarantine \u00e9\n", true, 2, 16, 0xC3},
		{"BOM UTF-8", "\xEF\xBB\xBF@echo off\n", true, 1, 1, 0xEF},
		{"byte 0xFF isolado", "@echo off\r\nset A=1\r\necho \xFF\r\n", true, 3, 6, 0xFF},
		{"allowed ASCII control character", "rem a\tb\x1a\n", false, 0, 0, 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			pos, bad := firstNonASCII([]byte(c.data))
			if bad != c.bad {
				t.Fatalf("bad = %v, want %v", bad, c.bad)
			}
			if !bad {
				return
			}
			if pos.Line != c.line || pos.Column != c.column || pos.Byte != c.badByte {
				t.Fatalf("position = %d:%d byte 0x%02X, want %d:%d byte 0x%02X",
					pos.Line, pos.Column, pos.Byte, c.line, c.column, c.badByte)
			}
		})
	}
}

// The extension is recognized in any letter case.
func TestIsBatchFile(t *testing.T) {
	for name, want := range map[string]bool{
		"a.bat": true, "dir/B.BAT": true, "x.Cmd": true, "a.sh": false, "bat": false, "a.bat.txt": false,
	} {
		if got := isBatchFile(name); got != want {
			t.Errorf("isBatchFile(%q) = %v, want %v", name, got, want)
		}
	}
}

// Every .bat/.cmd of the working tree uses CRLF on every line break: with LF, cmd.exe may not find
// labels (TECHNICAL-MEMORY.md, TM-011 and TM-012).
func TestBatchFilesUseCRLF(t *testing.T) {
	root := repoRoot(t)
	for _, rel := range batchFiles(t, root) {
		if line, bad := firstBareLF(readRepoFile(t, root, rel)); bad {
			t.Errorf("%s:%d: LF line break without CR (.bat/.cmd files must use CRLF)", rel, line)
		}
	}
}

// .gitattributes guarantees CRLF in the working tree for every .bat/.cmd.
func TestBatchFilesHaveCRLFAttribute(t *testing.T) {
	root := repoRoot(t)
	files := batchFiles(t, root)
	attrs := gitEOLAttributes(t, root, files)
	for _, rel := range files {
		if got := attrs[rel]; got != "crlf" {
			t.Errorf("%s: eol attribute = %q, want \"crlf\" (.gitattributes)", rel, got)
		}
	}
}

func TestFirstBareLF(t *testing.T) {
	cases := []struct {
		name string
		data string
		bad  bool
		line int
	}{
		{"pure CRLF", "@echo off\r\nrem ok\r\n", false, 0},
		{"empty", "", false, 0},
		{"no final line break", "@echo off", false, 0},
		{"lone CR is not an LF break", "a\rb\r\n", false, 0},
		{"pure LF", "@echo off\nrem x\n", true, 1},
		{"misto", "@echo off\r\nset A=1\nrem x\r\n", true, 2},
		{"LF at the start", "\n@echo off\r\n", true, 1},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			line, bad := firstBareLF([]byte(c.data))
			if bad != c.bad || line != c.line {
				t.Fatalf("firstBareLF = (%d, %v), want (%d, %v)", line, bad, c.line, c.bad)
			}
		})
	}
}
