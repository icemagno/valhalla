package crc

// Confirmation of clause 5 (T0.4.3), only through the wire: the tests use the val4TestConn client, resolve
// the handles with the clause 10 lookups and check only what a client observes (responses, exceptions,
// notifications). The exceptions of each service are already confirmed by native_exceptions_clause5_test.go
// (cited in TM-058, not repeated here).
//
// Proving that a notification did not arrive: federate B subscribes to the sentinel interaction J, and A
// sends J after the action under test; the next notification at B must be J (val4DeclEnv.sentinel).

import (
	"encoding/binary"
	"testing"

	"github.com/icemagno/valhalla/pkg/common"
)

// Inline FOM: class A (attributes x and y), interaction I (parameter p) and the sentinel interaction J
// (parameter q).
const declarationFOM = `<objectModel>` +
	`<objects><objectClass><name>HLAobjectRoot</name><objectClass><name>A</name>` +
	`<attribute><name>x</name><dataType>HLAinteger32BE</dataType></attribute>` +
	`<attribute><name>y</name><dataType>HLAinteger32BE</dataType></attribute>` +
	`</objectClass></objectClass></objects>` +
	`<interactions><interactionClass><name>HLAinteractionRoot</name>` +
	`<interactionClass><name>I</name><parameter><name>p</name><dataType>HLAinteger32BE</dataType></parameter></interactionClass>` +
	`<interactionClass><name>J</name><parameter><name>q</name><dataType>HLAinteger32BE</dataType></parameter></interactionClass>` +
	`</interactionClass></interactions>` +
	`</objectModel>`

const declarationFederation = "Clause5Decl"

type val4DeclEnv struct {
	t            *testing.T
	a, b         *val4TestConn // A produces, B observes; both joined
	class        common.ObjectClassHandle
	attrX, attrY common.AttributeHandle
	inter, sent  common.InteractionClassHandle // I and the sentinel J
	param, sentQ common.ParameterHandle
	fedA, fedB   uint32 // federate handles returned by the joins
}

// lookup sends a clause 10 handle lookup and returns the handle of the response.
func (c *val4TestConn) lookup(clause string, msgType, respType uint8, payload []byte) int32 {
	c.t.Helper()
	hdr, body := c.request(msgType, common.FlagNativeSSZ, payload)
	if hdr.MsgType != respType {
		c.t.Fatalf("%s: response type %d, want %d", clause, hdr.MsgType, respType)
	}
	var h common.HandleResponsePayload
	if err := h.UnmarshalBinary(body); err != nil {
		c.t.Fatalf("%s: handle payload: %v", clause, err)
	}
	return h.Handle
}

// newVAL4DeclEnv creates the federation with the inline FOM, joins A and B, resolves the handles through
// the wire and prepares the sentinel: A publishes J and B subscribes to it.
func newVAL4DeclEnv(t *testing.T) *val4DeclEnv { return newVAL4DeclEnvWithFOM(t, declarationFOM) }

// newVAL4DeclEnvWithFOM is newVAL4DeclEnv with another FOM, which must define A (x, y), I (p) and J (q).
func newVAL4DeclEnvWithFOM(t *testing.T, fom string) *val4DeclEnv {
	t.Helper()
	srv := newVAL4TestServer(t)
	a := dialVAL4Test(t, srv)
	a.expectType("4.5", NativeMsgCreateFederation,
		mustMarshal(t, common.FederationExecutionPayload{FederationName: declarationFederation, FOMModules: []string{fom}}), NativeMsgSuccessOK)
	fedA := a.joinVAL4(declarationFederation, "A")
	b := dialVAL4Test(t, srv)
	fedB := b.joinVAL4(declarationFederation, "B")

	e := &val4DeclEnv{t: t, a: a, b: b, fedA: fedA, fedB: fedB}
	e.class = common.ObjectClassHandle(a.lookup("10.6", common.NativeMsgGetObjectClassHandle, common.NativeMsgGetObjectClassHandleResp,
		mustMarshal(t, common.GetObjectClassHandlePayload{ClassName: "A"})))
	attr := func(name string) common.AttributeHandle {
		return common.AttributeHandle(a.lookup("10.11", common.NativeMsgGetAttributeHandle, common.NativeMsgGetAttributeHandleResp,
			mustMarshal(t, common.GetAttributeHandlePayload{ClassHandle: int32(e.class), AttributeName: name})))
	}
	e.attrX, e.attrY = attr("x"), attr("y")
	interaction := func(name, param string) (common.InteractionClassHandle, common.ParameterHandle) {
		ic := common.InteractionClassHandle(a.lookup("10.15", common.NativeMsgGetInteractionClassHandle, common.NativeMsgGetInteractionClassHandleResp,
			mustMarshal(t, common.GetInteractionClassHandlePayload{InteractionName: name})))
		p := common.ParameterHandle(a.lookup("10.17", common.NativeMsgGetParameterHandle, common.NativeMsgGetParameterHandleResp,
			mustMarshal(t, common.GetParameterHandlePayload{InteractionHandle: int32(ic), ParameterName: param})))
		return ic, p
	}
	e.inter, e.param = interaction("I", "p")
	e.sent, e.sentQ = interaction("J", "q")

	a.expectType("5.4 sentinel", NativeMsgPublishInteractionClass, mustMarshal(t, common.InteractionClassPayload{ClassHandle: e.sent}), NativeMsgSuccessOK)
	b.expectType("5.8 sentinel", NativeMsgSubscribeInteractionClass,
		mustMarshal(t, common.SubscribeInteractionClassPayload{ClassHandle: e.sent, Active: true}), NativeMsgSuccessOK)
	return e
}

// publish publishes the attributes of class A at c (5.2).
func (e *val4DeclEnv) publish(c *val4TestConn, hs ...common.AttributeHandle) {
	e.t.Helper()
	c.expectType("5.2", NativeMsgPublishObjectClass,
		mustMarshal(e.t, common.PublishObjectClassPayload{ClassHandle: e.class, AttributeHandles: hs}), NativeMsgSuccessOK)
}

// subscribe subscribes c to the attributes of class A (5.6), actively or passively.
func (e *val4DeclEnv) subscribe(c *val4TestConn, active bool, hs ...common.AttributeHandle) {
	e.t.Helper()
	c.expectType("5.6", NativeMsgSubscribeObjectClassAttrs,
		mustMarshal(e.t, common.SubscribeObjectClassPayload{ClassHandle: e.class, AttributeHandles: hs, Active: active}), NativeMsgSuccessOK)
}

// registerAt registers an instance of A at c and returns its handle (6.8).
func (e *val4DeclEnv) registerAt(c *val4TestConn) common.ObjectInstanceHandle {
	e.t.Helper()
	hdr, body := c.request(NativeMsgRegisterObject, common.FlagNativeSSZ, mustMarshal(e.t, common.RegisterObjectInstancePayload{ClassHandle: e.class}))
	if hdr.MsgType != NativeMsgSuccessOK || len(body) != 4 {
		e.t.Fatalf("6.8: response type %d with %d bytes", hdr.MsgType, len(body))
	}
	return common.ObjectInstanceHandle(binary.LittleEndian.Uint32(body))
}

func (e *val4DeclEnv) updatePayload(obj common.ObjectInstanceHandle, hs ...common.AttributeHandle) []byte {
	values := make(map[common.AttributeHandle][]byte, len(hs))
	for i, h := range hs {
		values[h] = []byte{byte(i + 1)}
	}
	return mustMarshal(e.t, common.UpdateAttributesPayload{ObjectHandle: obj, Attributes: values})
}

// update updates the attributes of obj at c and requires success (6.10).
func (e *val4DeclEnv) update(c *val4TestConn, obj common.ObjectInstanceHandle, hs ...common.AttributeHandle) {
	e.t.Helper()
	c.expectType("6.10", NativeMsgUpdateAttributes, e.updatePayload(obj, hs...), NativeMsgSuccessOK)
}

// expectDiscover requires that the next notification at c is the discovery of obj as an instance of A.
func (e *val4DeclEnv) expectDiscover(clause string, c *val4TestConn, obj common.ObjectInstanceHandle) {
	e.t.Helper()
	var d common.DiscoverObjectInstancePayload
	if err := d.UnmarshalBinary(c.expectNotification(clause, NativeMsgDiscoverObject)); err != nil {
		e.t.Fatalf("%s: discover payload: %v", clause, err)
	}
	if d.ObjectHandle != obj || d.ClassHandle != e.class {
		e.t.Fatalf("%s: discovered object %d of class %d, want %d of class %d", clause, d.ObjectHandle, d.ClassHandle, obj, e.class)
	}
}

// expectReflect requires that the next notification at c reflects exactly the given attributes of obj.
func (e *val4DeclEnv) expectReflect(clause string, c *val4TestConn, obj common.ObjectInstanceHandle, want ...common.AttributeHandle) {
	e.t.Helper()
	var r common.UpdateAttributesPayload
	if err := r.UnmarshalBinary(c.expectNotification(clause, NativeMsgReflectAttributes)); err != nil {
		e.t.Fatalf("%s: reflect payload: %v", clause, err)
	}
	if r.ObjectHandle != obj || len(r.Attributes) != len(want) {
		e.t.Fatalf("%s: reflected object %d with attributes %v, want object %d with exactly %v", clause, r.ObjectHandle, r.Attributes, obj, want)
	}
	for _, h := range want {
		if _, ok := r.Attributes[h]; !ok {
			e.t.Fatalf("%s: attribute %d missing from the reflection %v", clause, h, r.Attributes)
		}
	}
}

// expectReceive requires that the next notification at c is an interaction of the given class.
func (e *val4DeclEnv) expectReceive(clause string, c *val4TestConn, class common.InteractionClassHandle) common.SendInteractionPayload {
	e.t.Helper()
	var r common.SendInteractionPayload
	if err := r.UnmarshalBinary(c.expectNotification(clause, NativeMsgReceiveInteraction)); err != nil {
		e.t.Fatalf("%s: receive payload: %v", clause, err)
	}
	if r.ClassHandle != class {
		e.t.Fatalf("%s: received interaction class %d, want %d", clause, r.ClassHandle, class)
	}
	return r
}

// sendAt sends an interaction of the class with one parameter at c and requires success (6.12).
func (e *val4DeclEnv) sendAt(c *val4TestConn, class common.InteractionClassHandle, param common.ParameterHandle) {
	e.t.Helper()
	c.expectType("6.12", NativeMsgSendInteraction,
		mustMarshal(e.t, common.SendInteractionPayload{ClassHandle: class, Parameters: map[common.ParameterHandle][]byte{param: {7}}}), NativeMsgSuccessOK)
}

// sentinel sends J from A and requires it to be the next notification at B: nothing else reached B in
// between.
func (e *val4DeclEnv) sentinel(clause string) {
	e.t.Helper()
	e.sendAt(e.a, e.sent, e.sentQ)
	e.expectReceive(clause+": the sentinel must be the next notification", e.b, e.sent)
}

// Clause: IEEE 1516.1-2010 5.2 (each use adds to the previous publications of the class; the registering
// federate owns the instance attributes it publishes at registration, so it may update only those)
func TestVAL4_Publish_AddsToPreviousPublications(t *testing.T) {
	e := newVAL4DeclEnv(t)
	e.publish(e.a, e.attrX)
	first := e.registerAt(e.a)
	e.a.expectException("5.2 attribute not published at registration", NativeMsgUpdateAttributes, common.FlagNativeSSZ,
		e.updatePayload(first, e.attrY), common.ExcAttributeNotOwned)
	e.publish(e.a, e.attrY)
	second := e.registerAt(e.a)
	e.update(e.a, second, e.attrX, e.attrY)
}

// Clause: IEEE 1516.1-2010 5.2 (an empty set adds no publication; 5.2.4 b: instances may be registered only
// with at least one published attribute)
func TestVAL4_Publish_EmptySetAddsNothing(t *testing.T) {
	e := newVAL4DeclEnv(t)
	e.publish(e.a)
	e.a.expectException("5.2 empty set", NativeMsgRegisterObject, common.FlagNativeSSZ,
		mustMarshal(t, common.RegisterObjectInstancePayload{ClassHandle: e.class}), common.ExcObjectClassNotPublished)
}

// Clause: IEEE 1516.1-2010 5.3 (without the optional set the whole class is unpublished; 5.3.4 c and d: no
// attribute stays published and no instance can be registered)
func TestVAL4_UnpublishObjectClass_NoRegistration(t *testing.T) {
	e := newVAL4DeclEnv(t)
	e.publish(e.a, e.attrX, e.attrY)
	e.registerAt(e.a)
	e.a.expectType("5.3", NativeMsgUnpublishObjectClass, mustMarshal(t, common.PublishObjectClassPayload{ClassHandle: e.class}), NativeMsgSuccessOK)
	e.a.expectException("5.3.4 d", NativeMsgRegisterObject, common.FlagNativeSSZ,
		mustMarshal(t, common.RegisterObjectInstancePayload{ClassHandle: e.class}), common.ExcObjectClassNotPublished)
}

// Clause: IEEE 1516.1-2010 5.6 (the subscriber discovers instances of the subscribed class and receives the
// values of the subscribed attributes). An update that also carries unsubscribed attributes is a divergence
// in quarantine (TestVAL4Pending_Subscribe_ReflectsOnlySubscribedAttributes, TM-058).
func TestVAL4_Subscribe_DiscoverAndReflect(t *testing.T) {
	e := newVAL4DeclEnv(t)
	e.subscribe(e.b, true, e.attrX)
	e.publish(e.a, e.attrX, e.attrY)
	obj := e.registerAt(e.a)
	e.expectDiscover("5.6 discover", e.b, obj)
	e.update(e.a, obj, e.attrX)
	e.expectReflect("5.6 reflect", e.b, obj, e.attrX)
}

// Clause: IEEE 1516.1-2010 5.6 (each use adds to the previous subscriptions of the class)
func TestVAL4_Subscribe_AddsToPreviousSubscriptions(t *testing.T) {
	e := newVAL4DeclEnv(t)
	e.subscribe(e.b, true, e.attrX)
	e.subscribe(e.b, true, e.attrY)
	e.publish(e.a, e.attrX, e.attrY)
	obj := e.registerAt(e.a)
	e.expectDiscover("5.6 discover", e.b, obj)
	// One attribute per update: the reflection of each proves its own subscription (an update with both
	// would reach B through either subscription, TestVAL4Pending_Subscribe_ReflectsOnlySubscribedAttributes).
	e.update(e.a, obj, e.attrX)
	e.expectReflect("5.6 first subscription", e.b, obj, e.attrX)
	e.update(e.a, obj, e.attrY)
	e.expectReflect("5.6 second subscription", e.b, obj, e.attrY)
}

// Clause: IEEE 1516.1-2010 5.6 (an empty set adds no subscription: nothing is discovered)
func TestVAL4_Subscribe_EmptySetAddsNothing(t *testing.T) {
	e := newVAL4DeclEnv(t)
	e.subscribe(e.b, true)
	e.publish(e.a, e.attrX)
	e.registerAt(e.a)
	e.sentinel("5.6 empty set: no discovery")
}

// Clause: IEEE 1516.1-2010 5.7 (without the optional set the whole class is unsubscribed; 5.7.4 c and d: no
// later discovery and no later reflection)
func TestVAL4_UnsubscribeObjectClass_NoDiscoverNoReflect(t *testing.T) {
	e := newVAL4DeclEnv(t)
	e.subscribe(e.b, true, e.attrX)
	e.publish(e.a, e.attrX)
	known := e.registerAt(e.a)
	e.expectDiscover("5.6 discover", e.b, known)
	e.b.expectType("5.7", NativeMsgUnsubscribeObjectClass, mustMarshal(t, common.PublishObjectClassPayload{ClassHandle: e.class}), NativeMsgSuccessOK)
	e.update(e.a, known, e.attrX)
	e.registerAt(e.a)
	e.sentinel("5.7.4 c and d: no reflection and no discovery")
}

// Clause: IEEE 1516.1-2010 5.4 (the federate may send interactions of a published class)
// Clause: IEEE 1516.1-2010 5.5 (after unpublishing, it may not send them)
func TestVAL4_UnpublishInteractionClass_NoSend(t *testing.T) {
	e := newVAL4DeclEnv(t)
	payload := mustMarshal(t, common.InteractionClassPayload{ClassHandle: e.inter})
	e.a.expectType("5.4", NativeMsgPublishInteractionClass, payload, NativeMsgSuccessOK)
	e.sendAt(e.a, e.inter, e.param)
	e.a.expectType("5.5", NativeMsgUnpublishInteractionClass, payload, NativeMsgSuccessOK)
	e.a.expectException("5.5.4 a", NativeMsgSendInteraction, common.FlagNativeSSZ,
		mustMarshal(t, common.SendInteractionPayload{ClassHandle: e.inter, Parameters: map[common.ParameterHandle][]byte{e.param: {7}}}),
		common.ExcInteractionClassNotPublished)
}

// Clause: IEEE 1516.1-2010 5.8 (the subscriber receives the interactions of the class, with the parameters)
func TestVAL4_SubscribeInteractionClass_Received(t *testing.T) {
	e := newVAL4DeclEnv(t)
	e.a.expectType("5.4", NativeMsgPublishInteractionClass, mustMarshal(t, common.InteractionClassPayload{ClassHandle: e.inter}), NativeMsgSuccessOK)
	e.b.expectType("5.8", NativeMsgSubscribeInteractionClass,
		mustMarshal(t, common.SubscribeInteractionClassPayload{ClassHandle: e.inter, Active: true}), NativeMsgSuccessOK)
	e.sendAt(e.a, e.inter, e.param)
	got := e.expectReceive("5.8 receive", e.b, e.inter)
	if v, ok := got.Parameters[e.param]; !ok || len(v) != 1 || v[0] != 7 {
		t.Fatalf("5.8: parameters %v, want parameter %d with value [7]", got.Parameters, e.param)
	}
}

// Clause: IEEE 1516.1-2010 5.9 (after unsubscribing, the interactions of the class are not delivered)
func TestVAL4_UnsubscribeInteractionClass_NotReceived(t *testing.T) {
	e := newVAL4DeclEnv(t)
	e.a.expectType("5.4", NativeMsgPublishInteractionClass, mustMarshal(t, common.InteractionClassPayload{ClassHandle: e.inter}), NativeMsgSuccessOK)
	e.b.expectType("5.8", NativeMsgSubscribeInteractionClass,
		mustMarshal(t, common.SubscribeInteractionClassPayload{ClassHandle: e.inter, Active: true}), NativeMsgSuccessOK)
	e.b.expectType("5.9", NativeMsgUnsubscribeInteractionClass, mustMarshal(t, common.InteractionClassPayload{ClassHandle: e.inter}), NativeMsgSuccessOK)
	e.sendAt(e.a, e.inter, e.param)
	e.sentinel("5.9.4 a: no interaction of the unsubscribed class")
}

// Clause: IEEE 1516.1-2010 5.3 (after unpublishing, the federate can no longer update the instance attributes
// of the unpublished class attributes; 5.3.4 e). The release of ownership seen by other federates is a
// divergence in quarantine (TestVAL4Pending_UnpublishObjectClass_OwnershipReleased, TM-058).
func TestVAL4_UnpublishObjectClass_NoLongerUpdates(t *testing.T) {
	e := newVAL4DeclEnv(t)
	e.publish(e.a, e.attrX, e.attrY)
	obj := e.registerAt(e.a)
	e.a.expectType("5.3", NativeMsgUnpublishObjectClass, mustMarshal(t, common.PublishObjectClassPayload{ClassHandle: e.class}), NativeMsgSuccessOK)
	e.a.expectException("5.3.4 e", NativeMsgUpdateAttributes, common.FlagNativeSSZ, e.updatePayload(obj, e.attrX), common.ExcAttributeNotOwned)
}
