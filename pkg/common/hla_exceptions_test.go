package common

// Tabela de códigos de exceção do VAL4 (T0.4.0.1). A lista de referência é lida dos nomes dos arquivos
// oficiais, de forma independente do gerador (scripts/tools/exccodes), para que o teste não seja circular.

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

const officialExceptionsDir = "../../docs/1516.1-2010_downloads/IEEE1516-2010_Java_API/java/src/hla/rti1516e/exceptions"

func officialExceptionNames(t *testing.T) []string {
	t.Helper()
	entries, err := os.ReadDir(filepath.FromSlash(officialExceptionsDir))
	if err != nil {
		t.Fatalf("pasta oficial de exceções: %v", err)
	}
	var names []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".java") {
			names = append(names, strings.TrimSuffix(e.Name(), ".java"))
		}
	}
	sort.Strings(names)
	return names
}

// IEEE 1516.1-2010 (exceções da API Java oficial, pacote hla.rti1516e.exceptions): correspondência um
// para um entre as exceções oficiais e a tabela; nenhuma exceção sem código e nenhum código sem exceção.
func TestExceptionCodes_OneToOneWithOfficialAPI(t *testing.T) {
	official := officialExceptionNames(t)
	if len(official) != 110 {
		t.Fatalf("pasta oficial com %d exceções, esperado 110", len(official))
	}
	var table []string
	seen := map[ExceptionCode]bool{}
	for _, c := range Exceptions2010() {
		if seen[c] {
			t.Fatalf("código %d repetido na tabela", c)
		}
		seen[c] = true
		table = append(table, c.Name())
	}
	sort.Strings(table)
	if strings.Join(table, ",") != strings.Join(official, ",") {
		t.Fatalf("tabela e exceções oficiais divergem\ntabela:  %v\noficial: %v", table, official)
	}
}

// I-1: todo código da 1516-2010 está na faixa 1 a 999, contínuo de 1 a 110 em ordem alfabética;
// 0 é "sem exceção"; a faixa a partir de 1001 é da 1516-2025.
func TestExceptionCodes_2010Range(t *testing.T) {
	codes := Exceptions2010()
	if len(codes) != 110 {
		t.Fatalf("%d códigos, esperado 110", len(codes))
	}
	if Exception2010First != 1 || Exception2010Last != 999 || Exception2025First != 1001 || ExceptionNone != 0 {
		t.Fatalf("faixas alteradas: 2010 [%d, %d], 2025 a partir de %d, nenhum = %d",
			Exception2010First, Exception2010Last, Exception2025First, ExceptionNone)
	}
	prev := ""
	for i, c := range codes {
		if c < Exception2010First || c > Exception2010Last {
			t.Errorf("código %d (%s) fora da faixa da 1516-2010", c, c.Name())
		}
		if int(c) != i+1 {
			t.Errorf("código %d na posição %d; esperado contínuo a partir de 1", c, i)
		}
		if prev != "" && c.Name() <= prev {
			t.Errorf("ordem alfabética quebrada: %q depois de %q", c.Name(), prev)
		}
		prev = c.Name()
	}
}

func TestExceptionCode_NameAndLookup(t *testing.T) {
	for _, c := range Exceptions2010() {
		if !c.IsValid() {
			t.Errorf("código %d da tabela inválido", c)
		}
		got, ok := ExceptionCodeByName(c.Name())
		if !ok || got != c {
			t.Errorf("ExceptionCodeByName(%q) = (%d, %v), esperado (%d, true)", c.Name(), got, ok, c)
		}
	}
	for _, c := range []ExceptionCode{ExceptionNone, 111, 999, 1000, Exception2025First, 0xFFFF} {
		if c.IsValid() || c.Name() != "" {
			t.Errorf("código %d fora da tabela aceito (nome %q)", c, c.Name())
		}
	}
	for _, name := range []string{"", "rtiinternalerror", "RTIInternalError", "Exception", "NotAnException"} {
		if c, ok := ExceptionCodeByName(name); ok {
			t.Errorf("ExceptionCodeByName(%q) aceito com código %d", name, c)
		}
	}
	if c, ok := ExceptionCodeByName("RTIinternalError"); !ok || c != ExcRTIinternalError {
		t.Errorf("RTIinternalError: (%d, %v)", c, ok)
	}
}
