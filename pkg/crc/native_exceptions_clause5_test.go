package crc

// Respostas de erro do VAL4 nos serviços da cláusula 5 (T0.4.0.4, TM-020): cada envio leva a exceção
// declarada no throws do serviço, ou RTIinternalError. Sem FOM: só as classes raiz do MIM.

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

// runClause5 confere a exceção sem join e, depois do join, o payload malformado, cada caso e a
// resposta de sucesso.
func runClause5(t *testing.T, clause string, msgType uint8, ok []byte, joined []clause5Case) {
	t.Helper()
	c := dialVAL4Test(t, newVAL4TestServer(t))
	c.expectException(clause+" não membro", msgType, common.FlagNativeSSZ, ok, common.ExcFederateNotExecutionMember)
	c.createAndJoin("Clause5Fed", "A")
	c.expectException(clause+" payload malformado", msgType, common.FlagNativeSSZ, malformedPayload, common.ExcRTIinternalError)
	for _, j := range joined {
		c.expectException(j.clause, msgType, common.FlagNativeSSZ, j.payload, j.want)
	}
	c.expectType(clause, msgType, ok, NativeMsgSuccessOK)
}

// Cláusula: IEEE 1516.1-2010 5.2 (Publish Object Class Attributes).
func TestVAL4Exceptions_PublishObjectClassAttributes(t *testing.T) {
	runClause5(t, "5.2", NativeMsgPublishObjectClass,
		mustMarshal(t, common.PublishObjectClassPayload{ClassHandle: common.HLAobjectRootHandle, AttributeHandles: []common.AttributeHandle{common.HLAprivilegeToDeleteObjectHandle}}),
		[]clause5Case{
			{"5.2 classe não definida",
				mustMarshal(t, common.PublishObjectClassPayload{ClassHandle: undefinedObjectClass}), common.ExcObjectClassNotDefined},
			{"5.2 atributo não definido",
				mustMarshal(t, common.PublishObjectClassPayload{ClassHandle: common.HLAobjectRootHandle, AttributeHandles: []common.AttributeHandle{undefinedAttribute}}),
				common.ExcAttributeNotDefined},
		})
}

// Cláusula: IEEE 1516.1-2010 5.3 (Unpublish Object Class). Classe não definida: quarentena (TM-025).
func TestVAL4Exceptions_UnpublishObjectClass(t *testing.T) {
	runClause5(t, "5.3", NativeMsgUnpublishObjectClass,
		mustMarshal(t, common.PublishObjectClassPayload{ClassHandle: common.HLAobjectRootHandle}), nil)
}

// Cláusula: IEEE 1516.1-2010 5.4 (Publish Interaction Class).
func TestVAL4Exceptions_PublishInteractionClass(t *testing.T) {
	runClause5(t, "5.4", NativeMsgPublishInteractionClass,
		mustMarshal(t, common.InteractionClassPayload{ClassHandle: common.HLAinteractionRootHandle}),
		[]clause5Case{
			{"5.4 classe não definida",
				mustMarshal(t, common.InteractionClassPayload{ClassHandle: undefinedInteractionClass}), common.ExcInteractionClassNotDefined},
		})
}

// Cláusula: IEEE 1516.1-2010 5.5 (Unpublish Interaction Class). Classe não definida: quarentena (TM-025).
func TestVAL4Exceptions_UnpublishInteractionClass(t *testing.T) {
	runClause5(t, "5.5", NativeMsgUnpublishInteractionClass,
		mustMarshal(t, common.InteractionClassPayload{ClassHandle: common.HLAinteractionRootHandle}), nil)
}

// Cláusula: IEEE 1516.1-2010 5.6 (Subscribe Object Class Attributes).
func TestVAL4Exceptions_SubscribeObjectClassAttributes(t *testing.T) {
	runClause5(t, "5.6", NativeMsgSubscribeObjectClassAttrs,
		mustMarshal(t, common.SubscribeObjectClassPayload{ClassHandle: common.HLAobjectRootHandle, AttributeHandles: []common.AttributeHandle{common.HLAprivilegeToDeleteObjectHandle}, Active: true}),
		[]clause5Case{
			{"5.6 classe não definida",
				mustMarshal(t, common.SubscribeObjectClassPayload{ClassHandle: undefinedObjectClass, Active: true}), common.ExcObjectClassNotDefined},
			{"5.6 atributo não definido",
				mustMarshal(t, common.SubscribeObjectClassPayload{ClassHandle: common.HLAobjectRootHandle, AttributeHandles: []common.AttributeHandle{undefinedAttribute}, Active: true}),
				common.ExcAttributeNotDefined},
		})
}

// Cláusula: IEEE 1516.1-2010 5.7 (Unsubscribe Object Class). Classe não definida: quarentena (TM-025).
func TestVAL4Exceptions_UnsubscribeObjectClass(t *testing.T) {
	runClause5(t, "5.7", NativeMsgUnsubscribeObjectClass,
		mustMarshal(t, common.PublishObjectClassPayload{ClassHandle: common.HLAobjectRootHandle}), nil)
}

// Cláusula: IEEE 1516.1-2010 5.8 (Subscribe Interaction Class).
func TestVAL4Exceptions_SubscribeInteractionClass(t *testing.T) {
	runClause5(t, "5.8", NativeMsgSubscribeInteractionClass,
		mustMarshal(t, common.SubscribeInteractionClassPayload{ClassHandle: common.HLAinteractionRootHandle, Active: true}),
		[]clause5Case{
			{"5.8 classe não definida",
				mustMarshal(t, common.SubscribeInteractionClassPayload{ClassHandle: undefinedInteractionClass, Active: true}), common.ExcInteractionClassNotDefined},
		})
}

// Cláusula: IEEE 1516.1-2010 5.9 (Unsubscribe Interaction Class). Classe não definida: quarentena (TM-025).
func TestVAL4Exceptions_UnsubscribeInteractionClass(t *testing.T) {
	runClause5(t, "5.9", NativeMsgUnsubscribeInteractionClass,
		mustMarshal(t, common.InteractionClassPayload{ClassHandle: common.HLAinteractionRootHandle}), nil)
}
