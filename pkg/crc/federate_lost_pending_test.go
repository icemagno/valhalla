//go:build conformance_pending

package crc

// Quarantine (6.6): pre-existing divergences around the lost federate and the resign (T0.4.0.10.5a.2.1),
// found when the lost-federate path was measured against IEEE 1516.1-2010 4.1.5 and 4.10.

import (
	"encoding/binary"
	"errors"
	"io"
	"net"
	"testing"
	"time"

	"github.com/icemagno/valhalla/pkg/common"
)

// VAL4 values of the ResignAction used by these tests: the order of the ResignAction enumeration of the
// Java API (IEEE 1516.1-2010 12.11.5.5). The VAL4 encoding of the ResignAction is not defined yet: the CRC
// ignores the byte (native_dispatchers.go, NativeMsgResign); its definition belongs to Sprint 3.
const (
	resignActionDeleteObjects uint8 = 1
	resignActionNoAction      uint8 = 5
)

// Clause: IEEE 1516.1-2010 4.1.5 (the resign on behalf of the lost federate restarts the federation-wide
// synchronized operations "as if the lost federate itself had resigned")
// Clause: IEEE 1516.1-2010 4.13 (federates that resign before the federation synchronizes are removed from
// the synchronization set)
// Clause: IEEE 1516.1-2010 4.15 (Federation Synchronized once all federates of the set achieved the point)
// Target: Sprint 3
func TestFederateLost_SynchronizationPointCompletes(t *testing.T) {
	for _, lc := range lossCases {
		t.Run(lc.name, func(t *testing.T) {
			srv := newLostTestServer(t)
			// Watchdog off: no federate of this test regulates, but the decision is explicit in every test.
			srv.EnableAntiStall(false)
			a, b := syncPointWithBPending(t, srv)
			lc.val4(t, b)
			requireOnlyAJoined(t, srv)
			requireSynchronized(t, a, "after the loss of B")
		})
	}
}

// Clause: IEEE 1516.1-2010 4.10 (Resign Federation Execution)
// Clause: IEEE 1516.1-2010 4.13 (federates that resign before the federation synchronizes are removed from
// the synchronization set)
// Clause: IEEE 1516.1-2010 4.15 (Federation Synchronized once all federates of the set achieved the point)
// Target: Sprint 3
func TestVAL4Pending_Resign_SynchronizationPointCompletes(t *testing.T) {
	srv := newLostTestServer(t)
	// Watchdog off: no federate of this test regulates, but the decision is explicit in every test.
	srv.EnableAntiStall(false)
	a, b := syncPointWithBPending(t, srv)
	b.expectType("4.10", NativeMsgResign, mustMarshal(t, common.ResignFederationPayload{ResignAction: resignActionNoAction}), NativeMsgSuccessOK)
	// The resign ends before its response, so B is already out of the federation.
	if names := federateNames(t, srv, lostFederation); len(names) != 1 || names[0] != "A" {
		t.Fatalf("joined federates %v, want only A: B was not resigned", names)
	}
	requireSynchronized(t, a, "after the resign of B")
}

// syncPointWithBPending joins A and B, registers P1 for all federates and leaves only B without achieving it.
func syncPointWithBPending(t *testing.T, srv *Server) (a, b *val4TestConn) {
	t.Helper()
	a = dialVAL4Test(t, srv)
	a.createAndJoin(lostFederation, "A")
	b = dialVAL4Test(t, srv)
	b.joinVAL4(lostFederation, "B")
	a.expectType("4.11", NativeMsgRegisterSyncPoint, mustMarshal(t, common.RegisterSyncPointPayload{Label: "P1"}), NativeMsgSuccessOK)
	a.expectNotification("4.12 registration succeeded", common.NativeMsgSyncPointRegSucceeded)
	a.expectNotification("4.13 announce to A", NativeMsgAnnounceSyncPoint)
	b.expectNotification("4.13 announce to B", NativeMsgAnnounceSyncPoint)
	a.expectType("4.14", NativeMsgAchieveSyncPoint, mustMarshal(t, common.SyncPointLabelPayload{Label: "P1"}), NativeMsgSuccessOK)
	return a, b
}

// requireOnlyAJoined waits until the server served the end of the connection of B and requires B out of
// the federation, so that a failure afterwards comes from the divergence under test and not from a missing
// resign.
func requireOnlyAJoined(t *testing.T, srv *Server) {
	t.Helper()
	waitServerConns(t, srv, 1)
	if names := federateNames(t, srv, lostFederation); len(names) != 1 || names[0] != "A" {
		t.Fatalf("joined federates %v, want only A: B was not resigned", names)
	}
}

// requireSynchronized requires Federation Synchronized for P1 at A. The federate that left is no longer in
// the synchronization set (4.13), so it is not reported as failed (4.15): the VAL4 payload carries only the
// label today, and the set of failed federates is a separate divergence of the 4.15 row.
func requireSynchronized(t *testing.T, a *val4TestConn, when string) {
	t.Helper()
	var synced common.SyncPointLabelPayload
	if err := synced.UnmarshalBinary(a.expectNotification("4.15 "+when, NativeMsgFederationSynchronized)); err != nil || synced.Label != "P1" {
		t.Fatalf("4.15 %s: label %q, err %v; want P1", when, synced.Label, err)
	}
}

// objectEnv is a federation created with the given FOM modules, with A subscribed to a class and B
// publishing it.
type objectEnv struct {
	srv   *Server
	a, b  *val4TestConn
	class common.ObjectClassHandle
	attr  common.AttributeHandle
}

func newObjectEnv(t *testing.T, foms []string, className, attrName string, withA bool) *objectEnv {
	t.Helper()
	srv := newLostTestServer(t)
	// Watchdog off: no federate of these tests regulates, but the decision is explicit in every test.
	srv.EnableAntiStall(false)
	b := dialVAL4Test(t, srv)
	b.expectType("4.5", NativeMsgCreateFederation,
		mustMarshal(t, common.FederationExecutionPayload{FederationName: lostFederation, FOMModules: foms}), NativeMsgSuccessOK)
	b.joinVAL4(lostFederation, "B")
	fed, ok := srv.fedManager.GetFederation(lostFederation)
	if !ok {
		t.Fatal("federation not found")
	}
	cls, ok := fed.OMT().GetObjectClassByName(className)
	if !ok {
		t.Fatalf("class %s not loaded", className)
	}
	attr, err := fed.OMT().ResolveAttributeByName(cls.Handle, attrName)
	if err != nil {
		t.Fatalf("attribute %s: %v", attrName, err)
	}
	e := &objectEnv{srv: srv, b: b, class: cls.Handle, attr: attr.Handle}
	if withA {
		e.a = dialVAL4Test(t, srv)
		e.a.joinVAL4(lostFederation, "A")
		e.a.expectType("5.6", NativeMsgSubscribeObjectClassAttrs, mustMarshal(t, common.SubscribeObjectClassPayload{
			ClassHandle: e.class, AttributeHandles: []common.AttributeHandle{e.attr}, Active: true}), NativeMsgSuccessOK)
	}
	b.expectType("5.2", NativeMsgPublishObjectClass, mustMarshal(t, common.PublishObjectClassPayload{
		ClassHandle: e.class, AttributeHandles: []common.AttributeHandle{e.attr}}), NativeMsgSuccessOK)
	return e
}

// registerByB registers an object instance at B; when A is joined, A must discover it.
func (e *objectEnv) registerByB(t *testing.T) common.ObjectInstanceHandle {
	t.Helper()
	hdr, body := e.b.request(NativeMsgRegisterObject, common.FlagNativeSSZ, mustMarshal(t, common.RegisterObjectInstancePayload{ClassHandle: e.class}))
	if hdr.MsgType != NativeMsgSuccessOK || len(body) != 4 {
		t.Fatalf("6.8 register: response type %d with %d bytes", hdr.MsgType, len(body))
	}
	obj := common.ObjectInstanceHandle(binary.LittleEndian.Uint32(body))
	if e.a != nil {
		var disc common.DiscoverObjectInstancePayload
		if err := disc.UnmarshalBinary(e.a.expectNotification("6.9 discover at A", NativeMsgDiscoverObject)); err != nil || disc.ObjectHandle != obj {
			t.Fatalf("6.9: discovered %d, err %v; want %d", disc.ObjectHandle, err, obj)
		}
	}
	return obj
}

// requireRemoved requires removeObjectInstance (6.11) of obj at A.
func (e *objectEnv) requireRemoved(t *testing.T, clause string, obj common.ObjectInstanceHandle) {
	t.Helper()
	var removed common.RemoveObjectInstancePayload
	if err := removed.UnmarshalBinary(e.a.expectNotification(clause, NativeMsgRemoveObjectInstance)); err != nil || removed.ObjectHandle != obj {
		t.Fatalf("%s: removed %d, err %v; want %d", clause, removed.ObjectHandle, err, obj)
	}
}

// Clause: IEEE 1516.1-2010 4.1.5 (resign on behalf of the lost federate with the current Automatic Resign
// Directive)
// Clause: IEEE 1516.1-2010 4.10 (directive 5: cancel, then delete the objects, then divest)
// Clause: IEEE 1516.2-2010 4.12 (Automatic Resign Action of the FDD switches table; RestaurantProcesses.xml
// sets CancelThenDeleteThenDivest)
// Target: Sprint 8
func TestVAL4Pending_LostFederate_AutomaticResignDirectiveDeletesObjects(t *testing.T) {
	withFOMDir(t, "../../test/foms")
	e := newObjectEnv(t, []string{"RestaurantProcesses.xml"}, "Waiter", "Efficiency", true)
	obj := e.registerByB(t)
	abortConn(t, e.b.conn)
	requireOnlyAJoined(t, e.srv)
	e.requireRemoved(t, "6.11 object of the lost federate deleted by the Automatic Resign Directive", obj)
}

// Clause: IEEE 1516.1-2010 4.10 ("If no other federates are joined to the federation execution, then the
// resigning federate is the last joined federate, and RTI shall process directive 2 as listed in 4.10.1
// regardless of supplied arguments")
// Clause: IEEE 1516.1-2010 4.1.5 (the lost federate is resigned on its behalf, so the same rule applies)
// Target: Sprint 3
func TestVAL4Pending_LastFederate_ResignDeletesObjects(t *testing.T) {
	for _, tc := range []struct {
		name  string
		leave func(t *testing.T, e *objectEnv)
	}{
		{"explicit resign with NO_ACTION", func(t *testing.T, e *objectEnv) {
			e.b.expectType("4.10", NativeMsgResign, mustMarshal(t, common.ResignFederationPayload{ResignAction: resignActionNoAction}), NativeMsgSuccessOK)
		}},
		{"lost by connection reset", func(t *testing.T, e *objectEnv) {
			abortConn(t, e.b.conn)
			waitServerConns(t, e.srv, 0)
			if names := federateNames(t, e.srv, lostFederation); len(names) != 0 {
				t.Fatalf("joined federates %v, want none: B was not resigned", names)
			}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := newObjectEnv(t, []string{clause6FOM}, "A", "x", false)
			e.registerByB(t)
			tc.leave(t, e)
			fed, _ := e.srv.fedManager.GetFederation(lostFederation)
			if objs := fed.GetAllObjects(); len(objs) != 0 {
				t.Fatalf("4.10: %d object instances left after the last federate left, want 0", len(objs))
			}
		})
	}
}

// Clause: IEEE 1516.1-2010 4.10 (directive 2, "Delete all object instances for which the joined federate
// has the delete privilege", with Remove Object Instance at the subscribers)
// Target: Sprint 3
func TestVAL4Pending_Resign_ResignActionDeleteObjectsHonored(t *testing.T) {
	e := newObjectEnv(t, []string{clause6FOM}, "A", "x", true)
	obj := e.registerByB(t)
	e.b.expectType("4.10", NativeMsgResign, mustMarshal(t, common.ResignFederationPayload{ResignAction: resignActionDeleteObjects}), NativeMsgSuccessOK)
	e.requireRemoved(t, "6.11 object deleted by the DELETE_OBJECTS resign action", obj)
}

// Clause: IEEE 1516.1-2010 4.1.5 ("the RTI shall send a separate HLAreportFederateLost MOM interaction
// identifying each lost federate", before the resign on its behalf)
// Target: Sprint 9
func TestVAL4Pending_LostFederate_ReportFederateLost(t *testing.T) {
	e := newObjectEnv(t, []string{clause6FOM}, "A", "x", true)
	fed, _ := e.srv.fedManager.GetFederation(lostFederation)
	report, err := fed.OMT().ResolveInteractionClass("HLAmanager.HLAfederation.HLAreport.HLAreportFederateLost")
	if err != nil {
		t.Fatalf("4.1.5: MOM interaction HLAreportFederateLost not defined in the federation (MIM): %v", err)
	}
	e.a.expectType("5.8", NativeMsgSubscribeInteractionClass,
		mustMarshal(t, common.SubscribeInteractionClassPayload{ClassHandle: report.Handle, Active: true}), NativeMsgSuccessOK)
	abortConn(t, e.b.conn)
	var received common.SendInteractionPayload
	if err := received.UnmarshalBinary(e.a.expectNotification("4.1.5 HLAreportFederateLost", NativeMsgReceiveInteraction)); err != nil || received.ClassHandle != report.Handle {
		t.Fatalf("4.1.5: interaction %d, err %v; want HLAreportFederateLost (%d)", received.ClassHandle, err, report.Handle)
	}
}

// Clause: IEEE 1516.1-2010 8.1.5 (a time-constrained federate is not granted past its GALT, which depends on
// the logical time and lookahead of the time-regulating federates)
// Clause: IEEE 1516.1-2010 4.1.5 (a regulating federate stops holding the others only when it resigns or
// is lost and resigned on its behalf)
// Target: Sprint 6
//
// The anti-stall watchdog (watchdog.go, on by default in production with 2 s) excludes a regulator that has
// been silent in the Granted state for more than 2 s from the time advance of the others, without a resign.
// A regulator that stays silent for 3 s is a normal situation; its next TSO message could arrive in the past
// of the federates that advanced without it.
func TestVAL4Pending_SilentRegulator_HoldsTimeAdvance(t *testing.T) {
	srv := newLostTestServer(t)
	// Watchdog on, with the production values, explicitly: this test measures the watchdog.
	srv.EnableAntiStall(true)
	srv.SetAntiStall(2*time.Second, 200*time.Millisecond)
	a := dialVAL4Test(t, srv)
	a.createAndJoin(lostFederation, "A")
	b := dialVAL4Test(t, srv)
	b.joinVAL4(lostFederation, "B")
	pendingAdvance(t, a, b)

	// B stays silent for 3 s; A must receive nothing (the grant to 10 stays held by B, at time 0 with
	// lookahead 1).
	_ = a.conn.SetReadDeadline(time.Now().Add(3 * time.Second))
	hdr, err := ReadNativeHeader(a.conn)
	if err == nil {
		body := make([]byte, hdr.PayloadLen)
		_, _ = io.ReadFull(a.conn, body)
		t.Fatalf("8.1.5: A received message type %d while the regulator B, still joined, did not advance", hdr.MsgType)
	}
	var netErr net.Error
	if !errors.As(err, &netErr) || !netErr.Timeout() {
		t.Fatalf("8.1.5: reading at A ended with %v, want the 3 s timeout", err)
	}
	if names := federateNames(t, srv, lostFederation); len(names) != 2 {
		t.Fatalf("joined federates %v, want A and B", names)
	}
}
