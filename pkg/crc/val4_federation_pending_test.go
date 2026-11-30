//go:build conformance_pending

package crc

// Quarantine (6.6): pre-existing divergences of clause 4 found by the confirmation of T0.4.2 (TM-057).

import (
	"testing"

	"github.com/icemagno/valhalla/pkg/common"
)

// Clause: IEEE 1516.1-2010 4.13 (with no federate set, the RTI also announces the label to federates that
// join after the registration and before the federation synchronizes; they join the synchronization set)
// Clause: IEEE 1516.1-2010 4.15 (Federation Synchronized once all federates of the set achieved the point)
// Target: Sprint 3
func TestVAL4Pending_SyncPoint_LateJoinerAnnouncedAndSynchronized(t *testing.T) {
	srv := newVAL4TestServer(t)
	a := dialVAL4Test(t, srv)
	a.createAndJoin(clause4Federation, "A")
	a.expectType("4.11", NativeMsgRegisterSyncPoint, registerPayload(t, "P1"), NativeMsgSuccessOK)
	a.expectLabelNotification("4.12", common.NativeMsgSyncPointRegSucceeded)
	a.expectAnnounce("4.13 announce to A", "P1")

	late := dialVAL4Test(t, srv)
	late.joinVAL4(clause4Federation, "Late")
	late.expectAnnounce("4.13 announce to the federate that joined later", "P1")
	a.expectType("4.14 A", NativeMsgAchieveSyncPoint, labelPayload(t, "P1"), NativeMsgSuccessOK)
	late.expectType("4.14 Late", NativeMsgAchieveSyncPoint, labelPayload(t, "P1"), NativeMsgSuccessOK)
	for _, c := range []*val4TestConn{a, late} {
		if got := c.expectLabelNotification("4.15 federation synchronized", NativeMsgFederationSynchronized); got != "P1" {
			t.Fatalf("4.15: label %q, want P1", got)
		}
	}
}

// Clause: IEEE 1516.1-2010 4.9 (4.9.1 a: without a federate name, the RTI assigns a unique name)
// Target: Sprint 3
func TestVAL4Pending_Join_EmptyNameAssignedByRTI(t *testing.T) {
	srv := newVAL4TestServer(t)
	a := dialVAL4Test(t, srv)
	a.createAndJoin(clause4Federation, "A")
	b := dialVAL4Test(t, srv)
	b.expectType("4.9 join without a federate name", NativeMsgJoin,
		mustMarshal(t, common.JoinFederationPayload{FederateType: "t", FederationName: clause4Federation}), NativeMsgJoinSuccess)
}

// Clause: IEEE 1516.1-2010 4.11 (4.11.5 declares no exception for a label in use)
// Clause: IEEE 1516.1-2010 4.12 (the result of the registration goes through the callback; a negative
// registration has no other consequence, 4.12.4 b)
// Target: Sprint 3
func TestVAL4Pending_SyncPoint_RepeatedLabelHasNoException(t *testing.T) {
	a := dialVAL4Test(t, newVAL4TestServer(t))
	a.createAndJoin(clause4Federation, "A")
	a.expectType("4.11", NativeMsgRegisterSyncPoint, registerPayload(t, "P1"), NativeMsgSuccessOK)
	a.expectType("4.11 repeated label, no exception", NativeMsgRegisterSyncPoint, registerPayload(t, "P1"), NativeMsgSuccessOK)
}
