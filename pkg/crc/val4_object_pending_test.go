//go:build conformance_pending

package crc

// Quarantine (6.6): pre-existing divergences of clause 6 found by the confirmation of T0.4.4 (TM-060).

import (
	"testing"

	"github.com/icemagno/valhalla/pkg/common"
)

// Clause: IEEE 1516.1-2010 6.9 (6.9.3 d: a federate discovers an instance only through a subscribed attribute
// owned by another federate; here B subscribes only to y, which nobody owns)
// Target: Sprint 4
func TestVAL4Pending_Discover_RequiresSubscribedAttributeOwnedByAnother(t *testing.T) {
	e := newVAL4ObjectEnv(t)
	e.subscribe(e.b, true, e.attrY)
	e.publish(e.a, e.attrX)
	e.registerAt(e.a)
	e.sentinel("6.9.3 d: no discovery through an unowned attribute")
}

// Clause: IEEE 1516.1-2010 6.9 (6.9.3 d and e: the registering federate knows its own instance and owns its
// attributes, so a later subscription does not make it discover the instance)
// Target: Sprint 4
func TestVAL4Pending_Discover_NotOwnObjects(t *testing.T) {
	e := newVAL4ObjectEnv(t)
	e.enableSentinelAtA()
	e.publish(e.a, e.attrX)
	e.registerAt(e.a)
	e.subscribe(e.a, true, e.attrX)
	e.sentinelAtA("6.9.3 e: no discovery of the own instance")
}

// Clause: IEEE 1516.1-2010 6.9 (6.9.3 e: an instance already known is not discovered again when the federate
// adds subscriptions)
// Target: Sprint 4
func TestVAL4Pending_Discover_KnownObjectNotDiscoveredAgain(t *testing.T) {
	e := newVAL4ObjectEnv(t)
	e.subscribe(e.b, true, e.attrX)
	e.publish(e.a, e.attrX, e.attrY)
	obj := e.registerAt(e.a)
	e.expectDiscover("6.9", e.b, obj)
	e.subscribe(e.b, true, e.attrY)
	e.sentinel("6.9.3 e: no second discovery")
}

// Clause: IEEE 1516.1-2010 5.6 (the discovered class is the registered class if subscribed, otherwise the
// closest subscribed superclass)
// Clause: IEEE 1516.1-2010 6.9
// Target: Sprint 4
func TestVAL4Pending_Discover_ClosestSubscribedSuperclass(t *testing.T) {
	e := newVAL4ObjectEnv(t)
	e.subscribe(e.b, true, e.attrX)
	e.a.expectType("5.2 subclass", NativeMsgPublishObjectClass,
		mustMarshal(t, common.PublishObjectClassPayload{ClassHandle: e.sub, AttributeHandles: []common.AttributeHandle{e.attrX}}), NativeMsgSuccessOK)
	hdr, body := e.a.request(NativeMsgRegisterObject, common.FlagNativeSSZ, mustMarshal(t, common.RegisterObjectInstancePayload{ClassHandle: e.sub}))
	if hdr.MsgType != NativeMsgSuccessOK || len(body) != 4 {
		t.Fatalf("6.8 subclass: response type %d with %d bytes", hdr.MsgType, len(body))
	}
	if d := e.discover("6.9", e.b); d.ClassHandle != e.class {
		t.Fatalf("5.6: discovered class %d, want the subscribed superclass %d (registered class %d)", d.ClassHandle, e.class, e.sub)
	}
}

// Clause: IEEE 1516.1-2010 5.8 (the received class is the sent class if subscribed, otherwise the closest
// subscribed superclass; only the parameters of the received class and its superclasses are received)
// Clause: IEEE 1516.1-2010 6.13
// Target: Sprint 4
func TestVAL4Pending_Receive_ClosestSubscribedSuperclassAndItsParameters(t *testing.T) {
	e := newVAL4ObjectEnv(t)
	e.a.expectType("5.4 subclass", NativeMsgPublishInteractionClass, mustMarshal(t, common.InteractionClassPayload{ClassHandle: e.inter2}), NativeMsgSuccessOK)
	e.b.expectType("5.8", NativeMsgSubscribeInteractionClass,
		mustMarshal(t, common.SubscribeInteractionClassPayload{ClassHandle: e.inter, Active: true}), NativeMsgSuccessOK)
	e.a.expectType("6.12 subclass", NativeMsgSendInteraction,
		mustMarshal(t, common.SendInteractionPayload{ClassHandle: e.inter2, Parameters: map[common.ParameterHandle][]byte{e.param: {1}, e.param2: {2}}}), NativeMsgSuccessOK)
	var r common.SendInteractionPayload
	if err := r.UnmarshalBinary(e.b.expectNotification("6.13", NativeMsgReceiveInteraction)); err != nil {
		t.Fatalf("6.13 payload: %v", err)
	}
	if _, extra := r.Parameters[e.param2]; r.ClassHandle != e.inter || extra || len(r.Parameters) != 1 {
		t.Fatalf("5.8: received class %d with parameters %v, want class %d with only parameter %d", r.ClassHandle, r.Parameters, e.inter, e.param)
	}
}

// Clause: IEEE 1516.1-2010 6.14 (the RTI informs all other federates that know the instance, even one that
// unsubscribed after discovering it)
// Clause: IEEE 1516.1-2010 6.15
// Target: Sprint 4
func TestVAL4Pending_Remove_ReachesFederatesThatKnowTheObject(t *testing.T) {
	e := newVAL4ObjectEnv(t)
	e.subscribe(e.b, true, e.attrX)
	e.publish(e.a, e.attrX)
	obj := e.registerAt(e.a)
	e.expectDiscover("6.9", e.b, obj)
	e.b.expectType("5.7", NativeMsgUnsubscribeObjectClass, mustMarshal(t, common.PublishObjectClassPayload{ClassHandle: e.class}), NativeMsgSuccessOK)
	e.a.expectType("6.14", NativeMsgDeleteObjectInstance, e.deletePayload(obj, "tag-d"), NativeMsgSuccessOK)
	e.expectRemove("6.15 at a federate that knows the instance", e.b, obj, "tag-d")
}

// Clause: IEEE 1516.1-2010 6.10 (only owned instance attributes may be updated: y, published after the
// registration, has no owner, 6.8.4 b; audit3 3.6)
// Target: Sprint 7
func TestVAL4Pending_Update_PublishedButUnownedAttribute(t *testing.T) {
	e := newVAL4ObjectEnv(t)
	e.publish(e.a, e.attrX)
	obj := e.registerAt(e.a)
	e.publish(e.a, e.attrY)
	e.a.expectException("6.10.5 b: unowned attribute", NativeMsgUpdateAttributes, common.FlagNativeSSZ, e.updatePayload(obj, e.attrY), common.ExcAttributeNotOwned)
}
