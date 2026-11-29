//go:build conformance_pending

package crc

// Quarantine (6.6): pre-existing divergence of the engine in time management (TM-029).
// The "Cláusula:" and "Destino:" keywords below are still required by scripts/tools/pendingsuite;
// they become "Clause:" and "Target:" in the code translation task (SPRINT-00.md).

import (
	"testing"

	"github.com/icemagno/valhalla/pkg/common"
)

// Cláusula: IEEE 1516.1-2010 8.2 (InTimeAdvancingState in the enableTimeRegulation throws clause)
// Destino: Sprint 6
func TestVAL4Pending_EnableTimeRegulation_InTimeAdvancingState(t *testing.T) {
	_, a, b := newClause8Env(t)
	pendingAdvance(t, a, b)
	a.expectException("8.2 time advance in progress", NativeMsgEnableTimeRegulation, common.FlagNativeSSZ, timePayload(t, 1), common.ExcInTimeAdvancingState)
}
