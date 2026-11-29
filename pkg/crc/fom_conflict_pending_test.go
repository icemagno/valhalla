//go:build conformance_pending

package crc

// Quarentena (6.6): divergência já existente do motor na combinação de módulos FOM (TM-024).

import (
	"testing"

	"github.com/icemagno/valhalla/pkg/common"
)

const (
	fomClassAWithX = `<objectModel><objects><objectClass><name>HLAobjectRoot</name><objectClass><name>A</name><attribute><name>x</name><dataType>HLAinteger32BE</dataType></attribute></objectClass></objectClass></objects></objectModel>`
	fomClassAWithY = `<objectModel><objects><objectClass><name>HLAobjectRoot</name><objectClass><name>A</name><attribute><name>y</name><dataType>HLAinteger32BE</dataType></attribute></objectClass></objectClass></objects></objectModel>`
)

// Cláusula: IEEE 1516.1-2010 4.1.4.1 e 4.5.5 (InconsistentFDD declarada no throws de createFederationExecution)
// Destino: Sprint 3
//
// A mesma classe com outro conjunto de atributos não pode ser combinada: a criação deve ser rejeitada
// com InconsistentFDD, e a federação não deve existir. Hoje o motor funde os dois módulos em silêncio.
func TestVAL4Pending_CreateWithConflictingFOMModules(t *testing.T) {
	c := dialVAL4Test(t, newVAL4TestServer(t))
	c.expectException("4.1.4.1 módulos conflitantes na criação", NativeMsgCreateFederation, common.FlagNativeSSZ,
		mustMarshal(t, common.FederationExecutionPayload{FederationName: "FDDConflict", FOMModules: []string{fomClassAWithX, fomClassAWithY}}),
		common.ExcInconsistentFDD)
	c.expectException("4.1.4.1 federação não criada", NativeMsgDestroyFederation, common.FlagNativeSSZ,
		mustMarshal(t, common.FederationExecutionPayload{FederationName: "FDDConflict"}), common.ExcFederationExecutionDoesNotExist)
}
