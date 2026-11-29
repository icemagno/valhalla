package crc

// Escolha da exceção da norma nas respostas de erro do VAL4 (decisão T0.4.0, TM-020). Cada serviço
// passa a lista do seu throws na API Java oficial (IEEE 1516.1-2010, RTIambassador.java, união das
// sobrecargas); um erro do motor só vira exceção declarada pelo serviço, e qualquer outro vira
// RTIinternalError. O texto do erro segue só como diagnóstico.

import (
	"errors"

	"github.com/icemagno/valhalla/pkg/common"
	"github.com/icemagno/valhalla/pkg/crc/core"
)

// errException associa um erro sentinela do motor a uma exceção da norma.
type errException struct {
	err  error
	code common.ExceptionCode
}

// engineExceptions associa os erros sentinela do motor à exceção da norma, para qualquer serviço.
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
	// Erros de FDD, classificados na fronteira da ingestão (IngestFOMIntoFederation, TM-024).
	{ErrFDDNotFound, common.ExcCouldNotOpenFDD},
	{ErrFDDInvalid, common.ExcErrorReadingFDD},
	{ErrFDDInconsistent, common.ExcInconsistentFDD},
	// Cláusula 5 e seguintes: objetos do FOM não definidos.
	{common.ErrClassNotFound, common.ExcObjectClassNotDefined},
	{common.ErrObjectClassNotDefined, common.ExcObjectClassNotDefined},
	{common.ErrAttributeNotFound, common.ExcAttributeNotDefined},
	{common.ErrAttributeNotDefined, common.ExcAttributeNotDefined},
	{common.ErrInteractionNotFound, common.ExcInteractionClassNotDefined},
	{common.ErrInteractionClassNotDefined, common.ExcInteractionClassNotDefined},
	// Cláusulas 6 e 7: instâncias e ownership.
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

// Mapeamentos que dependem do serviço: core.ErrNotPublished ("não publicado") vira a exceção própria
// de cada um. Na 6.10, que não declara "não publicado", um atributo não publicado não pode ser possuído
// pelo federado: AttributeNotOwned (TM-026).
var (
	localRegisterObjectInstance = []errException{{core.ErrNotPublished, common.ExcObjectClassNotPublished}}
	localUpdateAttributeValues  = []errException{{core.ErrNotPublished, common.ExcAttributeNotOwned}}
	localSendInteraction        = []errException{{core.ErrNotPublished, common.ExcInteractionClassNotPublished}}
	// Handle lookups by name (10.11, 10.17): an unknown name is NameNotFound. The OMT reports an
	// unknown parameter with ErrAttributeNotFound too (TM-030).
	localGetAttributeHandle = []errException{{common.ErrAttributeNotFound, common.ExcNameNotFound}}
	localGetParameterHandle = []errException{{common.ErrAttributeNotFound, common.ExcNameNotFound}}
)

// Exceções declaradas no throws de cada serviço (união das sobrecargas).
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

// exceptionFor devolve a exceção da norma para err, se ela estiver entre as declaradas pelo serviço;
// caso contrário, RTIinternalError.
func exceptionFor(err error, declared ...common.ExceptionCode) common.ExceptionCode {
	return exceptionForService(err, nil, declared...)
}

// exceptionForService é exceptionFor com os mapeamentos próprios do serviço (local), consultados antes
// dos globais.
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
