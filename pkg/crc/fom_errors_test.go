package crc

// Classificação dos erros de FDD na ingestão de módulos FOM (T0.4.0.3.1, TM-024).
// Cláusula: IEEE 1516.1-2010 4.1.4, 4.1.4.1, 4.5.5 b) e c), 4.9.5 d), e) e f).

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/icemagno/valhalla/pkg/common"
)

// withFOMDir aponta CanonicalFOMDir para dir até o fim do teste. Deve ser chamada antes de iniciar
// qualquer servidor, para que a restauração aconteça depois de o servidor parar (t.Cleanup é LIFO).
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
		{"arquivo inexistente", []string{"nao-existe.xml"}, ErrFDDNotFound},
		{"designador que é pasta", []string{"adir.xml"}, ErrFDDNotFound},
		// 4.5.5 b) / 4.9.5 d): "Invalid FOM module." (4.1.4: entidade que não é módulo FOM compatível).
		{"XML malformado (arquivo)", []string{"malformed.xml"}, ErrFDDInvalid},
		{"XML malformado (inline)", []string{fomMalformed}, ErrFDDInvalid},
		{"XML bem formado que não é módulo OMT", []string{"notomt.xml"}, ErrFDDInvalid},
		// O conflito da 4.1.4.1 não é detectado pelo motor: teste em quarentena em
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
				t.Fatalf("erro %v, esperado %v", err, c.want)
			}
		})
	}

	fed := NewFederationExecution(1, "IngestOK")
	if err := IngestFOMIntoFederation(fed, "a.xml"); err != nil {
		t.Fatalf("módulo válido rejeitado: %v", err)
	}
	if err := IngestFOMIntoFederation(fed, fomClassA); err != nil {
		t.Fatalf("módulo que só repete o FDD atual rejeitado (4.9: \"may duplicate\"): %v", err)
	}
}

// Os erros do OMT que indicam conflito com o FDD atual viram InconsistentFDD (4.1.4.1, 4.9.5 e);
// qualquer outro erro de um módulo já aberto é módulo inválido (4.5.5 b, 4.9.5 d).
func TestFDDParseError_Classification(t *testing.T) {
	for _, conflict := range []error{
		common.ErrDuplicateClass, common.ErrDuplicateAttribute, common.ErrDuplicateInteraction,
		common.ErrDuplicateParameter, common.ErrInvalidParentClass,
	} {
		err := fddParseError(fmt.Errorf("failed to add object class 'A': %w", conflict))
		if !errors.Is(err, ErrFDDInconsistent) || !errors.Is(err, conflict) {
			t.Errorf("%v: obtido %v, esperado ErrFDDInconsistent envolvendo o erro original", conflict, err)
		}
	}
	for _, other := range []error{errors.New("failed to parse FOM XML: x"), common.ErrClassNotFound} {
		if err := fddParseError(other); !errors.Is(err, ErrFDDInvalid) || errors.Is(err, ErrFDDInconsistent) {
			t.Errorf("%v: obtido %v, esperado só ErrFDDInvalid", other, err)
		}
	}
}

// O designador não localizado continua reconhecível como os.ErrNotExist por quem já dependia disso.
func TestIngestFOM_NotFoundKeepsErrNotExist(t *testing.T) {
	withFOMDir(t, t.TempDir())
	err := IngestFOMIntoFederation(NewFederationExecution(1, "X"), "nao-existe.xml")
	if !errors.Is(err, ErrFDDNotFound) || !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("erro %v: esperado ErrFDDNotFound e os.ErrNotExist", err)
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
				t.Errorf("exceptionFor(%v) = %s, esperado %s", c.err, got.Name(), c.want.Name())
			}
		}
		if got := exceptionFor(c.err, throwsDestroyFederationExecution...); got != common.ExcRTIinternalError {
			t.Errorf("4.6 não declara exceções de FDD; exceptionFor(%v) = %s", c.err, got.Name())
		}
	}
}

// Cláusula: IEEE 1516.1-2010 4.5.5 b), de ponta a ponta contra o CRC real.
func TestVAL4Exceptions_CreateFederationExecution_FDD(t *testing.T) {
	dir := t.TempDir()
	withFOMDir(t, dir)
	writeFOM(t, dir, "notomt.xml", fomNotOMT)
	writeFOM(t, dir, "a.xml", fomClassA)
	c := dialVAL4Test(t, newVAL4TestServer(t))
	c.expectException("4.5.5 b) XML bem formado que não é módulo OMT", NativeMsgCreateFederation, common.FlagNativeSSZ,
		mustMarshal(t, common.FederationExecutionPayload{FederationName: "FDDNotOMT", FOMModules: []string{"notomt.xml"}}),
		common.ExcErrorReadingFDD)
	c.expectType("4.5 módulo válido", NativeMsgCreateFederation,
		mustMarshal(t, common.FederationExecutionPayload{FederationName: "FDDOK", FOMModules: []string{"a.xml"}}), NativeMsgSuccessOK)
}
