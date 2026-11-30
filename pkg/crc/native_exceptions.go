package crc

// Choice of the exception of the standard in the VAL4 error responses (decision T0.4.0, TM-020). Each
// service passes the list of its throws clause in the official Java API (IEEE 1516.1-2010,
// RTIambassador.java, union of the overloads); an engine error only becomes an exception declared by
// the service, and any other becomes RTIinternalError. The error text goes only as a diagnostic.

import (
	"errors"

	"github.com/icemagno/valhalla/pkg/common"
	"github.com/icemagno/valhalla/pkg/crc/core"
)

// errException maps a sentinel error of the engine to an exception of the standard.
type errException struct {
	err  error
	code common.ExceptionCode
}

// engineExceptions maps the sentinel errors of the engine to the exception of the standard, for any service.
var engineExceptions = []errException{
	{ErrFederationExecutionAlreadyExists, common.ExcFederationExecutionAlreadyExists},
	{common.ErrFederationExecutionAlreadyExists, common.ExcFederationExecutionAlreadyExists},
	{ErrFederationExecutionDoesNotExist, common.ExcFederationExecutionDoesNotExist},
	{common.ErrFederationExecutionDoesNotExist, common.ExcFederationExecutionDoesNotExist},
	{ErrFederatesCurrentlyJoined, common.ExcFederatesCurrentlyJoined},
	{common.ErrFederatesCurrentlyJoined, common.ExcFederatesCurrentlyJoined},
	{ErrFederateNameAlreadyInUse, common.ExcFederateNameAlreadyInUse},
	{common.ErrFederateNameAlreadyInUse, common.ExcFederateNameAlreadyInUse},
	{common.ErrFederateAlreadyExecutionMember, common.ExcFederateAlreadyExecutionMember},
	{common.ErrFederateNotExecutionMember, common.ExcFederateNotExecutionMember},
	{ErrSyncPointNotFound, common.ExcSynchronizationPointLabelNotAnnounced},
	{common.ErrSyncPointNotFound, common.ExcSynchronizationPointLabelNotAnnounced},
	// FDD errors, classified at the ingestion boundary (IngestFOMIntoFederation, TM-024).
	{ErrFDDNotFound, common.ExcCouldNotOpenFDD},
	{ErrFDDInvalid, common.ExcErrorReadingFDD},
	{ErrFDDInconsistent, common.ExcInconsistentFDD},
	// Clause 5 onwards: FOM objects not defined.
	{common.ErrClassNotFound, common.ExcObjectClassNotDefined},
	{common.ErrObjectClassNotDefined, common.ExcObjectClassNotDefined},
	{common.ErrAttributeNotFound, common.ExcAttributeNotDefined},
	{common.ErrAttributeNotDefined, common.ExcAttributeNotDefined},
	{common.ErrInteractionNotFound, common.ExcInteractionClassNotDefined},
	{common.ErrInteractionClassNotDefined, common.ExcInteractionClassNotDefined},
	// Clauses 6 and 7: instances and ownership.
	{common.ErrObjectInstanceNotKnown, common.ExcObjectInstanceNotKnown},
	{common.ErrDeletePrivilegeNotHeld, common.ExcDeletePrivilegeNotHeld},
	{ErrObjectInstanceNameNotUnique, common.ExcObjectInstanceNameInUse},
	{common.ErrObjectInstanceNameInUse, common.ExcObjectInstanceNameInUse},
	{core.ErrNotAttributeOwner, common.ExcAttributeNotOwned},
	{common.ErrAttributeNotOwned, common.ExcAttributeNotOwned},
	// Clause 8: time. A federate that the session considers joined, but that the authoritative state
	// of the federation does not know, is not a member of the execution (TM-029).
	{common.ErrFederateNotFound, common.ExcFederateNotExecutionMember},
	{ErrFederateNotFound, common.ExcFederateNotExecutionMember},
	{common.ErrTimeRegulationAlreadyEnabled, common.ExcTimeRegulationAlreadyEnabled},
	{common.ErrTimeRegulationNotEnabled, common.ExcTimeRegulationIsNotEnabled},
	{common.ErrTimeConstrainedAlreadyEnabled, common.ExcTimeConstrainedAlreadyEnabled},
	{common.ErrTimeConstrainedNotEnabled, common.ExcTimeConstrainedIsNotEnabled},
	{common.ErrInvalidLookahead, common.ExcInvalidLookahead},
	{common.ErrInvalidLogicalTime, common.ExcInvalidLogicalTime},
	{common.ErrLogicalTimeAlreadyPassed, common.ExcLogicalTimeAlreadyPassed},
	{common.ErrTimeAdvanceAlreadyInProgress, common.ExcInTimeAdvancingState},
	{common.ErrInTimeAdvancingState, common.ExcInTimeAdvancingState},
	// Clauses 9 and 10: DDM regions.
	{ErrRegionNotFound, common.ExcInvalidRegion},
	{ErrInvalidRangeBounds, common.ExcInvalidRangeBound},
}

// Mappings that depend on the service: core.ErrNotPublished ("not published") becomes the exception of
// each one. In 6.10, which declares no "not published", an attribute that is not published cannot be
// owned by the federate: AttributeNotOwned (TM-026).
var (
	localRegisterObjectInstance = []errException{{core.ErrNotPublished, common.ExcObjectClassNotPublished}}
	localUpdateAttributeValues  = []errException{{core.ErrNotPublished, common.ExcAttributeNotOwned}}
	localSendInteraction        = []errException{{core.ErrNotPublished, common.ExcInteractionClassNotPublished}}
	// Handle lookups by name (10.11, 10.17): an unknown name is NameNotFound. The OMT reports an
	// unknown parameter with ErrAttributeNotFound too (TM-030).
	localGetAttributeHandle = []errException{{common.ErrAttributeNotFound, common.ExcNameNotFound}}
	localGetParameterHandle = []errException{{common.ErrAttributeNotFound, common.ExcNameNotFound}}
)

// Exceptions declared in the throws clause of each service (union of the overloads).
var (
	// 4.5 createFederationExecution
	throwsCreateFederationExecution = []common.ExceptionCode{
		common.ExcCouldNotCreateLogicalTimeFactory, common.ExcInconsistentFDD, common.ExcErrorReadingFDD,
		common.ExcCouldNotOpenFDD, common.ExcErrorReadingMIM, common.ExcCouldNotOpenMIM,
		common.ExcDesignatorIsHLAstandardMIM, common.ExcFederationExecutionAlreadyExists,
		common.ExcNotConnected, common.ExcRTIinternalError,
	}
	// 4.6 destroyFederationExecution
	throwsDestroyFederationExecution = []common.ExceptionCode{
		common.ExcFederatesCurrentlyJoined, common.ExcFederationExecutionDoesNotExist,
		common.ExcNotConnected, common.ExcRTIinternalError,
	}
	// 4.9 joinFederationExecution
	throwsJoinFederationExecution = []common.ExceptionCode{
		common.ExcCouldNotCreateLogicalTimeFactory, common.ExcFederateNameAlreadyInUse,
		common.ExcFederationExecutionDoesNotExist, common.ExcInconsistentFDD, common.ExcErrorReadingFDD,
		common.ExcCouldNotOpenFDD, common.ExcSaveInProgress, common.ExcRestoreInProgress,
		common.ExcFederateAlreadyExecutionMember, common.ExcNotConnected,
		common.ExcCallNotAllowedFromWithinCallback, common.ExcRTIinternalError,
	}
	// 4.11 registerFederationSynchronizationPoint
	throwsRegisterFederationSynchronizationPoint = []common.ExceptionCode{
		common.ExcInvalidFederateHandle, common.ExcSaveInProgress, common.ExcRestoreInProgress,
		common.ExcFederateNotExecutionMember, common.ExcNotConnected, common.ExcRTIinternalError,
	}
	// 4.14 synchronizationPointAchieved
	throwsSynchronizationPointAchieved = []common.ExceptionCode{
		common.ExcSynchronizationPointLabelNotAnnounced, common.ExcSaveInProgress, common.ExcRestoreInProgress,
		common.ExcFederateNotExecutionMember, common.ExcNotConnected, common.ExcRTIinternalError,
	}

	// 5.2 publishObjectClassAttributes
	throwsPublishObjectClassAttributes = []common.ExceptionCode{
		common.ExcAttributeNotDefined, common.ExcObjectClassNotDefined, common.ExcSaveInProgress,
		common.ExcRestoreInProgress, common.ExcFederateNotExecutionMember, common.ExcNotConnected,
		common.ExcRTIinternalError,
	}
	// 5.3 unpublishObjectClass
	throwsUnpublishObjectClass = []common.ExceptionCode{
		common.ExcOwnershipAcquisitionPending, common.ExcObjectClassNotDefined, common.ExcSaveInProgress,
		common.ExcRestoreInProgress, common.ExcFederateNotExecutionMember, common.ExcNotConnected,
		common.ExcRTIinternalError,
	}
	// 5.4 publishInteractionClass
	throwsPublishInteractionClass = []common.ExceptionCode{
		common.ExcInteractionClassNotDefined, common.ExcSaveInProgress, common.ExcRestoreInProgress,
		common.ExcFederateNotExecutionMember, common.ExcNotConnected, common.ExcRTIinternalError,
	}
	// 5.5 unpublishInteractionClass
	throwsUnpublishInteractionClass = []common.ExceptionCode{
		common.ExcInteractionClassNotDefined, common.ExcSaveInProgress, common.ExcRestoreInProgress,
		common.ExcFederateNotExecutionMember, common.ExcNotConnected, common.ExcRTIinternalError,
	}
	// 5.6 subscribeObjectClassAttributes
	throwsSubscribeObjectClassAttributes = []common.ExceptionCode{
		common.ExcAttributeNotDefined, common.ExcObjectClassNotDefined, common.ExcInvalidUpdateRateDesignator,
		common.ExcSaveInProgress, common.ExcRestoreInProgress, common.ExcFederateNotExecutionMember,
		common.ExcNotConnected, common.ExcRTIinternalError,
	}
	// 5.7 unsubscribeObjectClass
	throwsUnsubscribeObjectClass = []common.ExceptionCode{
		common.ExcObjectClassNotDefined, common.ExcSaveInProgress, common.ExcRestoreInProgress,
		common.ExcFederateNotExecutionMember, common.ExcNotConnected, common.ExcRTIinternalError,
	}
	// 5.8 subscribeInteractionClass
	throwsSubscribeInteractionClass = []common.ExceptionCode{
		common.ExcFederateServiceInvocationsAreBeingReportedViaMOM, common.ExcInteractionClassNotDefined,
		common.ExcSaveInProgress, common.ExcRestoreInProgress, common.ExcFederateNotExecutionMember,
		common.ExcNotConnected, common.ExcRTIinternalError,
	}
	// 5.9 unsubscribeInteractionClass
	throwsUnsubscribeInteractionClass = []common.ExceptionCode{
		common.ExcInteractionClassNotDefined, common.ExcSaveInProgress, common.ExcRestoreInProgress,
		common.ExcFederateNotExecutionMember, common.ExcNotConnected, common.ExcRTIinternalError,
	}

	// 6.8 registerObjectInstance
	throwsRegisterObjectInstance = []common.ExceptionCode{
		common.ExcObjectClassNotDefined, common.ExcObjectClassNotPublished, common.ExcObjectInstanceNameInUse,
		common.ExcObjectInstanceNameNotReserved, common.ExcSaveInProgress, common.ExcRestoreInProgress,
		common.ExcFederateNotExecutionMember, common.ExcNotConnected, common.ExcRTIinternalError,
	}
	// 6.10 updateAttributeValues
	throwsUpdateAttributeValues = []common.ExceptionCode{
		common.ExcAttributeNotDefined, common.ExcAttributeNotOwned, common.ExcObjectInstanceNotKnown,
		common.ExcInvalidLogicalTime, common.ExcSaveInProgress, common.ExcRestoreInProgress,
		common.ExcFederateNotExecutionMember, common.ExcNotConnected, common.ExcRTIinternalError,
	}
	// 6.12 sendInteraction
	throwsSendInteraction = []common.ExceptionCode{
		common.ExcInteractionClassNotDefined, common.ExcInteractionClassNotPublished,
		common.ExcInteractionParameterNotDefined, common.ExcInvalidLogicalTime, common.ExcSaveInProgress,
		common.ExcRestoreInProgress, common.ExcFederateNotExecutionMember, common.ExcNotConnected,
		common.ExcRTIinternalError,
	}
	// 6.14 deleteObjectInstance
	throwsDeleteObjectInstance = []common.ExceptionCode{
		common.ExcDeletePrivilegeNotHeld, common.ExcObjectInstanceNotKnown, common.ExcInvalidLogicalTime,
		common.ExcSaveInProgress, common.ExcRestoreInProgress, common.ExcFederateNotExecutionMember,
		common.ExcNotConnected, common.ExcRTIinternalError,
	}
	// 7.2 unconditionalAttributeOwnershipDivestiture
	throwsUnconditionalAttributeOwnershipDivestiture = []common.ExceptionCode{
		common.ExcAttributeNotDefined, common.ExcAttributeNotOwned, common.ExcObjectInstanceNotKnown,
		common.ExcSaveInProgress, common.ExcRestoreInProgress, common.ExcFederateNotExecutionMember,
		common.ExcNotConnected, common.ExcRTIinternalError,
	}
	// 7.8 attributeOwnershipAcquisition
	throwsAttributeOwnershipAcquisition = []common.ExceptionCode{
		common.ExcAttributeNotDefined, common.ExcAttributeNotPublished, common.ExcFederateOwnsAttributes,
		common.ExcObjectClassNotPublished, common.ExcObjectInstanceNotKnown, common.ExcSaveInProgress,
		common.ExcRestoreInProgress, common.ExcFederateNotExecutionMember, common.ExcNotConnected,
		common.ExcRTIinternalError,
	}
	// 7.17 queryAttributeOwnership
	throwsQueryAttributeOwnership = []common.ExceptionCode{
		common.ExcAttributeNotDefined, common.ExcObjectInstanceNotKnown, common.ExcSaveInProgress,
		common.ExcRestoreInProgress, common.ExcFederateNotExecutionMember, common.ExcNotConnected,
		common.ExcRTIinternalError,
	}

	// 8.2 enableTimeRegulation
	throwsEnableTimeRegulation = []common.ExceptionCode{
		common.ExcInvalidLookahead, common.ExcInTimeAdvancingState, common.ExcRequestForTimeRegulationPending,
		common.ExcTimeRegulationAlreadyEnabled, common.ExcSaveInProgress, common.ExcRestoreInProgress,
		common.ExcFederateNotExecutionMember, common.ExcNotConnected, common.ExcRTIinternalError,
	}
	// 8.4 disableTimeRegulation
	throwsDisableTimeRegulation = []common.ExceptionCode{
		common.ExcTimeRegulationIsNotEnabled, common.ExcSaveInProgress, common.ExcRestoreInProgress,
		common.ExcFederateNotExecutionMember, common.ExcNotConnected, common.ExcRTIinternalError,
	}
	// 8.5 enableTimeConstrained
	throwsEnableTimeConstrained = []common.ExceptionCode{
		common.ExcInTimeAdvancingState, common.ExcRequestForTimeConstrainedPending,
		common.ExcTimeConstrainedAlreadyEnabled, common.ExcSaveInProgress, common.ExcRestoreInProgress,
		common.ExcFederateNotExecutionMember, common.ExcNotConnected, common.ExcRTIinternalError,
	}
	// 8.7 disableTimeConstrained
	throwsDisableTimeConstrained = []common.ExceptionCode{
		common.ExcTimeConstrainedIsNotEnabled, common.ExcSaveInProgress, common.ExcRestoreInProgress,
		common.ExcFederateNotExecutionMember, common.ExcNotConnected, common.ExcRTIinternalError,
	}
	// 8.8 timeAdvanceRequest, 8.10 nextMessageRequest and 8.12 flushQueueRequest declare the same throws.
	throwsTimeAdvanceRequest = []common.ExceptionCode{
		common.ExcInvalidLogicalTime, common.ExcLogicalTimeAlreadyPassed, common.ExcInTimeAdvancingState,
		common.ExcRequestForTimeRegulationPending, common.ExcRequestForTimeConstrainedPending,
		common.ExcSaveInProgress, common.ExcRestoreInProgress, common.ExcFederateNotExecutionMember,
		common.ExcNotConnected, common.ExcRTIinternalError,
	}
	throwsNextMessageRequest = throwsTimeAdvanceRequest
	throwsFlushQueueRequest  = throwsTimeAdvanceRequest

	// 9.2 createRegion
	throwsCreateRegion = []common.ExceptionCode{
		common.ExcInvalidDimensionHandle, common.ExcSaveInProgress, common.ExcRestoreInProgress,
		common.ExcFederateNotExecutionMember, common.ExcNotConnected, common.ExcRTIinternalError,
	}
	// 9.8 subscribeObjectClassAttributesWithRegions
	throwsSubscribeObjectClassAttributesWithRegions = []common.ExceptionCode{
		common.ExcAttributeNotDefined, common.ExcObjectClassNotDefined, common.ExcInvalidRegion,
		common.ExcRegionNotCreatedByThisFederate, common.ExcInvalidRegionContext,
		common.ExcInvalidUpdateRateDesignator, common.ExcSaveInProgress, common.ExcRestoreInProgress,
		common.ExcFederateNotExecutionMember, common.ExcNotConnected, common.ExcRTIinternalError,
	}
	// 10.6 getObjectClassHandle, 10.15 getInteractionClassHandle and 10.25 getDimensionHandle declare the
	// same throws.
	throwsGetObjectClassHandle = []common.ExceptionCode{
		common.ExcNameNotFound, common.ExcFederateNotExecutionMember, common.ExcNotConnected,
		common.ExcRTIinternalError,
	}
	throwsGetInteractionClassHandle = throwsGetObjectClassHandle
	throwsGetDimensionHandle        = throwsGetObjectClassHandle
	// 10.11 getAttributeHandle
	throwsGetAttributeHandle = []common.ExceptionCode{
		common.ExcInvalidObjectClassHandle, common.ExcNameNotFound, common.ExcFederateNotExecutionMember,
		common.ExcNotConnected, common.ExcRTIinternalError,
	}
	// 10.17 getParameterHandle
	throwsGetParameterHandle = []common.ExceptionCode{
		common.ExcInvalidInteractionClassHandle, common.ExcNameNotFound, common.ExcFederateNotExecutionMember,
		common.ExcNotConnected, common.ExcRTIinternalError,
	}
	// 10.30 setRangeBounds
	throwsSetRangeBounds = []common.ExceptionCode{
		common.ExcInvalidRangeBound, common.ExcRegionDoesNotContainSpecifiedDimension,
		common.ExcRegionNotCreatedByThisFederate, common.ExcInvalidRegion, common.ExcSaveInProgress,
		common.ExcRestoreInProgress, common.ExcFederateNotExecutionMember, common.ExcNotConnected,
		common.ExcRTIinternalError,
	}

	// Internal VAL4 messages without a service of the standard (heartbeat, Merkle proof): every error
	// is RTIinternalError, as the protocol errors of decision I-2 (TM-030).
	throwsInternal = []common.ExceptionCode{common.ExcRTIinternalError}
)

// exceptionFor returns the exception of the standard for err, if it is among the ones declared by the
// service; otherwise, RTIinternalError.
func exceptionFor(err error, declared ...common.ExceptionCode) common.ExceptionCode {
	return exceptionForService(err, nil, declared...)
}

// exceptionForService is exceptionFor with the mappings of the service itself (local), consulted before
// the global ones.
func exceptionForService(err error, local []errException, declared ...common.ExceptionCode) common.ExceptionCode {
	code := classifyEngineError(err)
	for _, e := range local {
		if err != nil && errors.Is(err, e.err) {
			code = e.code
			break
		}
	}
	for _, d := range declared {
		if d == code {
			return code
		}
	}
	return common.ExcRTIinternalError
}

func classifyEngineError(err error) common.ExceptionCode {
	if err == nil {
		return common.ExcRTIinternalError
	}
	for _, e := range engineExceptions {
		if errors.Is(err, e.err) {
			return e.code
		}
	}
	return common.ExcRTIinternalError
}
