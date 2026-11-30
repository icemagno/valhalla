package common

// VAL4 exception code table (T0.4.0.1). The reference list is read from the names of the official
// files, independently of the generator (scripts/tools/exccodes), so that the test is not circular.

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
		t.Fatalf("official exceptions folder: %v", err)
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

// IEEE 1516.1-2010 (exceptions of the official Java API, package hla.rti1516e.exceptions): one-to-one
// correspondence between the official exceptions and the table; no exception without a code and no
// code without an exception.
func TestExceptionCodes_OneToOneWithOfficialAPI(t *testing.T) {
	official := officialExceptionNames(t)
	if len(official) != 110 {
		t.Fatalf("official folder with %d exceptions, want 110", len(official))
	}
	var table []string
	seen := map[ExceptionCode]bool{}
	for _, c := range Exceptions2010() {
		if seen[c] {
			t.Fatalf("code %d repeated in the table", c)
		}
		seen[c] = true
		table = append(table, c.Name())
	}
	sort.Strings(table)
	if strings.Join(table, ",") != strings.Join(official, ",") {
		t.Fatalf("table and official exceptions diverge\ntable:    %v\nofficial: %v", table, official)
	}
}

// I-1: every 1516-2010 code is in the range 1 to 999, contiguous from 1 to 110 in alphabetical order;
// 0 is "no exception"; the range from 1001 on belongs to 1516-2025.
func TestExceptionCodes_2010Range(t *testing.T) {
	codes := Exceptions2010()
	if len(codes) != 110 {
		t.Fatalf("%d codes, want 110", len(codes))
	}
	if Exception2010First != 1 || Exception2010Last != 999 || Exception2025First != 1001 || ExceptionNone != 0 {
		t.Fatalf("ranges changed: 2010 [%d, %d], 2025 from %d, none = %d",
			Exception2010First, Exception2010Last, Exception2025First, ExceptionNone)
	}
	prev := ""
	for i, c := range codes {
		if c < Exception2010First || c > Exception2010Last {
			t.Errorf("code %d (%s) outside the 1516-2010 range", c, c.Name())
		}
		if int(c) != i+1 {
			t.Errorf("code %d at position %d; want contiguous from 1", c, i)
		}
		if prev != "" && c.Name() <= prev {
			t.Errorf("alphabetical order broken: %q after %q", c.Name(), prev)
		}
		prev = c.Name()
	}
}

func TestExceptionCode_NameAndLookup(t *testing.T) {
	for _, c := range Exceptions2010() {
		if !c.IsValid() {
			t.Errorf("table code %d invalid", c)
		}
		got, ok := ExceptionCodeByName(c.Name())
		if !ok || got != c {
			t.Errorf("ExceptionCodeByName(%q) = (%d, %v), want (%d, true)", c.Name(), got, ok, c)
		}
	}
	for _, c := range []ExceptionCode{ExceptionNone, 111, 999, 1000, Exception2025First, 0xFFFF} {
		if c.IsValid() || c.Name() != "" {
			t.Errorf("code %d outside the table accepted (name %q)", c, c.Name())
		}
	}
	for _, name := range []string{"", "rtiinternalerror", "RTIInternalError", "Exception", "NotAnException"} {
		if c, ok := ExceptionCodeByName(name); ok {
			t.Errorf("ExceptionCodeByName(%q) accepted with code %d", name, c)
		}
	}
	if c, ok := ExceptionCodeByName("RTIinternalError"); !ok || c != ExcRTIinternalError {
		t.Errorf("RTIinternalError: (%d, %v)", c, ok)
	}
}
