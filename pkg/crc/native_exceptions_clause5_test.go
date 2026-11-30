package crc

// VAL4 error responses of the clause 5 services (T0.4.0.4, TM-020): each send carries the exception
// declared in the service throws clause, or RTIinternalError. Without FOM: only the MIM root classes.

import (
	"testing"

	"github.com/icemagno/valhalla/pkg/common"
)

const (
	undefinedObjectClass      common.ObjectClassHandle      = 999999
	undefinedInteractionClass common.InteractionClassHandle = 999999
	undefinedAttribute        common.AttributeHandle        = 999999
)

type clause5Case struct {
	clause  string
	payload []byte
	want    common.ExceptionCode
}

// runClause5 checks the exception without join and, after the join, the malformed payload, each case
// and the success response.
func runClause5(t *testing.T, clause string, msgType uint8, ok []byte, joined []clause5Case) {
	t.Helper()
	c := dialVAL4Test(t, newVAL4TestServer(t))
	c.expectException(clause+" not joined", msgType, common.FlagNativeSSZ, ok, common.ExcFederateNotExecutionMember)
	c.createAndJoin("Clause5Fed", "A")
	c.expectException(clause+" malformed payload", msgType, common.FlagNativeSSZ, malformedPayload, common.ExcRTIinternalError)
	for _, j := range joined {
		c.expectException(j.clause, msgType, common.FlagNativeSSZ, j.payload, j.want)
	}
	c.expectType(clause, msgType, ok, NativeMsgSuccessOK)
}

// Clause: IEEE 1516.1-2010 5.2 (Publish Object Class Attributes).
func TestVAL4Exceptions_PublishObjectClassAttributes(t *testing.T) {
	runClause5(t, "5.2", NativeMsgPublishObjectClass,
		mustMarshal(t, common.PublishObjectClassPayload{ClassHandle: common.HLAobjectRootHandle, AttributeHandles: []common.AttributeHandle{common.HLAprivilegeToDeleteObjectHandle}}),
		[]clause5Case{
			{"5.2 undefined class",
				mustMarshal(t, common.PublishObjectClassPayload{ClassHandle: undefinedObjectClass}), common.ExcObjectClassNotDefined},
			{"5.2 undefined attribute",
				mustMarshal(t, common.PublishObjectClassPayload{ClassHandle: common.HLAobjectRootHandle, AttributeHandles: []common.AttributeHandle{undefinedAttribute}}),
				common.ExcAttributeNotDefined},
		})
}

// Clause: IEEE 1516.1-2010 5.3 (Unpublish Object Class). Undefined class: quarantine (TM-025).
func TestVAL4Exceptions_UnpublishObjectClass(t *testing.T) {
	runClause5(t, "5.3", NativeMsgUnpublishObjectClass,
		mustMarshal(t, common.PublishObjectClassPayload{ClassHandle: common.HLAobjectRootHandle}), nil)
}

// Clause: IEEE 1516.1-2010 5.4 (Publish Interaction Class).
func TestVAL4Exceptions_PublishInteractionClass(t *testing.T) {
	runClause5(t, "5.4", NativeMsgPublishInteractionClass,
		mustMarshal(t, common.InteractionClassPayload{ClassHandle: common.HLAinteractionRootHandle}),
		[]clause5Case{
			{"5.4 undefined class",
				mustMarshal(t, common.InteractionClassPayload{ClassHandle: undefinedInteractionClass}), common.ExcInteractionClassNotDefined},
		})
}

// Clause: IEEE 1516.1-2010 5.5 (Unpublish Interaction Class). Undefined class: quarantine (TM-025).
func TestVAL4Exceptions_UnpublishInteractionClass(t *testing.T) {
	runClause5(t, "5.5", NativeMsgUnpublishInteractionClass,
		mustMarshal(t, common.InteractionClassPayload{ClassHandle: common.HLAinteractionRootHandle}), nil)
}

// Clause: IEEE 1516.1-2010 5.6 (Subscribe Object Class Attributes).
func TestVAL4Exceptions_SubscribeObjectClassAttributes(t *testing.T) {
	runClause5(t, "5.6", NativeMsgSubscribeObjectClassAttrs,
		mustMarshal(t, common.SubscribeObjectClassPayload{ClassHandle: common.HLAobjectRootHandle, AttributeHandles: []common.AttributeHandle{common.HLAprivilegeToDeleteObjectHandle}, Active: true}),
		[]clause5Case{
			{"5.6 undefined class",
				mustMarshal(t, common.SubscribeObjectClassPayload{ClassHandle: undefinedObjectClass, Active: true}), common.ExcObjectClassNotDefined},
			{"5.6 undefined attribute",
				mustMarshal(t, common.SubscribeObjectClassPayload{ClassHandle: common.HLAobjectRootHandle, AttributeHandles: []common.AttributeHandle{undefinedAttribute}, Active: true}),
				common.ExcAttributeNotDefined},
		})
}

// Clause: IEEE 1516.1-2010 5.7 (Unsubscribe Object Class). Undefined class: quarantine (TM-025).
func TestVAL4Exceptions_UnsubscribeObjectClass(t *testing.T) {
	runClause5(t, "5.7", NativeMsgUnsubscribeObjectClass,
		mustMarshal(t, common.PublishObjectClassPayload{ClassHandle: common.HLAobjectRootHandle}), nil)
}

// Clause: IEEE 1516.1-2010 5.8 (Subscribe Interaction Class).
func TestVAL4Exceptions_SubscribeInteractionClass(t *testing.T) {
	runClause5(t, "5.8", NativeMsgSubscribeInteractionClass,
		mustMarshal(t, common.SubscribeInteractionClassPayload{ClassHandle: common.HLAinteractionRootHandle, Active: true}),
		[]clause5Case{
			{"5.8 undefined class",
				mustMarshal(t, common.SubscribeInteractionClassPayload{ClassHandle: undefinedInteractionClass, Active: true}), common.ExcInteractionClassNotDefined},
		})
}

// Clause: IEEE 1516.1-2010 5.9 (Unsubscribe Interaction Class). Undefined class: quarantine (TM-025).
func TestVAL4Exceptions_UnsubscribeInteractionClass(t *testing.T) {
	runClause5(t, "5.9", NativeMsgUnsubscribeInteractionClass,
		mustMarshal(t, common.InteractionClassPayload{ClassHandle: common.HLAinteractionRootHandle}), nil)
}
