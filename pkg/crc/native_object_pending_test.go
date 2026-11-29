//go:build conformance_pending

package crc

// Quarentena (6.6): divergências já existentes do motor nos serviços de objetos (cláusula 6) e de
// ownership (cláusula 7) tratados em native_dispatch_object.go (TM-026).

import (
	"testing"

	"github.com/icemagno/valhalla/pkg/common"
)

// Cláusula: IEEE 1516.1-2010 6.8 (ObjectInstanceNameNotReserved no throws de registerObjectInstance com nome)
// Destino: Sprint 4
func TestVAL4Pending_RegisterObjectInstance_NameNotReserved(t *testing.T) {
	e := newClause6Env(t)
	e.publishClass(t, e.a)
	e.a.expectException("6.8 nome não reservado", NativeMsgRegisterObject, common.FlagNativeSSZ,
		mustMarshal(t, common.RegisterObjectInstancePayload{ClassHandle: e.class, ObjectName: "SemReserva"}),
		common.ExcObjectInstanceNameNotReserved)
}

// Cláusula: IEEE 1516.1-2010 6.10 (AttributeNotDefined no throws de updateAttributeValues)
// Destino: Sprint 4
func TestVAL4Pending_UpdateAttributeValues_AttributeNotDefined(t *testing.T) {
	e := newClause6Env(t)
	e.publishClass(t, e.a)
	obj := e.register(t, e.a)
	e.a.expectException("6.10 atributo não definido", NativeMsgUpdateAttributes, common.FlagNativeSSZ,
		mustMarshal(t, common.UpdateAttributesPayload{ObjectHandle: obj, Attributes: map[common.AttributeHandle][]byte{undefinedAttribute: {1}}}),
		common.ExcAttributeNotDefined)
}

// Cláusula: IEEE 1516.1-2010 6.12 (InteractionParameterNotDefined no throws de sendInteraction)
// Destino: Sprint 4
func TestVAL4Pending_SendInteraction_ParameterNotDefined(t *testing.T) {
	e := newClause6Env(t)
	e.a.expectType("5.4", NativeMsgPublishInteractionClass, mustMarshal(t, common.InteractionClassPayload{ClassHandle: e.inter}), NativeMsgSuccessOK)
	e.a.expectException("6.12 parâmetro não definido", NativeMsgSendInteraction, common.FlagNativeSSZ,
		mustMarshal(t, common.SendInteractionPayload{ClassHandle: e.inter, Parameters: map[common.ParameterHandle][]byte{999999: {1}}}),
		common.ExcInteractionParameterNotDefined)
}

// Cláusula: IEEE 1516.1-2010 7.2 (ObjectInstanceNotKnown no throws de unconditionalAttributeOwnershipDivestiture)
// Destino: Sprint 7
func TestVAL4Pending_UnconditionalDivestiture_ObjectNotKnown(t *testing.T) {
	e := newClause6Env(t)
	e.a.expectException("7.2 objeto desconhecido", NativeMsgDivestOwnership, common.FlagNativeSSZ,
		mustMarshal(t, common.DivestOwnershipPayload{ObjectHandle: 999999, Attributes: []uint32{uint32(e.attrX)}}),
		common.ExcObjectInstanceNotKnown)
}

// Cláusula: IEEE 1516.1-2010 7.8 (ObjectInstanceNotKnown no throws de attributeOwnershipAcquisition)
// Destino: Sprint 7
func TestVAL4Pending_AttributeOwnershipAcquisition_ObjectNotKnown(t *testing.T) {
	e := newClause6Env(t)
	e.publishClass(t, e.a)
	e.a.expectException("7.8 objeto desconhecido", NativeMsgAcquireOwnership, common.FlagNativeSSZ,
		mustMarshal(t, common.AcquireOwnershipPayload{ObjectHandle: 999999, Attributes: []uint32{uint32(e.attrX)}}),
		common.ExcObjectInstanceNotKnown)
}

// Cláusula: IEEE 1516.1-2010 7.17 (ObjectInstanceNotKnown no throws de queryAttributeOwnership)
// Destino: Sprint 7
func TestVAL4Pending_QueryAttributeOwnership_ObjectNotKnown(t *testing.T) {
	e := newClause6Env(t)
	e.a.expectException("7.17 objeto desconhecido", NativeMsgQueryAttributeOwnership, common.FlagNativeSSZ,
		mustMarshal(t, common.QueryOwnershipPayload{ObjectHandle: 999999, AttributeHandle: uint32(e.attrX)}),
		common.ExcObjectInstanceNotKnown)
}
