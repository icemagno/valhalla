//go:build conformance_pending

package crc

// Quarantine (6.6): pre-existing divergences of clause 5 found by the confirmation of T0.4.3 (TM-058).

import (
	"testing"

	"github.com/icemagno/valhalla/pkg/common"
)

// Clause: IEEE 1516.1-2010 5.6 (only the values of the subscribed attributes are provided to the subscriber)
// Target: Sprint 4
func TestVAL4Pending_Subscribe_ReflectsOnlySubscribedAttributes(t *testing.T) {
	e := newVAL4DeclEnv(t)
	e.subscribe(e.b, true, e.attrX)
	e.publish(e.a, e.attrX, e.attrY)
	obj := e.registerAt(e.a)
	e.expectDiscover("5.6 discover", e.b, obj)
	e.update(e.a, obj, e.attrX, e.attrY)
	e.expectReflect("5.6 only the subscribed attribute", e.b, obj, e.attrX)
}

// Clause: IEEE 1516.1-2010 5.6 (a passive subscription is still a subscription: it only changes the
// advisories of 5.10 and 5.11, which the CRC does not implement, so discovery and reflection go on;
// Active=false is the passive indicator of the VAL4, TM-058)
// Target: Sprint 4
func TestVAL4Pending_SubscribeObjectClassPassively_DiscoversAndReflects(t *testing.T) {
	e := newVAL4DeclEnv(t)
	e.subscribe(e.b, false, e.attrX)
	e.publish(e.a, e.attrX)
	obj := e.registerAt(e.a)
	e.expectDiscover("5.6 passive: discover", e.b, obj)
	e.update(e.a, obj, e.attrX)
	e.expectReflect("5.6 passive: reflect", e.b, obj, e.attrX)
}

// Clause: IEEE 1516.1-2010 5.8 (a passive subscription only changes the advisories of 5.12 and 5.13, which
// the CRC does not implement, so the interactions are still received; Active=false is the passive indicator
// of the VAL4, TM-058)
// Target: Sprint 4
func TestVAL4Pending_SubscribeInteractionClassPassively_Receives(t *testing.T) {
	e := newVAL4DeclEnv(t)
	e.a.expectType("5.4", NativeMsgPublishInteractionClass, mustMarshal(t, common.InteractionClassPayload{ClassHandle: e.inter}), NativeMsgSuccessOK)
	e.b.expectType("5.8 passive", NativeMsgSubscribeInteractionClass,
		mustMarshal(t, common.SubscribeInteractionClassPayload{ClassHandle: e.inter, Active: false}), NativeMsgSuccessOK)
	e.sendAt(e.a, e.inter, e.param)
	e.expectReceive("5.8 passive: receive", e.b, e.inter)
}

// Clause: IEEE 1516.1-2010 5.3 (the federate loses ownership of the instance attributes whose class
// attributes it unpublishes; 5.3.4 e), observed through 7.17 (Query Attribute Ownership) by another
// federate that knows the instance: the attribute must no longer be owned by A
// Target: Sprint 4
func TestVAL4Pending_UnpublishObjectClass_OwnershipReleased(t *testing.T) {
	e := newVAL4DeclEnv(t)
	e.subscribe(e.b, true, e.attrX)
	e.publish(e.a, e.attrX)
	obj := e.registerAt(e.a)
	e.expectDiscover("5.6 discover", e.b, obj)
	e.a.expectType("5.3", NativeMsgUnpublishObjectClass, mustMarshal(t, common.PublishObjectClassPayload{ClassHandle: e.class}), NativeMsgSuccessOK)
	hdr, body := e.b.request(NativeMsgQueryAttributeOwnership, common.FlagNativeSSZ,
		mustMarshal(t, common.QueryOwnershipPayload{ObjectHandle: uint32(obj), AttributeHandle: uint32(e.attrX)}))
	if hdr.MsgType != NativeMsgAttributeOwnershipResponse {
		t.Fatalf("7.17: response type %d, want %d", hdr.MsgType, NativeMsgAttributeOwnershipResponse)
	}
	var r common.QueryOwnershipResponsePayload
	if err := r.UnmarshalBinary(body); err != nil {
		t.Fatalf("7.17 payload: %v", err)
	}
	if r.IsOwned {
		t.Fatalf("5.3.4 e: attribute %d of object %d still owned by federate %d after the unpublish", e.attrX, obj, r.OwnerHandle)
	}
}
