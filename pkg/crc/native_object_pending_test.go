//go:build conformance_pending

package crc

// Quarantine (6.6): pre-existing divergences of the engine in the object services (clause 6) and in
// the ownership services (clause 7) handled in native_dispatch_object.go (TM-026).

import (
	"testing"

	"github.com/icemagno/valhalla/pkg/common"
)

// Clause: IEEE 1516.1-2010 6.8 (ObjectInstanceNameNotReserved in the throws clause of registerObjectInstance with a name)
// Target: Sprint 4
func TestVAL4Pending_RegisterObjectInstance_NameNotReserved(t *testing.T) {
	e := newClause6Env(t)
	e.publishClass(t, e.a)
	e.a.expectException("6.8 name not reserved", NativeMsgRegisterObject, common.FlagNativeSSZ,
		mustMarshal(t, common.RegisterObjectInstancePayload{ClassHandle: e.class, ObjectName: "NotReserved"}),
		common.ExcObjectInstanceNameNotReserved)
}

// Clause: IEEE 1516.1-2010 6.10 (AttributeNotDefined in the updateAttributeValues throws clause)
// Target: Sprint 4
func TestVAL4Pending_UpdateAttributeValues_AttributeNotDefined(t *testing.T) {
	e := newClause6Env(t)
	e.publishClass(t, e.a)
	obj := e.register(t, e.a)
	e.a.expectException("6.10 undefined attribute", NativeMsgUpdateAttributes, common.FlagNativeSSZ,
		mustMarshal(t, common.UpdateAttributesPayload{ObjectHandle: obj, Attributes: map[common.AttributeHandle][]byte{undefinedAttribute: {1}}}),
		common.ExcAttributeNotDefined)
}

// Clause: IEEE 1516.1-2010 6.12 (InteractionParameterNotDefined in the sendInteraction throws clause)
// Target: Sprint 4
func TestVAL4Pending_SendInteraction_ParameterNotDefined(t *testing.T) {
	e := newClause6Env(t)
	e.a.expectType("5.4", NativeMsgPublishInteractionClass, mustMarshal(t, common.InteractionClassPayload{ClassHandle: e.inter}), NativeMsgSuccessOK)
	e.a.expectException("6.12 undefined parameter", NativeMsgSendInteraction, common.FlagNativeSSZ,
		mustMarshal(t, common.SendInteractionPayload{ClassHandle: e.inter, Parameters: map[common.ParameterHandle][]byte{999999: {1}}}),
		common.ExcInteractionParameterNotDefined)
}

// Clause: IEEE 1516.1-2010 7.2 (ObjectInstanceNotKnown in the unconditionalAttributeOwnershipDivestiture throws clause)
// Target: Sprint 7
func TestVAL4Pending_UnconditionalDivestiture_ObjectNotKnown(t *testing.T) {
	e := newClause6Env(t)
	e.a.expectException("7.2 unknown object", NativeMsgDivestOwnership, common.FlagNativeSSZ,
		mustMarshal(t, common.DivestOwnershipPayload{ObjectHandle: 999999, Attributes: []uint32{uint32(e.attrX)}}),
		common.ExcObjectInstanceNotKnown)
}

// Clause: IEEE 1516.1-2010 7.8 (ObjectInstanceNotKnown in the attributeOwnershipAcquisition throws clause)
// Target: Sprint 7
func TestVAL4Pending_AttributeOwnershipAcquisition_ObjectNotKnown(t *testing.T) {
	e := newClause6Env(t)
	e.publishClass(t, e.a)
	e.a.expectException("7.8 unknown object", NativeMsgAcquireOwnership, common.FlagNativeSSZ,
		mustMarshal(t, common.AcquireOwnershipPayload{ObjectHandle: 999999, Attributes: []uint32{uint32(e.attrX)}}),
		common.ExcObjectInstanceNotKnown)
}

// Clause: IEEE 1516.1-2010 7.17 (ObjectInstanceNotKnown in the queryAttributeOwnership throws clause)
// Target: Sprint 7
func TestVAL4Pending_QueryAttributeOwnership_ObjectNotKnown(t *testing.T) {
	e := newClause6Env(t)
	e.a.expectException("7.17 unknown object", NativeMsgQueryAttributeOwnership, common.FlagNativeSSZ,
		mustMarshal(t, common.QueryOwnershipPayload{ObjectHandle: 999999, AttributeHandle: uint32(e.attrX)}),
		common.ExcObjectInstanceNotKnown)
}
