package crc

// Escolha da exceção da norma nas respostas de erro do VAL4 (T0.4.0, TM-020). As listas de exceções
// de cada serviço são comparadas com o throws da API Java oficial, lido do arquivo versionado, para que
// o teste não seja circular.

import (
	"encoding/xml"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/icemagno/valhalla/pkg/common"
	"github.com/icemagno/valhalla/pkg/crc/core"
)

const officialRTIambassador = "../../docs/1516.1-2010_downloads/IEEE1516-2010_Java_API/java/src/hla/rti1516e/RTIambassador.java"

// officialThrows devolve a união, entre as sobrecargas, das exceções declaradas no throws do método.
func officialThrows(t *testing.T, method string) []string {
	t.Helper()
	data, err := os.ReadFile(filepath.FromSlash(officialRTIambassador))
	if err != nil {
		t.Fatalf("RTIambassador.java oficial: %v", err)
	}
	re := regexp.MustCompile(`(?s)\b` + regexp.QuoteMeta(method) + `\s*\([^)]*\)\s*throws\s*([^;]*);`)
	matches := re.FindAllStringSubmatch(string(data), -1)
	if len(matches) == 0 {
		t.Fatalf("método %s sem throws no RTIambassador.java oficial", method)
	}
	set := map[string]bool{}
	for _, m := range matches {
		for _, name := range strings.Split(m[1], ",") {
			if name = strings.TrimSpace(name); name != "" {
				set[name] = true
			}
		}
	}
	var names []string
	for n := range set {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

func codeNames(codes []common.ExceptionCode) []string {
	var names []string
	for _, c := range codes {
		names = append(names, c.Name())
	}
	sort.Strings(names)
	return names
}

// As listas usadas pelo CRC são exatamente o throws oficial de cada serviço da cláusula 4.
func TestNativeThrows_MatchOfficialAPI(t *testing.T) {
	cases := []struct {
		clause, method string
		declared       []common.ExceptionCode
	}{
		{"4.5", "createFederationExecution", throwsCreateFederationExecution},
		{"4.6", "destroyFederationExecution", throwsDestroyFederationExecution},
		{"4.9", "joinFederationExecution", throwsJoinFederationExecution},
		{"4.11", "registerFederationSynchronizationPoint", throwsRegisterFederationSynchronizationPoint},
		{"4.14", "synchronizationPointAchieved", throwsSynchronizationPointAchieved},
		{"5.2", "publishObjectClassAttributes", throwsPublishObjectClassAttributes},
		{"5.3", "unpublishObjectClass", throwsUnpublishObjectClass},
		{"5.4", "publishInteractionClass", throwsPublishInteractionClass},
		{"5.5", "unpublishInteractionClass", throwsUnpublishInteractionClass},
		{"5.6", "subscribeObjectClassAttributes", throwsSubscribeObjectClassAttributes},
		{"5.7", "unsubscribeObjectClass", throwsUnsubscribeObjectClass},
		{"5.8", "subscribeInteractionClass", throwsSubscribeInteractionClass},
		{"5.9", "unsubscribeInteractionClass", throwsUnsubscribeInteractionClass},
		{"6.8", "registerObjectInstance", throwsRegisterObjectInstance},
		{"6.10", "updateAttributeValues", throwsUpdateAttributeValues},
		{"6.12", "sendInteraction", throwsSendInteraction},
		{"6.14", "deleteObjectInstance", throwsDeleteObjectInstance},
		{"7.2", "unconditionalAttributeOwnershipDivestiture", throwsUnconditionalAttributeOwnershipDivestiture},
		{"7.8", "attributeOwnershipAcquisition", throwsAttributeOwnershipAcquisition},
		{"7.17", "queryAttributeOwnership", throwsQueryAttributeOwnership},
		{"8.2", "enableTimeRegulation", throwsEnableTimeRegulation},
		{"8.4", "disableTimeRegulation", throwsDisableTimeRegulation},
		{"8.5", "enableTimeConstrained", throwsEnableTimeConstrained},
		{"8.7", "disableTimeConstrained", throwsDisableTimeConstrained},
		{"8.8", "timeAdvanceRequest", throwsTimeAdvanceRequest},
		{"8.10", "nextMessageRequest", throwsNextMessageRequest},
		{"8.12", "flushQueueRequest", throwsFlushQueueRequest},
		{"9.2", "createRegion", throwsCreateRegion},
		{"9.8", "subscribeObjectClassAttributesWithRegions", throwsSubscribeObjectClassAttributesWithRegions},
		{"10.6", "getObjectClassHandle", throwsGetObjectClassHandle},
		{"10.11", "getAttributeHandle", throwsGetAttributeHandle},
		{"10.15", "getInteractionClassHandle", throwsGetInteractionClassHandle},
		{"10.17", "getParameterHandle", throwsGetParameterHandle},
		{"10.25", "getDimensionHandle", throwsGetDimensionHandle},
		{"10.30", "setRangeBounds", throwsSetRangeBounds},
	}
	for _, c := range cases {
		t.Run(c.clause+"_"+c.method, func(t *testing.T) {
			want := officialThrows(t, c.method)
			got := codeNames(c.declared)
			if strings.Join(got, ",") != strings.Join(want, ",") {
				t.Fatalf("IEEE 1516.1-2010 %s %s:\nCRC:     %v\noficial: %v", c.clause, c.method, got, want)
			}
		})
	}
}

func TestExceptionFor_MapsEngineErrors(t *testing.T) {
	all := common.Exceptions2010()
	cases := []struct {
		name string
		err  error
		want common.ExceptionCode
	}{
		{"já existe (crc)", ErrFederationExecutionAlreadyExists, common.ExcFederationExecutionAlreadyExists},
		{"já existe (common)", common.ErrFederationExecutionAlreadyExists, common.ExcFederationExecutionAlreadyExists},
		{"não existe (crc)", ErrFederationExecutionDoesNotExist, common.ExcFederationExecutionDoesNotExist},
		{"não existe (common)", common.ErrFederationExecutionDoesNotExist, common.ExcFederationExecutionDoesNotExist},
		{"federados presentes (crc)", ErrFederatesCurrentlyJoined, common.ExcFederatesCurrentlyJoined},
		{"federados presentes (common)", common.ErrFederatesCurrentlyJoined, common.ExcFederatesCurrentlyJoined},
		{"nome em uso (crc)", ErrFederateNameAlreadyInUse, common.ExcFederateNameAlreadyInUse},
		{"nome em uso (common)", common.ErrFederateNameAlreadyInUse, common.ExcFederateNameAlreadyInUse},
		{"já membro", common.ErrFederateAlreadyExecutionMember, common.ExcFederateAlreadyExecutionMember},
		{"não membro", common.ErrFederateNotExecutionMember, common.ExcFederateNotExecutionMember},
		{"ponto não anunciado (crc)", ErrSyncPointNotFound, common.ExcSynchronizationPointLabelNotAnnounced},
		{"ponto não anunciado (common)", common.ErrSyncPointNotFound, common.ExcSynchronizationPointLabelNotAnnounced},
		{"envolvido em %w", fmt.Errorf("contexto: %w", ErrFederatesCurrentlyJoined), common.ExcFederatesCurrentlyJoined},
		{"classe de objeto (OMT)", common.ErrClassNotFound, common.ExcObjectClassNotDefined},
		{"classe de objeto (common)", common.ErrObjectClassNotDefined, common.ExcObjectClassNotDefined},
		{"atributo (OMT)", fmt.Errorf("%w: 'x' in class 1 hierarchy", common.ErrAttributeNotFound), common.ExcAttributeNotDefined},
		{"atributo (common)", common.ErrAttributeNotDefined, common.ExcAttributeNotDefined},
		{"classe de interação (OMT)", common.ErrInteractionNotFound, common.ExcInteractionClassNotDefined},
		{"classe de interação (common)", common.ErrInteractionClassNotDefined, common.ExcInteractionClassNotDefined},
		{"objeto desconhecido", common.ErrObjectInstanceNotKnown, common.ExcObjectInstanceNotKnown},
		{"sem privilégio de exclusão", common.ErrDeletePrivilegeNotHeld, common.ExcDeletePrivilegeNotHeld},
		{"nome de objeto em uso (crc)", ErrObjectInstanceNameNotUnique, common.ExcObjectInstanceNameInUse},
		{"nome de objeto em uso (common)", common.ErrObjectInstanceNameInUse, common.ExcObjectInstanceNameInUse},
		{"atributo de outro dono (core)", core.ErrNotAttributeOwner, common.ExcAttributeNotOwned},
		{"atributo de outro dono (common)", common.ErrAttributeNotOwned, common.ExcAttributeNotOwned},
		// "Não publicado" depende do serviço (local*); sem mapeamento local, não é exceção conhecida.
		{"não publicado sem serviço", core.ErrNotPublished, common.ExcRTIinternalError},
		{"raiz Merkle divergente", ErrMerkleRootMismatch, common.ExcRTIinternalError},
		{"atributo já possuído por outro", core.ErrAttributeAlreadyOwned, common.ExcRTIinternalError},
		{"federate missing from authoritative state", common.ErrFederateNotFound, common.ExcFederateNotExecutionMember},
		{"federate missing from authoritative state (crc)", ErrFederateNotFound, common.ExcFederateNotExecutionMember},
		{"regulation already enabled", common.ErrTimeRegulationAlreadyEnabled, common.ExcTimeRegulationAlreadyEnabled},
		{"regulation not enabled", common.ErrTimeRegulationNotEnabled, common.ExcTimeRegulationIsNotEnabled},
		{"constrained already enabled", common.ErrTimeConstrainedAlreadyEnabled, common.ExcTimeConstrainedAlreadyEnabled},
		{"constrained not enabled", common.ErrTimeConstrainedNotEnabled, common.ExcTimeConstrainedIsNotEnabled},
		{"invalid lookahead", common.ErrInvalidLookahead, common.ExcInvalidLookahead},
		{"invalid logical time", common.ErrInvalidLogicalTime, common.ExcInvalidLogicalTime},
		{"logical time already passed", common.ErrLogicalTimeAlreadyPassed, common.ExcLogicalTimeAlreadyPassed},
		{"time advance in progress", common.ErrTimeAdvanceAlreadyInProgress, common.ExcInTimeAdvancingState},
		{"in time advancing state", common.ErrInTimeAdvancingState, common.ExcInTimeAdvancingState},
		{"TSO queue full", core.ErrTSOQueueFull, common.ExcRTIinternalError},
		{"region not found", ErrRegionNotFound, common.ExcInvalidRegion},
		{"invalid range bounds", ErrInvalidRangeBounds, common.ExcInvalidRangeBound},
		{"FDD não localizado", fmt.Errorf("x: %w", ErrFDDNotFound), common.ExcCouldNotOpenFDD},
		{"FDD inválido", fmt.Errorf("x: %w", ErrFDDInvalid), common.ExcErrorReadingFDD},
		{"FDD inconsistente", fmt.Errorf("x: %w", ErrFDDInconsistent), common.ExcInconsistentFDD},
		// Fora da fronteira da ingestão (IngestFOMIntoFederation), erros de arquivo, de XML e do OMT não
		// são erros de FDD (TM-024).
		{"os.ErrNotExist cru", os.ErrNotExist, common.ExcRTIinternalError},
		{"fs.PathError cru", &fs.PathError{Op: "open", Path: "x", Err: fs.ErrPermission}, common.ExcRTIinternalError},
		{"xml.SyntaxError cru", &xml.SyntaxError{Msg: "unexpected EOF", Line: 1}, common.ExcRTIinternalError},
		{"xml.UnmarshalError cru", xml.UnmarshalError("x"), common.ExcRTIinternalError},
		{"OMT classe duplicada crua", common.ErrDuplicateClass, common.ExcRTIinternalError},
		{"OMT pai inválido cru", common.ErrInvalidParentClass, common.ExcRTIinternalError},
		{"erro desconhecido", errors.New("qualquer coisa"), common.ExcRTIinternalError},
		{"sem erro", nil, common.ExcRTIinternalError},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := exceptionFor(c.err, all...); got != c.want {
				t.Fatalf("exceptionFor(%v) = %s, esperado %s", c.err, got.Name(), c.want.Name())
			}
		})
	}
}

// Uma exceção fora do throws do serviço nunca chega ao federado: vira RTIinternalError.
func TestExceptionFor_OnlyDeclaredExceptions(t *testing.T) {
	if got := exceptionFor(ErrFederatesCurrentlyJoined, throwsJoinFederationExecution...); got != common.ExcRTIinternalError {
		t.Fatalf("FederatesCurrentlyJoined não é declarada pela 4.9; obtido %s", got.Name())
	}
	if got := exceptionFor(os.ErrNotExist, throwsDestroyFederationExecution...); got != common.ExcRTIinternalError {
		t.Fatalf("CouldNotOpenFDD não é declarada pela 4.6; obtido %s", got.Name())
	}
	if got := exceptionFor(ErrFederatesCurrentlyJoined, throwsDestroyFederationExecution...); got != common.ExcFederatesCurrentlyJoined {
		t.Fatalf("FederatesCurrentlyJoined é declarada pela 4.6; obtido %s", got.Name())
	}
	if got := exceptionFor(ErrFederatesCurrentlyJoined); got != common.ExcRTIinternalError {
		t.Fatalf("sem lista declarada; obtido %s", got.Name())
	}
}

// "Não publicado" (core.ErrNotPublished) vira a exceção própria de cada serviço (TM-026).
func TestExceptionForService_LocalMappings(t *testing.T) {
	cases := []struct {
		name     string
		local    []errException
		declared []common.ExceptionCode
		want     common.ExceptionCode
	}{
		{"6.8", localRegisterObjectInstance, throwsRegisterObjectInstance, common.ExcObjectClassNotPublished},
		{"6.10", localUpdateAttributeValues, throwsUpdateAttributeValues, common.ExcAttributeNotOwned},
		{"6.12", localSendInteraction, throwsSendInteraction, common.ExcInteractionClassNotPublished},
	}
	for _, c := range cases {
		err := fmt.Errorf("contexto: %w", core.ErrNotPublished)
		if got := exceptionForService(err, c.local, c.declared...); got != c.want {
			t.Errorf("%s: %s, esperado %s", c.name, got.Name(), c.want.Name())
		}
	}
	// O mapeamento global continua valendo quando o local não casa (6.10 declara ObjectInstanceNotKnown).
	if got := exceptionForService(common.ErrObjectInstanceNotKnown, localUpdateAttributeValues, throwsUpdateAttributeValues...); got != common.ExcObjectInstanceNotKnown {
		t.Errorf("6.10: objeto desconhecido = %s", got.Name())
	}
	// Mapeamento local fora do throws do serviço também vira RTIinternalError.
	if got := exceptionForService(core.ErrNotPublished, localSendInteraction, throwsUpdateAttributeValues...); got != common.ExcRTIinternalError {
		t.Errorf("local fora do throws: %s", got.Name())
	}
}

// Handle lookups by name: an unknown name is NameNotFound, also for parameters, which the OMT
// reports with ErrAttributeNotFound (TM-030).
func TestExceptionForService_LookupMappings(t *testing.T) {
	cases := []struct {
		name     string
		local    []errException
		declared []common.ExceptionCode
	}{
		{"10.11", localGetAttributeHandle, throwsGetAttributeHandle},
		{"10.17", localGetParameterHandle, throwsGetParameterHandle},
	}
	for _, c := range cases {
		err := fmt.Errorf("%w: 'nope' in hierarchy", common.ErrAttributeNotFound)
		if got := exceptionForService(err, c.local, c.declared...); got != common.ExcNameNotFound {
			t.Errorf("%s: %s, want NameNotFound", c.name, got.Name())
		}
	}
}

// Internal VAL4 messages without a service of the standard declare only RTIinternalError (TM-030).
func TestThrowsInternal_OnlyRTIinternalError(t *testing.T) {
	if len(throwsInternal) != 1 || throwsInternal[0] != common.ExcRTIinternalError {
		t.Fatalf("throwsInternal = %v, want only RTIinternalError", codeNames(throwsInternal))
	}
	if got := exceptionFor(common.ErrFederateNotExecutionMember, throwsInternal...); got != common.ExcRTIinternalError {
		t.Fatalf("internal message, not joined: %s", got.Name())
	}
}
