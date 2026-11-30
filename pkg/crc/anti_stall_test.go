package crc

// Anti-stall watchdog (T0.4.0.10.5a.2.2, TM-040, TM-041). The watchdog (watchdog.go) excludes a regulator
// that has been silent in the Granted state for longer than its timeout from the time advance of the
// others, without a resign. Since T0.4.0.10.5a.2.1 every federate whose connection ends is resigned on its
// behalf, so the watchdog is no longer needed against ghost federates and is off by default.

import (
	"errors"
	"io"
	"net"
	"testing"
	"time"

	"github.com/icemagno/valhalla/pkg/common"
)

// Clause: IEEE 1516.1-2010 8.1.5 (a time-constrained federate is not granted past its GALT, which depends on
// the logical time and lookahead of the time-regulating federates)
// Clause: IEEE 1516.1-2010 4.1.5 (a regulating federate stops holding the others only when it resigns or
// is lost and resigned on its behalf)
//
// With the default configuration, a regulator that stays silent for 3 s, a normal situation, keeps holding
// the advance of the others: its next TSO message could otherwise arrive in their past.
func TestSilentRegulator_HoldsTimeAdvance(t *testing.T) {
	srv := newLostTestServer(t)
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

// Characterization of an operator option of the Valhalla, outside the standard (not a conformance proof):
// when the watchdog is enabled explicitly in NewServer, it still works as before, releasing the advance
// held by a silent regulator after its timeout, without resigning it. Shorter timeout and interval than the
// former production values, so the test is fast.
func TestAntiStall_EnabledByOption_ReleasesSilentRegulator(t *testing.T) {
	srv := NewServer("127.0.0.1:0", WithAntiStall())
	srv.SetAntiStall(300*time.Millisecond, 50*time.Millisecond)
	if err := srv.Start(); err != nil {
		t.Fatalf("Server.Start: %v", err)
	}
	t.Cleanup(func() { stopWhenIdle(t, srv) })
	a := dialVAL4Test(t, srv)
	a.createAndJoin(lostFederation, "A")
	b := dialVAL4Test(t, srv)
	b.joinVAL4(lostFederation, "B")
	pendingAdvance(t, a, b)

	var grant common.TimeFloat64Payload
	if err := grant.UnmarshalBinary(a.expectNotification("watchdog grant", NativeMsgTimeAdvanceGrant)); err != nil || grant.Time != 10 {
		t.Fatalf("grant: time %v, err %v; want 10", grant.Time, err)
	}
	if names := federateNames(t, srv, lostFederation); len(names) != 2 {
		t.Fatalf("joined federates %v, want A and B: the watchdog does not resign", names)
	}
}
