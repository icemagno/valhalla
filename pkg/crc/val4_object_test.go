package crc

// Confirmation of clause 6 (6.8 to 6.15, T0.4.4), only through the wire: the tests use the val4TestConn
// client, resolve the handles with the clause 10 lookups and check only what a client observes. The
// exceptions already confirmed by native_exceptions_clause6_test.go and the divergences already in
// quarantine (native_object_pending_test.go) are cited in TM-060, not repeated here. Proving that a
// notification did not arrive uses the sentinel interaction J (val4DeclEnv.sentinel, and sentinelAtA below
// for the opposite direction).

import (
	"testing"

	"github.com/icemagno/valhalla/pkg/common"
)

// Inline FOM: class A (x, y) with subclass A2 (z); interaction I (p) with subclass I2 (p2); sentinel J (q).
const objectFOM = `<objectModel>` +
	`<objects><objectClass><name>HLAobjectRoot</name><objectClass><name>A</name>` +
	`<attribute><name>x</name><dataType>HLAinteger32BE</dataType></attribute>` +
	`<attribute><name>y</name><dataType>HLAinteger32BE</dataType></attribute>` +
	`<objectClass><name>A2</name><attribute><name>z</name><dataType>HLAinteger32BE</dataType></attribute></objectClass>` +
	`</objectClass></objectClass></objects>` +
	`<interactions><interactionClass><name>HLAinteractionRoot</name>` +
	`<interactionClass><name>I</name><parameter><name>p</name><dataType>HLAinteger32BE</dataType></parameter>` +
	`<interactionClass><name>I2</name><parameter><name>p2</name><dataType>HLAinteger32BE</dataType></parameter></interactionClass>` +
	`</interactionClass>` +
	`<interactionClass><name>J</name><parameter><name>q</name><dataType>HLAinteger32BE</dataType></parameter></interactionClass>` +
	`</interactionClass></interactions>` +
	`</objectModel>`

type val4ObjectEnv struct {
	*val4DeclEnv
	sub    common.ObjectClassHandle      // A2, subclass of A
	attrZ  common.AttributeHandle        // z of A2
	inter2 common.InteractionClassHandle // I2, subclass of I
	param2 common.ParameterHandle        // p2 of I2
}

func newVAL4ObjectEnv(t *testing.T) *val4ObjectEnv {
	t.Helper()
	d := newVAL4DeclEnvWithFOM(t, objectFOM)
	e := &val4ObjectEnv{val4DeclEnv: d}
	e.sub = common.ObjectClassHandle(d.a.lookup("10.6", common.NativeMsgGetObjectClassHandle, common.NativeMsgGetObjectClassHandleResp,
		mustMarshal(t, common.GetObjectClassHandlePayload{ClassName: "A2"})))
	e.attrZ = common.AttributeHandle(d.a.lookup("10.11", common.NativeMsgGetAttributeHandle, common.NativeMsgGetAttributeHandleResp,
		mustMarshal(t, common.GetAttributeHandlePayload{ClassHandle: int32(e.sub), AttributeName: "z"})))
	e.inter2 = common.InteractionClassHandle(d.a.lookup("10.15", common.NativeMsgGetInteractionClassHandle, common.NativeMsgGetInteractionClassHandleResp,
		mustMarshal(t, common.GetInteractionClassHandlePayload{InteractionName: "I2"})))
	e.param2 = common.ParameterHandle(d.a.lookup("10.17", common.NativeMsgGetParameterHandle, common.NativeMsgGetParameterHandleResp,
		mustMarshal(t, common.GetParameterHandlePayload{InteractionHandle: int32(e.inter2), ParameterName: "p2"})))
	return e
}

// enableSentinelAtA lets B send J to A, so that sentinelAtA can prove that nothing else reached A.
func (e *val4ObjectEnv) enableSentinelAtA() {
	e.t.Helper()
	e.b.expectType("5.4 sentinel", NativeMsgPublishInteractionClass, mustMarshal(e.t, common.InteractionClassPayload{ClassHandle: e.sent}), NativeMsgSuccessOK)
	e.a.expectType("5.8 sentinel", NativeMsgSubscribeInteractionClass,
		mustMarshal(e.t, common.SubscribeInteractionClassPayload{ClassHandle: e.sent, Active: true}), NativeMsgSuccessOK)
}

func (e *val4ObjectEnv) sentinelAtA(clause string) {
	e.t.Helper()
	e.sendAt(e.b, e.sent, e.sentQ)
	e.expectReceive(clause+": the sentinel must be the next notification", e.a, e.sent)
}

// discover requires that the next notification at c is a discovery and returns it.
func (e *val4ObjectEnv) discover(clause string, c *val4TestConn) common.DiscoverObjectInstancePayload {
	e.t.Helper()
	var d common.DiscoverObjectInstancePayload
	if err := d.UnmarshalBinary(c.expectNotification(clause, NativeMsgDiscoverObject)); err != nil {
		e.t.Fatalf("%s: discover payload: %v", clause, err)
	}
	return d
}

// reflect requires that the next notification at c is a reflection and returns it.
func (e *val4ObjectEnv) reflect(clause string, c *val4TestConn) common.UpdateAttributesPayload {
	e.t.Helper()
	var r common.UpdateAttributesPayload
	if err := r.UnmarshalBinary(c.expectNotification(clause, NativeMsgReflectAttributes)); err != nil {
		e.t.Fatalf("%s: reflect payload: %v", clause, err)
	}
	return r
}

// expectRemove requires that the next notification at c removes obj with the given tag.
func (e *val4ObjectEnv) expectRemove(clause string, c *val4TestConn, obj common.ObjectInstanceHandle, tag string) {
	e.t.Helper()
	var r common.RemoveObjectInstancePayload
	if err := r.UnmarshalBinary(c.expectNotification(clause, NativeMsgRemoveObjectInstance)); err != nil {
		e.t.Fatalf("%s: remove payload: %v", clause, err)
	}
	if r.ObjectHandle != obj || string(r.Tag) != tag {
		e.t.Fatalf("%s: removed object %d with tag %q, want %d with tag %q", clause, r.ObjectHandle, r.Tag, obj, tag)
	}
}

// requestWithoutNotifications sends a request from c, requires the response type and requires that no
// notification reached c before the response. The CRC handles a request synchronously, so a notification
// induced at the sender itself would arrive before the response; the sentinel covers what comes after it.
func (e *val4ObjectEnv) requestWithoutNotifications(clause string, c *val4TestConn, msgType uint8, payload []byte, want uint8) {
	e.t.Helper()
	resp, notifications := c.requestKeepingNotifications(msgType, payload)
	if resp.hdr.MsgType != want {
		e.t.Fatalf("%s: response type %d, want %d", clause, resp.hdr.MsgType, want)
	}
	for _, n := range notifications {
		e.t.Fatalf("%s: notification of type %d reached the sender before the response", clause, n.hdr.MsgType)
	}
}

func (e *val4ObjectEnv) deletePayload(obj common.ObjectInstanceHandle, tag string) []byte {
	return mustMarshal(e.t, common.DeleteObjectInstancePayload{ObjectHandle: obj, Tag: []byte(tag)})
}

// Clause: IEEE 1516.1-2010 6.8 (without a name, the RTI creates a federation-unique name; the handle given to
// the registering federate is the one given to the discovering federates)
// Clause: IEEE 1516.1-2010 6.9 (the discovery carries the handle, the class and the name)
func TestVAL4_Register_RTIAssignsUniqueNames(t *testing.T) {
	e := newVAL4ObjectEnv(t)
	e.subscribe(e.b, true, e.attrX)
	e.publish(e.a, e.attrX)
	first, second := e.registerAt(e.a), e.registerAt(e.a)
	if first == second {
		t.Fatalf("6.8: two registrations returned the same handle %d", first)
	}
	d1, d2 := e.discover("6.9 first", e.b), e.discover("6.9 second", e.b)
	if d1.ObjectHandle != first || d2.ObjectHandle != second || d1.ClassHandle != e.class || d2.ClassHandle != e.class {
		t.Fatalf("6.9: discovered %d/%d of classes %d/%d, want %d/%d of class %d", d1.ObjectHandle, d2.ObjectHandle, d1.ClassHandle, d2.ClassHandle, first, second, e.class)
	}
	if d1.ObjectName == "" || d2.ObjectName == "" || d1.ObjectName == d2.ObjectName {
		t.Fatalf("6.8: names %q and %q, want two distinct names created by the RTI", d1.ObjectName, d2.ObjectName)
	}
}

// Clause: IEEE 1516.1-2010 6.10 (the tag goes with every corresponding reflection)
// Clause: IEEE 1516.1-2010 6.11 (the updating federate does not receive its own reflection, whatever its
// subscriptions)
func TestVAL4_Update_TagReachesReflect_UpdaterExcluded(t *testing.T) {
	e := newVAL4ObjectEnv(t)
	e.enableSentinelAtA()
	e.subscribe(e.a, true, e.attrX)
	e.subscribe(e.b, true, e.attrX)
	e.publish(e.a, e.attrX)
	obj := e.registerAt(e.a)
	e.expectDiscover("6.9", e.b, obj)
	e.requestWithoutNotifications("6.10 (6.11.3 e: no reflection at the updater)", e.a, NativeMsgUpdateAttributes,
		mustMarshal(t, common.UpdateAttributesPayload{ObjectHandle: obj, Attributes: map[common.AttributeHandle][]byte{e.attrX: {5}}, Tag: []byte("tag-u")}), NativeMsgSuccessOK)
	r := e.reflect("6.11", e.b)
	if r.ObjectHandle != obj || string(r.Tag) != "tag-u" || r.HasTime {
		t.Fatalf("6.11: object %d tag %q hasTime %v, want %d with tag \"tag-u\" and no timestamp", r.ObjectHandle, r.Tag, r.HasTime, obj)
	}
	e.sentinelAtA("6.11.3 e: no reflection at the updater")
}

// Clause: IEEE 1516.1-2010 6.11 (a timestamp is provided with the reflection when the update had one; here
// the sender is not time-regulating and the receiver not time-constrained, so the message is receive order)
func TestVAL4_Update_TimestampReachesReflect(t *testing.T) {
	e := newVAL4ObjectEnv(t)
	e.subscribe(e.b, true, e.attrX)
	e.publish(e.a, e.attrX)
	obj := e.registerAt(e.a)
	e.expectDiscover("6.9", e.b, obj)
	e.a.expectType("6.10 with timestamp", NativeMsgUpdateAttributes,
		mustMarshal(t, common.UpdateAttributesPayload{ObjectHandle: obj, Attributes: map[common.AttributeHandle][]byte{e.attrX: {5}}, HasTime: true, Time: 7}), NativeMsgSuccessOK)
	if r := e.reflect("6.11", e.b); !r.HasTime || r.Time != 7 {
		t.Fatalf("6.11: hasTime %v time %v, want the timestamp 7", r.HasTime, r.Time)
	}
}

// Clause: IEEE 1516.1-2010 6.10 (a federate that knows the instance but does not own the attribute gets
// AttributeNotOwned; audit3 3.4)
func TestVAL4_Update_KnownObjectAttributeOwnedByAnother(t *testing.T) {
	e := newVAL4ObjectEnv(t)
	e.subscribe(e.b, true, e.attrX)
	e.publish(e.a, e.attrX)
	e.publish(e.b, e.attrX)
	obj := e.registerAt(e.a)
	e.expectDiscover("6.9", e.b, obj)
	e.b.expectException("6.10.5 b", NativeMsgUpdateAttributes, common.FlagNativeSSZ, e.updatePayload(obj, e.attrX), common.ExcAttributeNotOwned)
}

// Clause: IEEE 1516.1-2010 6.12 (the tag goes with every corresponding receive; the sender does not receive
// its own interaction)
// Clause: IEEE 1516.1-2010 6.13 (the receiver gets the class, the parameters and the tag)
func TestVAL4_Send_TagAndParameters_SenderExcluded(t *testing.T) {
	e := newVAL4ObjectEnv(t)
	e.enableSentinelAtA()
	e.a.expectType("5.4", NativeMsgPublishInteractionClass, mustMarshal(t, common.InteractionClassPayload{ClassHandle: e.inter}), NativeMsgSuccessOK)
	for _, c := range []*val4TestConn{e.a, e.b} {
		c.expectType("5.8", NativeMsgSubscribeInteractionClass,
			mustMarshal(t, common.SubscribeInteractionClassPayload{ClassHandle: e.inter, Active: true}), NativeMsgSuccessOK)
	}
	e.requestWithoutNotifications("6.12 (6.13.3 d: no receive at the sender)", e.a, NativeMsgSendInteraction,
		mustMarshal(t, common.SendInteractionPayload{ClassHandle: e.inter, Parameters: map[common.ParameterHandle][]byte{e.param: {3}}, Tag: []byte("tag-i")}), NativeMsgSuccessOK)
	r := e.expectReceive("6.13", e.b, e.inter)
	if v := r.Parameters[e.param]; len(r.Parameters) != 1 || len(v) != 1 || v[0] != 3 || string(r.Tag) != "tag-i" || r.HasTime {
		t.Fatalf("6.13: parameters %v tag %q hasTime %v, want {%d: [3]}, tag \"tag-i\" and no timestamp", r.Parameters, r.Tag, r.HasTime, e.param)
	}
	e.sentinelAtA("6.13.3 d: no receive at the sender")
}

// Clause: IEEE 1516.1-2010 6.13 (a timestamp is provided with the receive when the send had one; receive
// order, as in TestVAL4_Update_TimestampReachesReflect)
func TestVAL4_Send_TimestampReachesReceive(t *testing.T) {
	e := newVAL4ObjectEnv(t)
	e.a.expectType("5.4", NativeMsgPublishInteractionClass, mustMarshal(t, common.InteractionClassPayload{ClassHandle: e.inter}), NativeMsgSuccessOK)
	e.b.expectType("5.8", NativeMsgSubscribeInteractionClass,
		mustMarshal(t, common.SubscribeInteractionClassPayload{ClassHandle: e.inter, Active: true}), NativeMsgSuccessOK)
	e.a.expectType("6.12 with timestamp", NativeMsgSendInteraction,
		mustMarshal(t, common.SendInteractionPayload{ClassHandle: e.inter, Parameters: map[common.ParameterHandle][]byte{e.param: {3}}, HasTime: true, Time: 9}), NativeMsgSuccessOK)
	if r := e.expectReceive("6.13", e.b, e.inter); !r.HasTime || r.Time != 9 {
		t.Fatalf("6.13: hasTime %v time %v, want the timestamp 9", r.HasTime, r.Time)
	}
}

// Clause: IEEE 1516.1-2010 6.14 (the RTI informs the federates that know the instance through 6.15, with the
// tag; the deleting federate does not receive the remove)
// Clause: IEEE 1516.1-2010 6.15
func TestVAL4_Delete_RemoveWithTag_DeleterExcluded(t *testing.T) {
	e := newVAL4ObjectEnv(t)
	e.enableSentinelAtA()
	e.subscribe(e.a, true, e.attrX)
	e.subscribe(e.b, true, e.attrX)
	e.publish(e.a, e.attrX)
	obj := e.registerAt(e.a)
	e.expectDiscover("6.9", e.b, obj)
	e.requestWithoutNotifications("6.14 (6.15.3 d: no remove at the deleter)", e.a, NativeMsgDeleteObjectInstance, e.deletePayload(obj, "tag-d"), NativeMsgSuccessOK)
	e.expectRemove("6.15", e.b, obj, "tag-d")
	e.sentinelAtA("6.15.3 d: no remove at the deleter")
}

// Clause: IEEE 1516.1-2010 6.14 (a federate that knows the instance but does not own the delete privilege gets
// DeletePrivilegeNotHeld; audit3 3.5)
func TestVAL4_Delete_KnownObjectWithoutPrivilege(t *testing.T) {
	e := newVAL4ObjectEnv(t)
	e.subscribe(e.b, true, e.attrX)
	e.publish(e.a, e.attrX)
	obj := e.registerAt(e.a)
	e.expectDiscover("6.9", e.b, obj)
	e.b.expectException("6.14.5 b", NativeMsgDeleteObjectInstance, common.FlagNativeSSZ, e.deletePayload(obj, ""), common.ExcDeletePrivilegeNotHeld)
}

// Clause: IEEE 1516.1-2010 6.14 (after a receive-order delete the instance is no longer known by the deleting
// federate, 6.14.4 b, and its designator is not reused)
func TestVAL4_Delete_NoLongerKnown_HandleNotReused(t *testing.T) {
	e := newVAL4ObjectEnv(t)
	e.publish(e.a, e.attrX)
	obj := e.registerAt(e.a)
	e.a.expectType("6.14", NativeMsgDeleteObjectInstance, e.deletePayload(obj, ""), NativeMsgSuccessOK)
	e.a.expectException("6.14.4 b: update", NativeMsgUpdateAttributes, common.FlagNativeSSZ, e.updatePayload(obj, e.attrX), common.ExcObjectInstanceNotKnown)
	e.a.expectException("6.14.4 b: delete again", NativeMsgDeleteObjectInstance, common.FlagNativeSSZ, e.deletePayload(obj, ""), common.ExcObjectInstanceNotKnown)
	if again := e.registerAt(e.a); again == obj {
		t.Fatalf("6.14: designator %d reused after the delete", obj)
	}
}
