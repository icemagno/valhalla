//go:build conformance_pending

package crc

// Quarantine (6.6): pre-existing divergences of clause 7 found by the confirmation of T0.4.5 (TM-062).

import (
	"testing"

	"github.com/icemagno/valhalla/pkg/common"
)

// Clause: IEEE 1516.1-2010 7.8 (an attribute owned by another federate that is not divesting is not an
// exception: the request stays pending, the RTI asks the owner to release it through 7.11, and the owner keeps
// it until then)
// Target: Sprint 7
func TestVAL4Pending_Acquisition_OwnedByAnother_RequestPending(t *testing.T) {
	e := newVAL4ObjectEnv(t)
	obj := e.registeredAndKnown()
	e.publish(e.b, e.attrX)
	e.b.expectType("7.8 owned by A, not divesting", NativeMsgAcquireOwnership, e.acquirePayload(obj, e.attrX), NativeMsgSuccessOK)
	e.requireOwner("7.8 pending: A still owns", e.b, obj, e.attrX, e.fedA)
}

// Clause: IEEE 1516.1-2010 7.8 (7.8.5 c: the federate already owns the instance attribute)
// Target: Sprint 7
func TestVAL4Pending_Acquisition_AlreadyOwned_FederateOwnsAttributes(t *testing.T) {
	e := newVAL4ObjectEnv(t)
	obj := e.registeredAndKnown()
	e.a.expectException("7.8.5 c", NativeMsgAcquireOwnership, common.FlagNativeSSZ, e.acquirePayload(obj, e.attrX), common.ExcFederateOwnsAttributes)
}

// Clause: IEEE 1516.1-2010 7.8 (7.8.5 b: the federate does not publish the object class; the attribute is
// unowned, so only that exception applies)
// Target: Sprint 7
func TestVAL4Pending_Acquisition_ObjectClassNotPublished(t *testing.T) {
	e := newVAL4ObjectEnv(t)
	obj := e.registeredAndKnown()
	e.a.expectType("7.2", NativeMsgDivestOwnership, e.divestPayload(obj, e.attrX), NativeMsgSuccessOK)
	e.b.expectException("7.8.5 b", NativeMsgAcquireOwnership, common.FlagNativeSSZ, e.acquirePayload(obj, e.attrX), common.ExcObjectClassNotPublished)
}

// Clause: IEEE 1516.1-2010 7.8 (7.8.5 a: the federate publishes the class but not the attribute; the attribute
// is unowned, so only that exception applies)
// Target: Sprint 7
func TestVAL4Pending_Acquisition_AttributeNotPublished(t *testing.T) {
	e := newVAL4ObjectEnv(t)
	obj := e.registeredAndKnown()
	e.a.expectType("7.2", NativeMsgDivestOwnership, e.divestPayload(obj, e.attrX), NativeMsgSuccessOK)
	e.publish(e.b, e.attrY)
	e.b.expectException("7.8.5 a", NativeMsgAcquireOwnership, common.FlagNativeSSZ, e.acquirePayload(obj, e.attrX), common.ExcAttributeNotPublished)
}
