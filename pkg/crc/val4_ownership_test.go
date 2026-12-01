package crc

// Confirmation of clause 7 (T0.4.5, lean scope of R11), only through the wire: tests written from the
// standard, classified as passing or in quarantine. The exceptions already confirmed by
// native_exceptions_clause6_test.go and the quarantines of native_object_pending_test.go are cited in TM-062.
// The VAL4 has no message for the callbacks 7.7 (attributeOwnershipAcquisitionNotification) and 7.11
// (requestAttributeOwnershipRelease), and answers 7.17 with a response instead of the 7.18 callbacks; those
// are recorded divergences without a test (6.6.3, T2a.0c).

import (
	"testing"

	"github.com/icemagno/valhalla/pkg/common"
)

// queryOwner sends queryAttributeOwnership (type 80) from c and returns the ownership response.
func (e *val4ObjectEnv) queryOwner(clause string, c *val4TestConn, obj common.ObjectInstanceHandle, attr common.AttributeHandle) common.QueryOwnershipResponsePayload {
	e.t.Helper()
	hdr, body := c.request(NativeMsgQueryAttributeOwnership, common.FlagNativeSSZ,
		mustMarshal(e.t, common.QueryOwnershipPayload{ObjectHandle: uint32(obj), AttributeHandle: uint32(attr)}))
	if hdr.MsgType != NativeMsgAttributeOwnershipResponse {
		e.t.Fatalf("%s: response type %d, want %d", clause, hdr.MsgType, NativeMsgAttributeOwnershipResponse)
	}
	var r common.QueryOwnershipResponsePayload
	if err := r.UnmarshalBinary(body); err != nil {
		e.t.Fatalf("%s: ownership payload: %v", clause, err)
	}
	if r.ObjectHandle != uint32(obj) || r.AttributeHandle != uint32(attr) {
		e.t.Fatalf("%s: answer for object %d attribute %d, want %d and %d", clause, r.ObjectHandle, r.AttributeHandle, obj, attr)
	}
	return r
}

// requireOwner requires that the query from c reports attr of obj as owned by the federate want.
func (e *val4ObjectEnv) requireOwner(clause string, c *val4TestConn, obj common.ObjectInstanceHandle, attr common.AttributeHandle, want uint32) {
	e.t.Helper()
	if r := e.queryOwner(clause, c, obj, attr); !r.IsOwned || r.OwnerHandle != want {
		e.t.Fatalf("%s: owned %v by %d, want owned by %d", clause, r.IsOwned, r.OwnerHandle, want)
	}
}

func (e *val4ObjectEnv) requireUnowned(clause string, c *val4TestConn, obj common.ObjectInstanceHandle, attr common.AttributeHandle) {
	e.t.Helper()
	if r := e.queryOwner(clause, c, obj, attr); r.IsOwned {
		e.t.Fatalf("%s: owned by %d, want unowned", clause, r.OwnerHandle)
	}
}

func (e *val4ObjectEnv) divestPayload(obj common.ObjectInstanceHandle, attrs ...common.AttributeHandle) []byte {
	hs := make([]uint32, len(attrs))
	for i, a := range attrs {
		hs[i] = uint32(a)
	}
	return mustMarshal(e.t, common.DivestOwnershipPayload{ObjectHandle: uint32(obj), Attributes: hs})
}

func (e *val4ObjectEnv) acquirePayload(obj common.ObjectInstanceHandle, attrs ...common.AttributeHandle) []byte {
	hs := make([]uint32, len(attrs))
	for i, a := range attrs {
		hs[i] = uint32(a)
	}
	return mustMarshal(e.t, common.AcquireOwnershipPayload{ObjectHandle: uint32(obj), Attributes: hs})
}

// registeredAndKnown publishes x at A, registers an instance and lets B discover it (B subscribes to x).
func (e *val4ObjectEnv) registeredAndKnown() common.ObjectInstanceHandle {
	e.t.Helper()
	e.subscribe(e.b, true, e.attrX)
	e.publish(e.a, e.attrX)
	obj := e.registerAt(e.a)
	e.expectDiscover("6.9", e.b, obj)
	return obj
}

// Clause: IEEE 1516.1-2010 7.17 and 7.18 (the owner of the instance attribute is reported to the querying
// federate; 6.8.4 b: the registering federate owns the published attributes)
// Clause: IEEE 1516.1-2010 7.19 (the invoking federate learns whether it owns the attribute; answered through
// the same VAL4 type 80, TM-062)
func TestVAL4_QueryOwnership_RegisteringFederateOwns(t *testing.T) {
	e := newVAL4ObjectEnv(t)
	obj := e.registeredAndKnown()
	e.requireOwner("7.18 at B", e.b, obj, e.attrX, e.fedA)
	e.requireOwner("7.19 at A (owned by the invoker)", e.a, obj, e.attrX, e.fedA)
}

// Clause: IEEE 1516.1-2010 7.2 (the divesting federate no longer owns the attributes, 7.2.4 a, and they go to
// the unowned state)
func TestVAL4_UnconditionalDivestiture_AttributeBecomesUnowned(t *testing.T) {
	e := newVAL4ObjectEnv(t)
	obj := e.registeredAndKnown()
	e.a.expectType("7.2", NativeMsgDivestOwnership, e.divestPayload(obj, e.attrX), NativeMsgSuccessOK)
	e.requireUnowned("7.2.4 a seen by B", e.b, obj, e.attrX)
	e.a.expectException("7.2.4 a: no update after divesting", NativeMsgUpdateAttributes, common.FlagNativeSSZ, e.updatePayload(obj, e.attrX), common.ExcAttributeNotOwned)
}

// Clause: IEEE 1516.1-2010 7.8 (a federate that publishes the attribute acquires an unowned instance
// attribute; the result, 7.7, has no VAL4 message and is observed through 7.17 and through the update the new
// owner can make, whose reflection reaches the former owner)
func TestVAL4_Acquisition_AfterDivestiture_NewOwner(t *testing.T) {
	e := newVAL4ObjectEnv(t)
	obj := e.registeredAndKnown()
	e.subscribe(e.a, true, e.attrX)
	e.publish(e.b, e.attrX)
	e.a.expectType("7.2", NativeMsgDivestOwnership, e.divestPayload(obj, e.attrX), NativeMsgSuccessOK)
	e.b.expectType("7.8", NativeMsgAcquireOwnership, e.acquirePayload(obj, e.attrX), NativeMsgSuccessOK)
	e.requireOwner("7.8 new owner seen by A", e.a, obj, e.attrX, e.fedB)
	e.update(e.b, obj, e.attrX)
	e.expectReflect("6.11 from the new owner", e.a, obj, e.attrX)
}
