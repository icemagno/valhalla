// Package scriptguard verifica regras dos scripts do repositório. Regra atual (T0.1.4): todo arquivo
// .bat ou .cmd é só ASCII, porque o cmd.exe interpreta mal UTF-8 multibyte em arquivos de lote (com
// final LF chegou a entrar em laço na T0.1.2; ver TECHNICAL-MEMORY.md, TM-006).
package scriptguard

import "testing"

// Todos os .bat e .cmd do repositório, versionados ou ainda não versionados (fora do .gitignore),
// são só ASCII.
func TestBatchFilesAreASCII(t *testing.T) {
	root := repoRoot(t)
	files := batchFiles(t, root)
	for _, rel := range files {
		data := readRepoFile(t, root, rel)
		if pos, bad := firstNonASCII(data); bad {
			t.Errorf("%s:%d:%d: byte 0x%02X fora do ASCII (arquivos .bat/.cmd devem ser só ASCII)", rel, pos.Line, pos.Column, pos.Byte)
		}
	}
}

// A listagem não pode vir vazia: um teste que não verifica nada passaria em silêncio.
func TestBatchFilesAreASCII_FindsFiles(t *testing.T) {
	root := repoRoot(t)
	files := batchFiles(t, root)
	if len(files) == 0 {
		t.Fatal("nenhum arquivo .bat/.cmd encontrado; a verificação não teria efeito")
	}
	want := "scripts/test-all.bat"
	found := false
	for _, f := range files {
		if f == want {
			found = true
		}
	}
	if !found {
		t.Fatalf("%s não está na listagem %v", want, files)
	}
}

// O detector reporta a posição exata do primeiro byte fora do ASCII e aceita ASCII com LF e CRLF.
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
		{"vazio", "", false, 0, 0, 0},
		{"comentário acentuado", "@echo off\nrem quarentena é\n", true, 2, 16, 0xC3},
		{"BOM UTF-8", "\xEF\xBB\xBF@echo off\n", true, 1, 1, 0xEF},
		{"byte 0xFF isolado", "@echo off\r\nset A=1\r\necho \xFF\r\n", true, 3, 6, 0xFF},
		{"caractere de controle ASCII permitido", "rem a\tb\x1a\n", false, 0, 0, 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			pos, bad := firstNonASCII([]byte(c.data))
			if bad != c.bad {
				t.Fatalf("bad = %v, esperado %v", bad, c.bad)
			}
			if !bad {
				return
			}
			if pos.Line != c.line || pos.Column != c.column || pos.Byte != c.badByte {
				t.Fatalf("posição = %d:%d byte 0x%02X, esperado %d:%d byte 0x%02X",
					pos.Line, pos.Column, pos.Byte, c.line, c.column, c.badByte)
			}
		})
	}
}

// A extensão é reconhecida sem diferenciar maiúsculas.
func TestIsBatchFile(t *testing.T) {
	for name, want := range map[string]bool{
		"a.bat": true, "dir/B.BAT": true, "x.Cmd": true, "a.sh": false, "bat": false, "a.bat.txt": false,
	} {
		if got := isBatchFile(name); got != want {
			t.Errorf("isBatchFile(%q) = %v, esperado %v", name, got, want)
		}
	}
}

// Todo .bat/.cmd da árvore de trabalho usa CRLF em todas as quebras de linha: com LF o cmd.exe pode
// não encontrar rótulos (TECHNICAL-MEMORY.md, TM-011 e TM-012).
func TestBatchFilesUseCRLF(t *testing.T) {
	root := repoRoot(t)
	for _, rel := range batchFiles(t, root) {
		if line, bad := firstBareLF(readRepoFile(t, root, rel)); bad {
			t.Errorf("%s:%d: quebra de linha LF sem CR (arquivos .bat/.cmd devem usar CRLF)", rel, line)
		}
	}
}

// O .gitattributes garante CRLF na árvore de trabalho para todo .bat/.cmd.
func TestBatchFilesHaveCRLFAttribute(t *testing.T) {
	root := repoRoot(t)
	files := batchFiles(t, root)
	attrs := gitEOLAttributes(t, root, files)
	for _, rel := range files {
		if got := attrs[rel]; got != "crlf" {
			t.Errorf("%s: atributo eol = %q, esperado \"crlf\" (.gitattributes)", rel, got)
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
		{"CRLF puro", "@echo off\r\nrem ok\r\n", false, 0},
		{"vazio", "", false, 0},
		{"sem quebra final", "@echo off", false, 0},
		{"CR isolado não é quebra LF", "a\rb\r\n", false, 0},
		{"LF puro", "@echo off\nrem x\n", true, 1},
		{"misto", "@echo off\r\nset A=1\nrem x\r\n", true, 2},
		{"LF no início", "\n@echo off\r\n", true, 1},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			line, bad := firstBareLF([]byte(c.data))
			if bad != c.bad || line != c.line {
				t.Fatalf("firstBareLF = (%d, %v), esperado (%d, %v)", line, bad, c.line, c.bad)
			}
		})
	}
}
