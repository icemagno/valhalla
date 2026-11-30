//go:build conformance_pending

package crc

// Quarantine (6.6): pre-existing divergence of the engine when combining FOM modules (TM-024).

import (
	"testing"

	"github.com/icemagno/valhalla/pkg/common"
)

const (
	fomClassAWithX = `<objectModel><objects><objectClass><name>HLAobjectRoot</name><objectClass><name>A</name><attribute><name>x</name><dataType>HLAinteger32BE</dataType></attribute></objectClass></objectClass></objects></objectModel>`
	fomClassAWithY = `<objectModel><objects><objectClass><name>HLAobjectRoot</name><objectClass><name>A</name><attribute><name>y</name><dataType>HLAinteger32BE</dataType></attribute></objectClass></objectClass></objects></objectModel>`
)

// Clause: IEEE 1516.1-2010 4.1.4.1 and 4.5.5 (InconsistentFDD declared in the createFederationExecution throws clause)
// Target: Sprint 3
//
// The same class with another set of attributes cannot be combined: the creation must be rejected
// with InconsistentFDD, and the federation must not exist. Today the engine silently merges both modules.
func TestVAL4Pending_CreateWithConflictingFOMModules(t *testing.T) {
	c := dialVAL4Test(t, newVAL4TestServer(t))
	c.expectException("4.1.4.1 conflicting modules on create", NativeMsgCreateFederation, common.FlagNativeSSZ,
		mustMarshal(t, common.FederationExecutionPayload{FederationName: "FDDConflict", FOMModules: []string{fomClassAWithX, fomClassAWithY}}),
		common.ExcInconsistentFDD)
	c.expectException("4.1.4.1 federation not created", NativeMsgDestroyFederation, common.FlagNativeSSZ,
		mustMarshal(t, common.FederationExecutionPayload{FederationName: "FDDConflict"}), common.ExcFederationExecutionDoesNotExist)
}
