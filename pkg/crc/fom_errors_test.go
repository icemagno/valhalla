package crc

// Classification of the FDD errors when ingesting FOM modules (T0.4.0.3.1, TM-024).
// Clause: IEEE 1516.1-2010 4.1.4, 4.1.4.1, 4.5.5 b) and c), 4.9.5 d), e) and f).

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/icemagno/valhalla/pkg/common"
)

// withFOMDir points CanonicalFOMDir to dir until the end of the test. It must be called before starting
// any server, so that the restore happens after the server stops (t.Cleanup is LIFO).
func withFOMDir(t *testing.T, dir string) {
	t.Helper()
	prev := CanonicalFOMDir
	CanonicalFOMDir = dir
	t.Cleanup(func() { CanonicalFOMDir = prev })
}

func writeFOM(t *testing.T, dir, name, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

const (
	fomNotOMT    = `<?xml version="1.0"?><notAnObjectModel><objects/></notAnObjectModel>`
	fomMalformed = `<objectModel><objects><objectClass>`
	fomClassA    = `<objectModel><objects><objectClass><name>HLAobjectRoot</name><objectClass><name>A</name></objectClass></objectClass></objects></objectModel>`
)

func TestIngestFOM_ClassifiesFDDErrors(t *testing.T) {
	dir := t.TempDir()
	withFOMDir(t, dir)
	writeFOM(t, dir, "notomt.xml", fomNotOMT)
	writeFOM(t, dir, "malformed.xml", fomMalformed)
	writeFOM(t, dir, "a.xml", fomClassA)
	if err := os.Mkdir(filepath.Join(dir, "adir.xml"), 0o755); err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name    string
		modules []string
		want    error
	}{
		// 4.5.5 c) / 4.9.5 f): "Could not locate FOM module indicated by supplied designator."
		{"missing file", []string{"missing.xml"}, ErrFDDNotFound},
		{"designator that is a folder", []string{"adir.xml"}, ErrFDDNotFound},
		// 4.5.5 b) / 4.9.5 d): "Invalid FOM module." (4.1.4: an entity that is not a compliant FOM module).
		{"malformed XML (file)", []string{"malformed.xml"}, ErrFDDInvalid},
		{"malformed XML (inline)", []string{fomMalformed}, ErrFDDInvalid},
		{"well-formed XML that is not an OMT module", []string{"notomt.xml"}, ErrFDDInvalid},
		// The 4.1.4.1 conflict is not detected by the engine: quarantined test in
		// fom_conflict_pending_test.go (TM-024).
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			fed := NewFederationExecution(1, "IngestFDD")
			var err error
			for _, m := range c.modules {
				if err = IngestFOMIntoFederation(fed, m); err != nil {
					break
				}
			}
			if !errors.Is(err, c.want) {
				t.Fatalf("error %v, want %v", err, c.want)
			}
		})
	}

	fed := NewFederationExecution(1, "IngestOK")
	if err := IngestFOMIntoFederation(fed, "a.xml"); err != nil {
		t.Fatalf("valid module rejected: %v", err)
	}
	if err := IngestFOMIntoFederation(fed, fomClassA); err != nil {
		t.Fatalf("module that only repeats the current FDD rejected (4.9: \"may duplicate\"): %v", err)
	}
}

// OMT errors that point to a conflict with the current FDD become InconsistentFDD (4.1.4.1, 4.9.5 e);
// any other error of an already opened module is an invalid module (4.5.5 b, 4.9.5 d).
func TestFDDParseError_Classification(t *testing.T) {
	for _, conflict := range []error{
		common.ErrDuplicateClass, common.ErrDuplicateAttribute, common.ErrDuplicateInteraction,
		common.ErrDuplicateParameter, common.ErrInvalidParentClass,
	} {
		err := fddParseError(fmt.Errorf("failed to add object class 'A': %w", conflict))
		if !errors.Is(err, ErrFDDInconsistent) || !errors.Is(err, conflict) {
			t.Errorf("%v: got %v, want ErrFDDInconsistent wrapping the original error", conflict, err)
		}
	}
	for _, other := range []error{errors.New("failed to parse FOM XML: x"), common.ErrClassNotFound} {
		if err := fddParseError(other); !errors.Is(err, ErrFDDInvalid) || errors.Is(err, ErrFDDInconsistent) {
			t.Errorf("%v: got %v, want only ErrFDDInvalid", other, err)
		}
	}
}

// The designator that was not located is still recognizable as os.ErrNotExist by callers that relied on it.
func TestIngestFOM_NotFoundKeepsErrNotExist(t *testing.T) {
	withFOMDir(t, t.TempDir())
	err := IngestFOMIntoFederation(NewFederationExecution(1, "X"), "missing.xml")
	if !errors.Is(err, ErrFDDNotFound) || !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("error %v: want ErrFDDNotFound and os.ErrNotExist", err)
	}
}

func TestExceptionFor_FDDSentinels(t *testing.T) {
	cases := []struct {
		err  error
		want common.ExceptionCode
	}{
		{ErrFDDNotFound, common.ExcCouldNotOpenFDD},
		{ErrFDDInvalid, common.ExcErrorReadingFDD},
		{ErrFDDInconsistent, common.ExcInconsistentFDD},
	}
	for _, c := range cases {
		for _, declared := range [][]common.ExceptionCode{throwsCreateFederationExecution, throwsJoinFederationExecution} {
			if got := exceptionFor(c.err, declared...); got != c.want {
				t.Errorf("exceptionFor(%v) = %s, want %s", c.err, got.Name(), c.want.Name())
			}
		}
		if got := exceptionFor(c.err, throwsDestroyFederationExecution...); got != common.ExcRTIinternalError {
			t.Errorf("4.6 declares no FDD exception; exceptionFor(%v) = %s", c.err, got.Name())
		}
	}
}

// Clause: IEEE 1516.1-2010 4.5.5 b), end to end against the real CRC.
func TestVAL4Exceptions_CreateFederationExecution_FDD(t *testing.T) {
	dir := t.TempDir()
	withFOMDir(t, dir)
	writeFOM(t, dir, "notomt.xml", fomNotOMT)
	writeFOM(t, dir, "a.xml", fomClassA)
	c := dialVAL4Test(t, newVAL4TestServer(t))
	c.expectException("4.5.5 b) well-formed XML that is not an OMT module", NativeMsgCreateFederation, common.FlagNativeSSZ,
		mustMarshal(t, common.FederationExecutionPayload{FederationName: "FDDNotOMT", FOMModules: []string{"notomt.xml"}}),
		common.ExcErrorReadingFDD)
	c.expectType("4.5 valid module", NativeMsgCreateFederation,
		mustMarshal(t, common.FederationExecutionPayload{FederationName: "FDDOK", FOMModules: []string{"a.xml"}}), NativeMsgSuccessOK)
}
