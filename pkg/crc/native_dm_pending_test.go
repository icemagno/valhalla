//go:build conformance_pending

package crc

// Quarantine (6.6): the clause 5 cancellations do not reject an undefined class (TM-025).

import (
	"testing"

	"github.com/icemagno/valhalla/pkg/common"
)

func pendingUndefinedClass(t *testing.T, clause string, msgType uint8, payload []byte, want common.ExceptionCode) {
	t.Helper()
	c := dialVAL4Test(t, newVAL4TestServer(t))
	c.createAndJoin("Clause5Pending", "A")
	c.expectException(clause+" undefined class", msgType, common.FlagNativeSSZ, payload, want)
}

// Clause: IEEE 1516.1-2010 5.3 (ObjectClassNotDefined in the unpublishObjectClass throws clause)
// Target: Sprint 4
func TestVAL4Pending_UnpublishObjectClass_Undefined(t *testing.T) {
	pendingUndefinedClass(t, "5.3", NativeMsgUnpublishObjectClass,
		mustMarshal(t, common.PublishObjectClassPayload{ClassHandle: undefinedObjectClass}), common.ExcObjectClassNotDefined)
}

// Clause: IEEE 1516.1-2010 5.5 (InteractionClassNotDefined in the unpublishInteractionClass throws clause)
// Target: Sprint 4
func TestVAL4Pending_UnpublishInteractionClass_Undefined(t *testing.T) {
	pendingUndefinedClass(t, "5.5", NativeMsgUnpublishInteractionClass,
		mustMarshal(t, common.InteractionClassPayload{ClassHandle: undefinedInteractionClass}), common.ExcInteractionClassNotDefined)
}

// Clause: IEEE 1516.1-2010 5.7 (ObjectClassNotDefined in the unsubscribeObjectClass throws clause)
// Target: Sprint 4
func TestVAL4Pending_UnsubscribeObjectClass_Undefined(t *testing.T) {
	pendingUndefinedClass(t, "5.7", NativeMsgUnsubscribeObjectClass,
		mustMarshal(t, common.PublishObjectClassPayload{ClassHandle: undefinedObjectClass}), common.ExcObjectClassNotDefined)
}

// Clause: IEEE 1516.1-2010 5.9 (InteractionClassNotDefined in the unsubscribeInteractionClass throws clause)
// Target: Sprint 4
func TestVAL4Pending_UnsubscribeInteractionClass_Undefined(t *testing.T) {
	pendingUndefinedClass(t, "5.9", NativeMsgUnsubscribeInteractionClass,
		mustMarshal(t, common.InteractionClassPayload{ClassHandle: undefinedInteractionClass}), common.ExcInteractionClassNotDefined)
}
