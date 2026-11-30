package crc

// Choice of the exception of the standard in the VAL4 error responses (T0.4.0, TM-020). The exception
// lists of each service are compared with the throws clause of the official Java API, read from the
// versioned file, so that the test is not circular.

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

// officialThrows returns the union, across the overloads, of the exceptions declared in the throws clause of the method.
func officialThrows(t *testing.T, method string) []string {
	t.Helper()
	data, err := os.ReadFile(filepath.FromSlash(officialRTIambassador))
	if err != nil {
		t.Fatalf("official RTIambassador.java: %v", err)
	}
	re := regexp.MustCompile(`(?s)\b` + regexp.QuoteMeta(method) + `\s*\([^)]*\)\s*throws\s*([^;]*);`)
	matches := re.FindAllStringSubmatch(string(data), -1)
	if len(matches) == 0 {
		t.Fatalf("method %s without throws in the official RTIambassador.java", method)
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

// The lists used by the CRC are exactly the official throws clause of each service.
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
				t.Fatalf("IEEE 1516.1-2010 %s %s:\nCRC:      %v\nofficial: %v", c.clause, c.method, got, want)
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
		{"already exists (crc)", ErrFederationExecutionAlreadyExists, common.ExcFederationExecutionAlreadyExists},
		{"already exists (common)", common.ErrFederationExecutionAlreadyExists, common.ExcFederationExecutionAlreadyExists},
		{"does not exist (crc)", ErrFederationExecutionDoesNotExist, common.ExcFederationExecutionDoesNotExist},
		{"does not exist (common)", common.ErrFederationExecutionDoesNotExist, common.ExcFederationExecutionDoesNotExist},
		{"federates joined (crc)", ErrFederatesCurrentlyJoined, common.ExcFederatesCurrentlyJoined},
		{"federates joined (common)", common.ErrFederatesCurrentlyJoined, common.ExcFederatesCurrentlyJoined},
		{"name in use (crc)", ErrFederateNameAlreadyInUse, common.ExcFederateNameAlreadyInUse},
		{"name in use (common)", common.ErrFederateNameAlreadyInUse, common.ExcFederateNameAlreadyInUse},
		{"already joined", common.ErrFederateAlreadyExecutionMember, common.ExcFederateAlreadyExecutionMember},
		{"not joined", common.ErrFederateNotExecutionMember, common.ExcFederateNotExecutionMember},
		{"point not announced (crc)", ErrSyncPointNotFound, common.ExcSynchronizationPointLabelNotAnnounced},
		{"point not announced (common)", common.ErrSyncPointNotFound, common.ExcSynchronizationPointLabelNotAnnounced},
		{"wrapped with %w", fmt.Errorf("context: %w", ErrFederatesCurrentlyJoined), common.ExcFederatesCurrentlyJoined},
		{"object class (OMT)", common.ErrClassNotFound, common.ExcObjectClassNotDefined},
		{"object class (common)", common.ErrObjectClassNotDefined, common.ExcObjectClassNotDefined},
		{"attribute (OMT)", fmt.Errorf("%w: 'x' in class 1 hierarchy", common.ErrAttributeNotFound), common.ExcAttributeNotDefined},
		{"attribute (common)", common.ErrAttributeNotDefined, common.ExcAttributeNotDefined},
		{"interaction class (OMT)", common.ErrInteractionNotFound, common.ExcInteractionClassNotDefined},
		{"interaction class (common)", common.ErrInteractionClassNotDefined, common.ExcInteractionClassNotDefined},
		{"unknown object", common.ErrObjectInstanceNotKnown, common.ExcObjectInstanceNotKnown},
		{"delete privilege not held", common.ErrDeletePrivilegeNotHeld, common.ExcDeletePrivilegeNotHeld},
		{"object name in use (crc)", ErrObjectInstanceNameNotUnique, common.ExcObjectInstanceNameInUse},
		{"object name in use (common)", common.ErrObjectInstanceNameInUse, common.ExcObjectInstanceNameInUse},
		{"attribute of another owner (core)", core.ErrNotAttributeOwner, common.ExcAttributeNotOwned},
		{"attribute of another owner (common)", common.ErrAttributeNotOwned, common.ExcAttributeNotOwned},
		// "Not published" depends on the service (local*); without a local mapping it is not a known exception.
		{"not published without service", core.ErrNotPublished, common.ExcRTIinternalError},
		{"diverging Merkle root", ErrMerkleRootMismatch, common.ExcRTIinternalError},
		{"attribute already owned by another", core.ErrAttributeAlreadyOwned, common.ExcRTIinternalError},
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
		{"FDD not located", fmt.Errorf("x: %w", ErrFDDNotFound), common.ExcCouldNotOpenFDD},
		{"invalid FDD", fmt.Errorf("x: %w", ErrFDDInvalid), common.ExcErrorReadingFDD},
		{"inconsistent FDD", fmt.Errorf("x: %w", ErrFDDInconsistent), common.ExcInconsistentFDD},
		// Outside the ingestion boundary (IngestFOMIntoFederation), file, XML and OMT errors are not FDD
		// errors (TM-024).
		{"raw os.ErrNotExist", os.ErrNotExist, common.ExcRTIinternalError},
		{"raw fs.PathError", &fs.PathError{Op: "open", Path: "x", Err: fs.ErrPermission}, common.ExcRTIinternalError},
		{"raw xml.SyntaxError", &xml.SyntaxError{Msg: "unexpected EOF", Line: 1}, common.ExcRTIinternalError},
		{"raw xml.UnmarshalError", xml.UnmarshalError("x"), common.ExcRTIinternalError},
		{"raw OMT duplicate class", common.ErrDuplicateClass, common.ExcRTIinternalError},
		{"raw OMT invalid parent", common.ErrInvalidParentClass, common.ExcRTIinternalError},
		{"unknown error", errors.New("anything"), common.ExcRTIinternalError},
		{"no error", nil, common.ExcRTIinternalError},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := exceptionFor(c.err, all...); got != c.want {
				t.Fatalf("exceptionFor(%v) = %s, want %s", c.err, got.Name(), c.want.Name())
			}
		})
	}
}

// An exception outside the throws clause of the service never reaches the federate: it becomes RTIinternalError.
func TestExceptionFor_OnlyDeclaredExceptions(t *testing.T) {
	if got := exceptionFor(ErrFederatesCurrentlyJoined, throwsJoinFederationExecution...); got != common.ExcRTIinternalError {
		t.Fatalf("FederatesCurrentlyJoined is not declared by 4.9; got %s", got.Name())
	}
	if got := exceptionFor(os.ErrNotExist, throwsDestroyFederationExecution...); got != common.ExcRTIinternalError {
		t.Fatalf("CouldNotOpenFDD is not declared by 4.6; got %s", got.Name())
	}
	if got := exceptionFor(ErrFederatesCurrentlyJoined, throwsDestroyFederationExecution...); got != common.ExcFederatesCurrentlyJoined {
		t.Fatalf("FederatesCurrentlyJoined is declared by 4.6; got %s", got.Name())
	}
	if got := exceptionFor(ErrFederatesCurrentlyJoined); got != common.ExcRTIinternalError {
		t.Fatalf("no declared list; got %s", got.Name())
	}
}

// "Not published" (core.ErrNotPublished) becomes the own exception of each service (TM-026).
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
			t.Errorf("%s: %s, want %s", c.name, got.Name(), c.want.Name())
		}
	}
	// The global mapping still applies when the local one does not match (6.10 declares ObjectInstanceNotKnown).
	if got := exceptionForService(common.ErrObjectInstanceNotKnown, localUpdateAttributeValues, throwsUpdateAttributeValues...); got != common.ExcObjectInstanceNotKnown {
		t.Errorf("6.10: unknown object = %s", got.Name())
	}
	// A local mapping outside the throws clause of the service also becomes RTIinternalError.
	if got := exceptionForService(core.ErrNotPublished, localSendInteraction, throwsUpdateAttributeValues...); got != common.ExcRTIinternalError {
		t.Errorf("local mapping outside the throws clause: %s", got.Name())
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
