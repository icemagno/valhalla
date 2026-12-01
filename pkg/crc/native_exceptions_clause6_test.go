package crc

// VAL4 error responses of the object services (clause 6) and of the ownership services handled in
// native_dispatch_object.go (clause 7) (T0.4.0.5, TM-020): each send carries the exception declared in
// the service throws clause, or RTIinternalError.

import (
	"encoding/binary"
	"testing"

	"github.com/icemagno/valhalla/pkg/common"
)

// Minimal inline FOM: class A (attributes x and y) and interaction I (parameter p).
const clause6FOM = `<objectModel>` +
	`<objects><objectClass><name>HLAobjectRoot</name><objectClass><name>A</name>` +
	`<attribute><name>x</name><dataType>HLAinteger32BE</dataType></attribute>` +
	`<attribute><name>y</name><dataType>HLAinteger32BE</dataType></attribute>` +
	`</objectClass></objectClass></objects>` +
	`<interactions><interactionClass><name>HLAinteractionRoot</name><interactionClass><name>I</name>` +
	`<parameter><name>p</name><dataType>HLAinteger32BE</dataType></parameter>` +
	`</interactionClass></interactionClass></interactions>` +
	`</objectModel>`

const clause6Federation = "Clause6Fed"

type clause6Env struct {
	srv          *Server
	a, b         *val4TestConn // federates A and B, both joined
	class        common.ObjectClassHandle
	attrX, attrY common.AttributeHandle
	inter        common.InteractionClassHandle
	param        common.ParameterHandle
}

// newClause6Env creates the federation with the inline FOM, joins A and B and resolves the handles through
// the wire.
func newClause6Env(t *testing.T) *clause6Env {
	t.Helper()
	srv := newVAL4TestServer(t)
	a := dialVAL4Test(t, srv)
	a.expectType("4.5", NativeMsgCreateFederation,
		mustMarshal(t, common.FederationExecutionPayload{FederationName: clause6Federation, FOMModules: []string{clause6FOM}}), NativeMsgSuccessOK)
	a.expectType("4.9", NativeMsgJoin,
		mustMarshal(t, common.JoinFederationPayload{FederateName: "A", FederateType: "t", FederationName: clause6Federation}), NativeMsgJoinSuccess)
	b := dialVAL4Test(t, srv)
	b.expectType("4.9", NativeMsgJoin,
		mustMarshal(t, common.JoinFederationPayload{FederateName: "B", FederateType: "t", FederationName: clause6Federation}), NativeMsgJoinSuccess)

	// Handles resolved through the wire with the clause 10 lookups (T0.4.5, R11): no engine state is read.
	cls := common.ObjectClassHandle(a.lookup("10.6", common.NativeMsgGetObjectClassHandle, common.NativeMsgGetObjectClassHandleResp,
		mustMarshal(t, common.GetObjectClassHandlePayload{ClassName: "A"})))
	attr := func(name string) common.AttributeHandle {
		return common.AttributeHandle(a.lookup("10.11", common.NativeMsgGetAttributeHandle, common.NativeMsgGetAttributeHandleResp,
			mustMarshal(t, common.GetAttributeHandlePayload{ClassHandle: int32(cls), AttributeName: name})))
	}
	inter := common.InteractionClassHandle(a.lookup("10.15", common.NativeMsgGetInteractionClassHandle, common.NativeMsgGetInteractionClassHandleResp,
		mustMarshal(t, common.GetInteractionClassHandlePayload{InteractionName: "I"})))
	param := common.ParameterHandle(a.lookup("10.17", common.NativeMsgGetParameterHandle, common.NativeMsgGetParameterHandleResp,
		mustMarshal(t, common.GetParameterHandlePayload{InteractionHandle: int32(inter), ParameterName: "p"})))
	return &clause6Env{srv: srv, a: a, b: b, class: cls, attrX: attr("x"), attrY: attr("y"), inter: inter, param: param}
}

// notMember checks FederateNotExecutionMember on a new connection, without join.
func (e *clause6Env) notMember(t *testing.T, clause string, msgType uint8, payload []byte) {
	t.Helper()
	dialVAL4Test(t, e.srv).expectException(clause+" not joined", msgType, common.FlagNativeSSZ, payload, common.ExcFederateNotExecutionMember)
}

func (e *clause6Env) publishClass(t *testing.T, c *val4TestConn) {
	t.Helper()
	c.expectType("5.2", NativeMsgPublishObjectClass,
		mustMarshal(t, common.PublishObjectClassPayload{ClassHandle: e.class, AttributeHandles: []common.AttributeHandle{e.attrX, e.attrY}}), NativeMsgSuccessOK)
}

// register registers an object without a name (the RTI assigns one) and returns the handle.
func (e *clause6Env) register(t *testing.T, c *val4TestConn) common.ObjectInstanceHandle {
	t.Helper()
	hdr, body := c.request(NativeMsgRegisterObject, common.FlagNativeSSZ,
		mustMarshal(t, common.RegisterObjectInstancePayload{ClassHandle: e.class}))
	if hdr.MsgType != NativeMsgSuccessOK || len(body) != 4 {
		t.Fatalf("6.8: response type %d with %d bytes", hdr.MsgType, len(body))
	}
	return common.ObjectInstanceHandle(binary.LittleEndian.Uint32(body))
}

// Clause: IEEE 1516.1-2010 6.8 (Register Object Instance).
func TestVAL4Exceptions_RegisterObjectInstance(t *testing.T) {
	e := newClause6Env(t)
	ok := mustMarshal(t, common.RegisterObjectInstancePayload{ClassHandle: e.class})
	e.notMember(t, "6.8", NativeMsgRegisterObject, ok)
	e.a.expectException("6.8 malformed payload", NativeMsgRegisterObject, common.FlagNativeSSZ, malformedPayload, common.ExcRTIinternalError)
	e.a.expectException("6.8 class 0", NativeMsgRegisterObject, common.FlagNativeSSZ,
		mustMarshal(t, common.RegisterObjectInstancePayload{}), common.ExcObjectClassNotDefined)
	e.a.expectException("6.8 undefined class", NativeMsgRegisterObject, common.FlagNativeSSZ,
		mustMarshal(t, common.RegisterObjectInstancePayload{ClassHandle: undefinedObjectClass}), common.ExcObjectClassNotDefined)
	e.a.expectException("6.8 unpublished class", NativeMsgRegisterObject, common.FlagNativeSSZ, ok, common.ExcObjectClassNotPublished)
	e.publishClass(t, e.a)
	e.register(t, e.a)
}

// Clause: IEEE 1516.1-2010 6.14 (Delete Object Instance).
func TestVAL4Exceptions_DeleteObjectInstance(t *testing.T) {
	e := newClause6Env(t)
	e.publishClass(t, e.a)
	obj := e.register(t, e.a)
	ok := mustMarshal(t, common.DeleteObjectInstancePayload{ObjectHandle: obj})
	e.notMember(t, "6.14", NativeMsgDeleteObjectInstance, ok)
	e.a.expectException("6.14 malformed payload", NativeMsgDeleteObjectInstance, common.FlagNativeSSZ, malformedPayload, common.ExcRTIinternalError)
	e.a.expectException("6.14 unknown object", NativeMsgDeleteObjectInstance, common.FlagNativeSSZ,
		mustMarshal(t, common.DeleteObjectInstancePayload{ObjectHandle: 999999}), common.ExcObjectInstanceNotKnown)
	e.b.expectException("6.14 without delete privilege", NativeMsgDeleteObjectInstance, common.FlagNativeSSZ, ok, common.ExcDeletePrivilegeNotHeld)
	e.a.expectType("6.14", NativeMsgDeleteObjectInstance, ok, NativeMsgSuccessOK)
}

// Clause: IEEE 1516.1-2010 6.10 (Update Attribute Values).
func TestVAL4Exceptions_UpdateAttributeValues(t *testing.T) {
	e := newClause6Env(t)
	e.publishClass(t, e.a)
	obj := e.register(t, e.a)
	ok := mustMarshal(t, common.UpdateAttributesPayload{ObjectHandle: obj, Attributes: map[common.AttributeHandle][]byte{e.attrX: {1}}})
	e.notMember(t, "6.10", NativeMsgUpdateAttributes, ok)
	e.a.expectException("6.10 malformed payload", NativeMsgUpdateAttributes, common.FlagNativeSSZ, malformedPayload, common.ExcRTIinternalError)
	e.a.expectException("6.10 unknown object", NativeMsgUpdateAttributes, common.FlagNativeSSZ,
		mustMarshal(t, common.UpdateAttributesPayload{ObjectHandle: 999999, Attributes: map[common.AttributeHandle][]byte{e.attrX: {1}}}),
		common.ExcObjectInstanceNotKnown)
	e.b.expectException("6.10 attribute of another federate", NativeMsgUpdateAttributes, common.FlagNativeSSZ, ok, common.ExcAttributeNotOwned)
	e.a.expectType("6.10", NativeMsgUpdateAttributes, ok, NativeMsgSuccessOK)
}

// Clause: IEEE 1516.1-2010 6.12 (Send Interaction).
func TestVAL4Exceptions_SendInteraction(t *testing.T) {
	e := newClause6Env(t)
	ok := mustMarshal(t, common.SendInteractionPayload{ClassHandle: e.inter, Parameters: map[common.ParameterHandle][]byte{e.param: {1}}})
	e.notMember(t, "6.12", NativeMsgSendInteraction, ok)
	e.a.expectException("6.12 malformed payload", NativeMsgSendInteraction, common.FlagNativeSSZ, malformedPayload, common.ExcRTIinternalError)
	e.a.expectException("6.12 undefined class", NativeMsgSendInteraction, common.FlagNativeSSZ,
		mustMarshal(t, common.SendInteractionPayload{ClassHandle: undefinedInteractionClass}), common.ExcInteractionClassNotDefined)
	e.a.expectException("6.12 unpublished class", NativeMsgSendInteraction, common.FlagNativeSSZ, ok, common.ExcInteractionClassNotPublished)
	e.a.expectType("5.4", NativeMsgPublishInteractionClass, mustMarshal(t, common.InteractionClassPayload{ClassHandle: e.inter}), NativeMsgSuccessOK)
	e.a.expectType("6.12", NativeMsgSendInteraction, ok, NativeMsgSuccessOK)
}

// Clause: IEEE 1516.1-2010 7.2 (Unconditional Attribute Ownership Divestiture).
func TestVAL4Exceptions_UnconditionalAttributeOwnershipDivestiture(t *testing.T) {
	e := newClause6Env(t)
	e.publishClass(t, e.a)
	obj := e.register(t, e.a)
	ok := mustMarshal(t, common.DivestOwnershipPayload{ObjectHandle: uint32(obj), Attributes: []uint32{uint32(e.attrX)}})
	e.notMember(t, "7.2", NativeMsgDivestOwnership, ok)
	e.a.expectException("7.2 malformed payload", NativeMsgDivestOwnership, common.FlagNativeSSZ, malformedPayload, common.ExcRTIinternalError)
	e.b.expectException("7.2 attribute of another federate", NativeMsgDivestOwnership, common.FlagNativeSSZ, ok, common.ExcAttributeNotOwned)
	e.a.expectType("7.2", NativeMsgDivestOwnership, ok, NativeMsgSuccessOK)
}

// Clause: IEEE 1516.1-2010 7.8 (Attribute Ownership Acquisition).
func TestVAL4Exceptions_AttributeOwnershipAcquisition(t *testing.T) {
	e := newClause6Env(t)
	e.publishClass(t, e.a)
	obj := e.register(t, e.a)
	ok := mustMarshal(t, common.AcquireOwnershipPayload{ObjectHandle: uint32(obj), Attributes: []uint32{uint32(e.attrX)}})
	e.notMember(t, "7.8", NativeMsgAcquireOwnership, ok)
	e.a.expectException("7.8 malformed payload", NativeMsgAcquireOwnership, common.FlagNativeSSZ, malformedPayload, common.ExcRTIinternalError)
	e.a.expectType("7.2", NativeMsgDivestOwnership, mustMarshal(t, common.DivestOwnershipPayload{ObjectHandle: uint32(obj), Attributes: []uint32{uint32(e.attrX)}}), NativeMsgSuccessOK)
	e.publishClass(t, e.b)
	e.b.expectType("7.8", NativeMsgAcquireOwnership, ok, NativeMsgSuccessOK)
}

// Clause: IEEE 1516.1-2010 7.17 (Query Attribute Ownership).
func TestVAL4Exceptions_QueryAttributeOwnership(t *testing.T) {
	e := newClause6Env(t)
	e.publishClass(t, e.a)
	obj := e.register(t, e.a)
	ok := mustMarshal(t, common.QueryOwnershipPayload{ObjectHandle: uint32(obj), AttributeHandle: uint32(e.attrX)})
	e.notMember(t, "7.17", NativeMsgQueryAttributeOwnership, ok)
	e.a.expectException("7.17 malformed payload", NativeMsgQueryAttributeOwnership, common.FlagNativeSSZ, malformedPayload, common.ExcRTIinternalError)
	e.a.expectType("7.17", NativeMsgQueryAttributeOwnership, ok, NativeMsgAttributeOwnershipResponse)
}
