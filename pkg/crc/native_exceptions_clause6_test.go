package crc

// Respostas de erro do VAL4 nos serviços de objetos (cláusula 6) e de ownership tratados em
// native_dispatch_object.go (cláusula 7) (T0.4.0.5, TM-020): cada envio leva a exceção declarada no
// throws do serviço, ou RTIinternalError.

import (
	"encoding/binary"
	"testing"

	"github.com/icemagno/valhalla/pkg/common"
)

// FOM inline mínimo: classe A (atributos x e y) e interação I (parâmetro p).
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
	a, b         *val4TestConn // federados A e B, ambos com join
	class        common.ObjectClassHandle
	attrX, attrY common.AttributeHandle
	inter        common.InteractionClassHandle
	param        common.ParameterHandle
}

// newClause6Env cria a federação com o FOM inline, faz o join de A e de B e resolve os handles.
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

	fed, ok := srv.fedManager.GetFederation(clause6Federation)
	if !ok {
		t.Fatal("federação não encontrada")
	}
	omt := fed.OMT()
	cls, ok := omt.GetObjectClassByName("A")
	if !ok {
		t.Fatal("classe A não carregada")
	}
	x, err := omt.ResolveAttributeByName(cls.Handle, "x")
	if err != nil {
		t.Fatalf("atributo x: %v", err)
	}
	y, err := omt.ResolveAttributeByName(cls.Handle, "y")
	if err != nil {
		t.Fatalf("atributo y: %v", err)
	}
	inter, err := omt.ResolveInteractionClass("I")
	if err != nil {
		t.Fatalf("interação I: %v", err)
	}
	p, err := omt.ResolveParameterByName(inter.Handle, "p")
	if err != nil {
		t.Fatalf("parâmetro p: %v", err)
	}
	return &clause6Env{srv: srv, a: a, b: b, class: cls.Handle, attrX: x.Handle, attrY: y.Handle, inter: inter.Handle, param: p.Handle}
}

// notMember confere FederateNotExecutionMember numa conexão nova, sem join.
func (e *clause6Env) notMember(t *testing.T, clause string, msgType uint8, payload []byte) {
	t.Helper()
	dialVAL4Test(t, e.srv).expectException(clause+" não membro", msgType, common.FlagNativeSSZ, payload, common.ExcFederateNotExecutionMember)
}

func (e *clause6Env) publishClass(t *testing.T, c *val4TestConn) {
	t.Helper()
	c.expectType("5.2", NativeMsgPublishObjectClass,
		mustMarshal(t, common.PublishObjectClassPayload{ClassHandle: e.class, AttributeHandles: []common.AttributeHandle{e.attrX, e.attrY}}), NativeMsgSuccessOK)
}

// register registra um objeto sem nome (o RTI atribui) e devolve o handle.
func (e *clause6Env) register(t *testing.T, c *val4TestConn) common.ObjectInstanceHandle {
	t.Helper()
	hdr, body := c.request(NativeMsgRegisterObject, common.FlagNativeSSZ,
		mustMarshal(t, common.RegisterObjectInstancePayload{ClassHandle: e.class}))
	if hdr.MsgType != NativeMsgSuccessOK || len(body) != 4 {
		t.Fatalf("6.8: resposta tipo %d com %d bytes", hdr.MsgType, len(body))
	}
	return common.ObjectInstanceHandle(binary.LittleEndian.Uint32(body))
}

// Cláusula: IEEE 1516.1-2010 6.8 (Register Object Instance).
func TestVAL4Exceptions_RegisterObjectInstance(t *testing.T) {
	e := newClause6Env(t)
	ok := mustMarshal(t, common.RegisterObjectInstancePayload{ClassHandle: e.class})
	e.notMember(t, "6.8", NativeMsgRegisterObject, ok)
	e.a.expectException("6.8 payload malformado", NativeMsgRegisterObject, common.FlagNativeSSZ, malformedPayload, common.ExcRTIinternalError)
	e.a.expectException("6.8 classe 0", NativeMsgRegisterObject, common.FlagNativeSSZ,
		mustMarshal(t, common.RegisterObjectInstancePayload{}), common.ExcObjectClassNotDefined)
	e.a.expectException("6.8 classe não definida", NativeMsgRegisterObject, common.FlagNativeSSZ,
		mustMarshal(t, common.RegisterObjectInstancePayload{ClassHandle: undefinedObjectClass}), common.ExcObjectClassNotDefined)
	e.a.expectException("6.8 classe não publicada", NativeMsgRegisterObject, common.FlagNativeSSZ, ok, common.ExcObjectClassNotPublished)
	e.publishClass(t, e.a)
	e.register(t, e.a)
}

// Cláusula: IEEE 1516.1-2010 6.14 (Delete Object Instance).
func TestVAL4Exceptions_DeleteObjectInstance(t *testing.T) {
	e := newClause6Env(t)
	e.publishClass(t, e.a)
	obj := e.register(t, e.a)
	ok := mustMarshal(t, common.DeleteObjectInstancePayload{ObjectHandle: obj})
	e.notMember(t, "6.14", NativeMsgDeleteObjectInstance, ok)
	e.a.expectException("6.14 payload malformado", NativeMsgDeleteObjectInstance, common.FlagNativeSSZ, malformedPayload, common.ExcRTIinternalError)
	e.a.expectException("6.14 objeto desconhecido", NativeMsgDeleteObjectInstance, common.FlagNativeSSZ,
		mustMarshal(t, common.DeleteObjectInstancePayload{ObjectHandle: 999999}), common.ExcObjectInstanceNotKnown)
	e.b.expectException("6.14 sem privilégio de exclusão", NativeMsgDeleteObjectInstance, common.FlagNativeSSZ, ok, common.ExcDeletePrivilegeNotHeld)
	e.a.expectType("6.14", NativeMsgDeleteObjectInstance, ok, NativeMsgSuccessOK)
}

// Cláusula: IEEE 1516.1-2010 6.10 (Update Attribute Values).
func TestVAL4Exceptions_UpdateAttributeValues(t *testing.T) {
	e := newClause6Env(t)
	e.publishClass(t, e.a)
	obj := e.register(t, e.a)
	ok := mustMarshal(t, common.UpdateAttributesPayload{ObjectHandle: obj, Attributes: map[common.AttributeHandle][]byte{e.attrX: {1}}})
	e.notMember(t, "6.10", NativeMsgUpdateAttributes, ok)
	e.a.expectException("6.10 payload malformado", NativeMsgUpdateAttributes, common.FlagNativeSSZ, malformedPayload, common.ExcRTIinternalError)
	e.a.expectException("6.10 objeto desconhecido", NativeMsgUpdateAttributes, common.FlagNativeSSZ,
		mustMarshal(t, common.UpdateAttributesPayload{ObjectHandle: 999999, Attributes: map[common.AttributeHandle][]byte{e.attrX: {1}}}),
		common.ExcObjectInstanceNotKnown)
	e.b.expectException("6.10 atributo de outro federado", NativeMsgUpdateAttributes, common.FlagNativeSSZ, ok, common.ExcAttributeNotOwned)
	e.a.expectType("6.10", NativeMsgUpdateAttributes, ok, NativeMsgSuccessOK)
}

// Cláusula: IEEE 1516.1-2010 6.12 (Send Interaction).
func TestVAL4Exceptions_SendInteraction(t *testing.T) {
	e := newClause6Env(t)
	ok := mustMarshal(t, common.SendInteractionPayload{ClassHandle: e.inter, Parameters: map[common.ParameterHandle][]byte{e.param: {1}}})
	e.notMember(t, "6.12", NativeMsgSendInteraction, ok)
	e.a.expectException("6.12 payload malformado", NativeMsgSendInteraction, common.FlagNativeSSZ, malformedPayload, common.ExcRTIinternalError)
	e.a.expectException("6.12 classe não definida", NativeMsgSendInteraction, common.FlagNativeSSZ,
		mustMarshal(t, common.SendInteractionPayload{ClassHandle: undefinedInteractionClass}), common.ExcInteractionClassNotDefined)
	e.a.expectException("6.12 classe não publicada", NativeMsgSendInteraction, common.FlagNativeSSZ, ok, common.ExcInteractionClassNotPublished)
	e.a.expectType("5.4", NativeMsgPublishInteractionClass, mustMarshal(t, common.InteractionClassPayload{ClassHandle: e.inter}), NativeMsgSuccessOK)
	e.a.expectType("6.12", NativeMsgSendInteraction, ok, NativeMsgSuccessOK)
}

// Cláusula: IEEE 1516.1-2010 7.2 (Unconditional Attribute Ownership Divestiture).
func TestVAL4Exceptions_UnconditionalAttributeOwnershipDivestiture(t *testing.T) {
	e := newClause6Env(t)
	e.publishClass(t, e.a)
	obj := e.register(t, e.a)
	ok := mustMarshal(t, common.DivestOwnershipPayload{ObjectHandle: uint32(obj), Attributes: []uint32{uint32(e.attrX)}})
	e.notMember(t, "7.2", NativeMsgDivestOwnership, ok)
	e.a.expectException("7.2 payload malformado", NativeMsgDivestOwnership, common.FlagNativeSSZ, malformedPayload, common.ExcRTIinternalError)
	e.b.expectException("7.2 atributo de outro federado", NativeMsgDivestOwnership, common.FlagNativeSSZ, ok, common.ExcAttributeNotOwned)
	e.a.expectType("7.2", NativeMsgDivestOwnership, ok, NativeMsgSuccessOK)
}

// Cláusula: IEEE 1516.1-2010 7.8 (Attribute Ownership Acquisition).
func TestVAL4Exceptions_AttributeOwnershipAcquisition(t *testing.T) {
	e := newClause6Env(t)
	e.publishClass(t, e.a)
	obj := e.register(t, e.a)
	ok := mustMarshal(t, common.AcquireOwnershipPayload{ObjectHandle: uint32(obj), Attributes: []uint32{uint32(e.attrX)}})
	e.notMember(t, "7.8", NativeMsgAcquireOwnership, ok)
	e.a.expectException("7.8 payload malformado", NativeMsgAcquireOwnership, common.FlagNativeSSZ, malformedPayload, common.ExcRTIinternalError)
	e.a.expectType("7.2", NativeMsgDivestOwnership, mustMarshal(t, common.DivestOwnershipPayload{ObjectHandle: uint32(obj), Attributes: []uint32{uint32(e.attrX)}}), NativeMsgSuccessOK)
	e.publishClass(t, e.b)
	e.b.expectType("7.8", NativeMsgAcquireOwnership, ok, NativeMsgSuccessOK)
}

// Cláusula: IEEE 1516.1-2010 7.17 (Query Attribute Ownership).
func TestVAL4Exceptions_QueryAttributeOwnership(t *testing.T) {
	e := newClause6Env(t)
	e.publishClass(t, e.a)
	obj := e.register(t, e.a)
	ok := mustMarshal(t, common.QueryOwnershipPayload{ObjectHandle: uint32(obj), AttributeHandle: uint32(e.attrX)})
	e.notMember(t, "7.17", NativeMsgQueryAttributeOwnership, ok)
	e.a.expectException("7.17 payload malformado", NativeMsgQueryAttributeOwnership, common.FlagNativeSSZ, malformedPayload, common.ExcRTIinternalError)
	e.a.expectType("7.17", NativeMsgQueryAttributeOwnership, ok, NativeMsgAttributeOwnershipResponse)
}
