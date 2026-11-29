//go:build conformance_pending

package crc

// Quarentena (6.6): os cancelamentos da cláusula 5 não rejeitam classe não definida (TM-025).

import (
	"testing"

	"github.com/icemagno/valhalla/pkg/common"
)

func pendingUndefinedClass(t *testing.T, clause string, msgType uint8, payload []byte, want common.ExceptionCode) {
	t.Helper()
	c := dialVAL4Test(t, newVAL4TestServer(t))
	c.createAndJoin("Clause5Pending", "A")
	c.expectException(clause+" classe não definida", msgType, common.FlagNativeSSZ, payload, want)
}

// Cláusula: IEEE 1516.1-2010 5.3 (ObjectClassNotDefined no throws de unpublishObjectClass)
// Destino: Sprint 4
func TestVAL4Pending_UnpublishObjectClass_Undefined(t *testing.T) {
	pendingUndefinedClass(t, "5.3", NativeMsgUnpublishObjectClass,
		mustMarshal(t, common.PublishObjectClassPayload{ClassHandle: undefinedObjectClass}), common.ExcObjectClassNotDefined)
}

// Cláusula: IEEE 1516.1-2010 5.5 (InteractionClassNotDefined no throws de unpublishInteractionClass)
// Destino: Sprint 4
func TestVAL4Pending_UnpublishInteractionClass_Undefined(t *testing.T) {
	pendingUndefinedClass(t, "5.5", NativeMsgUnpublishInteractionClass,
		mustMarshal(t, common.InteractionClassPayload{ClassHandle: undefinedInteractionClass}), common.ExcInteractionClassNotDefined)
}

// Cláusula: IEEE 1516.1-2010 5.7 (ObjectClassNotDefined no throws de unsubscribeObjectClass)
// Destino: Sprint 4
func TestVAL4Pending_UnsubscribeObjectClass_Undefined(t *testing.T) {
	pendingUndefinedClass(t, "5.7", NativeMsgUnsubscribeObjectClass,
		mustMarshal(t, common.PublishObjectClassPayload{ClassHandle: undefinedObjectClass}), common.ExcObjectClassNotDefined)
}

// Cláusula: IEEE 1516.1-2010 5.9 (InteractionClassNotDefined no throws de unsubscribeInteractionClass)
// Destino: Sprint 4
func TestVAL4Pending_UnsubscribeInteractionClass_Undefined(t *testing.T) {
	pendingUndefinedClass(t, "5.9", NativeMsgUnsubscribeInteractionClass,
		mustMarshal(t, common.InteractionClassPayload{ClassHandle: undefinedInteractionClass}), common.ExcInteractionClassNotDefined)
}
