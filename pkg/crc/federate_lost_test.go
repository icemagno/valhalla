package crc

// Lost federate (T0.4.0.10.5a.2.1). IEEE 1516.1-2010 4.1.5: when a joined federate is lost, the RTI
// processes a resign on its behalf, and the federation continues as if the federate itself had resigned.
// Any end of the read loop of a joined federate (EOF, net.ErrClosed, connection reset or abort, protocol
// error) follows the same lost-federate path. The resign action is the one the CRC applies today, a
// schedule decision and not a conformance claim: the divergences (Automatic Resign Directive, deletion of
// the objects of the last federate, HLAreportFederateLost, synchronization after a resign, anti-stall
// watchdog) are in federate_lost_pending_test.go.
//
// Every test that starts a server turns the anti-stall watchdog off explicitly: with it on, a silent
// regulator is excluded from the time advance after 2 s, so a released advance would not prove the resign.

import (
	"bytes"
	"errors"
	"io"
	"net"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/icemagno/valhalla/pkg/common"
	"github.com/icemagno/valhalla/pkg/crc/core"
	"github.com/icemagno/valhalla/pkg/crc/portico/wire"
	"github.com/icemagno/valhalla/pkg/logger"
)

const lostFederation = "LostFed"

// abortConn closes the connection with SO_LINGER 0: the peer receives a TCP RST instead of a FIN, on
// Windows and on Linux, so the server read fails with a reset instead of EOF.
func abortConn(t *testing.T, c net.Conn) {
	t.Helper()
	tc, ok := c.(*net.TCPConn)
	if !ok {
		t.Fatalf("connection %T is not TCP", c)
	}
	if err := tc.SetLinger(0); err != nil {
		t.Fatalf("SetLinger(0): %v", err)
	}
	if err := tc.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
}

// newLostTestServer starts a CRC with the multiplexed port (VAL4) and a dedicated Portico port, with the
// default configuration (anti-stall watchdog on); each test decides about the watchdog explicitly.
func newLostTestServer(t *testing.T) *Server {
	t.Helper()
	srv := NewServer("127.0.0.1:0")
	srv.SetPorticoAddr("127.0.0.1:0")
	if err := srv.Start(); err != nil {
		t.Fatalf("Server.Start: %v", err)
	}
	t.Cleanup(func() { _ = srv.Stop() })
	return srv
}

// serverConnCount is the number of connections the server still serves.
func serverConnCount(srv *Server) int {
	srv.connsMu.Lock()
	defer srv.connsMu.Unlock()
	return len(srv.conns)
}

// waitServerConns waits until the server serves exactly want connections, that is, until the handlers of
// the closed connections have returned. The test fails if the deadline expires.
func waitServerConns(t *testing.T, srv *Server, want int) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for serverConnCount(srv) != want {
		if time.Now().After(deadline) {
			t.Fatalf("server still serves %d connections after 5 s, want %d", serverConnCount(srv), want)
		}
		time.Sleep(time.Millisecond)
	}
}

// captureModuleLog sends the log of one module to a buffer until the end of the test.
func captureModuleLog(t *testing.T, l logger.Logger) *lockedBuffer {
	t.Helper()
	buf := &lockedBuffer{}
	l.SetOutput(buf)
	t.Cleanup(func() {
		logger.Flush()
		l.SetOutput(os.Stdout)
	})
	return buf
}

// flushedLog returns the captured log after writing every queued message.
func flushedLog(buf *lockedBuffer) string {
	logger.Flush()
	return buf.String()
}

// joinVAL4 joins the federate and returns its handle.
func (c *val4TestConn) joinVAL4(federation, federate string) uint32 {
	c.t.Helper()
	hdr, _ := c.request(NativeMsgJoin, common.FlagNativeSSZ,
		mustMarshal(c.t, common.JoinFederationPayload{FederateName: federate, FederateType: "t", FederationName: federation}))
	if hdr.MsgType != NativeMsgJoinSuccess {
		c.t.Fatalf("4.9 join of %s: response type %d, want %d", federate, hdr.MsgType, NativeMsgJoinSuccess)
	}
	return hdr.FederateID
}

// porticoTestConn is a minimal Portico client over the dedicated Portico port.
type porticoTestConn struct {
	t      *testing.T
	conn   net.Conn
	sess   *PorticoSession
	nextID uint16
}

func dialPorticoTest(t *testing.T, srv *Server) *porticoTestConn {
	t.Helper()
	conn, err := net.Dial("tcp", srv.PorticoAddr().String())
	if err != nil {
		t.Fatalf("Dial: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	// Server-first handshake: 0xBEEF and the length of the welcome text, the welcome text and 0xFEED; the
	// client answers 0xFEED.
	_ = conn.SetReadDeadline(time.Now().Add(5 * time.Second))
	greeting := make([]byte, 8+len(PorticoWelcomeMsg)+4)
	if _, err := io.ReadFull(conn, greeting); err != nil {
		t.Fatalf("Portico greeting: %v", err)
	}
	_ = conn.SetReadDeadline(time.Time{})
	if _, err := conn.Write([]byte{0x00, 0x00, 0xFE, 0xED}); err != nil {
		t.Fatalf("Portico 0xFEED: %v", err)
	}
	return &porticoTestConn{t: t, conn: conn, sess: NewPorticoSession(conn), nextID: 100}
}

// request sends a control request and returns the control response with the same request id, skipping
// notifications.
func (c *porticoTestConn) request(msgType wire.MessageType, payload []byte) wire.Header {
	c.t.Helper()
	c.nextID++
	reqID := c.nextID
	if err := c.sess.SendPacket(wire.NewControlRequest(msgType, reqID, 0, 0, uint32(len(payload))), payload); err != nil {
		c.t.Fatalf("send of %s: %v", msgType, err)
	}
	_ = c.conn.SetReadDeadline(time.Now().Add(5 * time.Second))
	defer func() { _ = c.conn.SetReadDeadline(time.Time{}) }()
	for {
		hdr, _, err := c.sess.ReadPacket(c.conn)
		if err != nil {
			c.t.Fatalf("response to %s: %v", msgType, err)
		}
		if (hdr.CallType == wire.CallTypeControlResponseOK || hdr.CallType == wire.CallTypeControlResponseErr) && hdr.RequestId == reqID {
			return hdr
		}
	}
}

// expectOK sends the request and requires a ControlResponseOK.
func (c *porticoTestConn) expectOK(clause string, msgType wire.MessageType, obj *wire.JavaObject) {
	c.t.Helper()
	var payload []byte
	if obj != nil {
		var err error
		if payload, err = wire.SerializePorticoControlMessage(obj); err != nil {
			c.t.Fatalf("%s: serialization: %v", clause, err)
		}
	}
	if hdr := c.request(msgType, payload); hdr.CallType != wire.CallTypeControlResponseOK {
		c.t.Fatalf("%s: response %s, want ControlResponseOK", clause, hdr.CallType)
	}
}

func (c *porticoTestConn) join(federation, federate string) {
	c.t.Helper()
	c.expectOK("4.9", wire.MsgJoinFederation, wire.NewJoinFederationObject(federation, federate, "ieee1516e"))
}

// federateNames lists the federates still joined to the federation.
func federateNames(t *testing.T, srv *Server, federation string) []string {
	t.Helper()
	fed, ok := srv.fedManager.GetFederation(federation)
	if !ok {
		t.Fatalf("federation %s not found", federation)
	}
	var names []string
	for _, f := range fed.GetAllFederates() {
		names = append(names, f.Name)
	}
	return names
}

// requireLostAndResigned checks the effects of the resign on behalf of the lost regulator, seen by A,
// constrained with an advance to 10 pending: A receives the grant (4.1.5: the lost federate no longer holds
// the advance of the others), the lost federate is no longer joined, and after A resigns the federation
// can be destroyed (4.6).
func requireLostAndResigned(t *testing.T, srv *Server, a *val4TestConn, lost string) {
	t.Helper()
	var grant common.TimeFloat64Payload
	if err := grant.UnmarshalBinary(a.expectNotification("4.1.5 grant released by the lost federate", NativeMsgTimeAdvanceGrant)); err != nil || grant.Time != 10 {
		t.Fatalf("8.13 grant: time %v, err %v; want 10", grant.Time, err)
	}
	if names := federateNames(t, srv, lostFederation); len(names) != 1 || names[0] != "A" {
		t.Fatalf("4.1.5 joined federates %v, want only A (%s lost)", names, lost)
	}
	a.expectType("4.10", NativeMsgResign, mustMarshal(t, common.ResignFederationPayload{}), NativeMsgSuccessOK)
	a.expectType("4.6", NativeMsgDestroyFederation, mustMarshal(t, common.FederationExecutionPayload{FederationName: lostFederation}), NativeMsgSuccessOK)
}

// Ways in which the connection of a joined federate ends without a resign.
var lossCases = []struct {
	name string
	val4 func(t *testing.T, c *val4TestConn)
	port func(t *testing.T, c *porticoTestConn)
}{
	{
		name: "orderly close",
		val4: func(t *testing.T, c *val4TestConn) { _ = c.conn.Close() },
		port: func(t *testing.T, c *porticoTestConn) { _ = c.conn.Close() },
	},
	{
		name: "connection reset",
		val4: func(t *testing.T, c *val4TestConn) { abortConn(t, c.conn) },
		port: func(t *testing.T, c *porticoTestConn) { abortConn(t, c.conn) },
	},
	{
		// The server ends the connection on a protocol error: a VAL4 header that declares a payload above
		// the maximum, or a Portico bundle with an invalid magic.
		name: "protocol error",
		val4: func(t *testing.T, c *val4TestConn) {
			hdr := common.WriteNativeHeader(NativeHeader{Magic: NativeHeaderMagic, Version: NativeProtocolVer, Flags: common.FlagNativeSSZ,
				MsgType: NativeMsgHeartbeat, PayloadLen: common.MaxNativePayloadLen + 1})
			if _, err := c.conn.Write(hdr[:]); err != nil {
				t.Fatalf("oversized header: %v", err)
			}
		},
		port: func(t *testing.T, c *porticoTestConn) {
			if _, err := c.conn.Write([]byte{0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x10}); err != nil {
				t.Fatalf("invalid bundle magic: %v", err)
			}
		},
	},
}

// Clause: IEEE 1516.1-2010 4.1.5 (fault tolerance support): lost VAL4 federate.
func TestFederateLost_VAL4(t *testing.T) {
	for _, lc := range lossCases {
		t.Run(lc.name, func(t *testing.T) {
			srv := newLostTestServer(t)
			// Watchdog off: only the resign of the lost federate may release the advance of A.
			srv.EnableAntiStall(false)
			a := dialVAL4Test(t, srv)
			a.createAndJoin(lostFederation, "A")
			b := dialVAL4Test(t, srv)
			b.joinVAL4(lostFederation, "B")
			pendingAdvance(t, a, b)
			lc.val4(t, b)
			requireLostAndResigned(t, srv, a, "B")
		})
	}
}

// Clause: IEEE 1516.1-2010 4.1.5 (fault tolerance support): lost Portico federate, in a federation shared
// with a VAL4 federate.
func TestFederateLost_Portico(t *testing.T) {
	for _, lc := range lossCases {
		t.Run(lc.name, func(t *testing.T) {
			srv := newLostTestServer(t)
			// Watchdog off: only the resign of the lost federate may release the advance of A.
			srv.EnableAntiStall(false)
			a := dialVAL4Test(t, srv)
			a.createAndJoin(lostFederation, "A")
			b := dialPorticoTest(t, srv)
			b.join(lostFederation, "B")
			// B regulates (lookahead 0, at time 0) and A, constrained, requests an advance to 10.
			b.expectOK("8.2", wire.MsgEnableTimeRegulation, nil)
			a.expectType("8.5", NativeMsgEnableTimeConstrained, nil, NativeMsgTimeConstrainedEnabled)
			a.expectType("8.8", NativeMsgTimeAdvanceRequest, timePayload(t, 10), NativeMsgSuccessOK)
			lc.port(t, b)
			requireLostAndResigned(t, srv, a, "B")
		})
	}
}

// Valhalla choice, stronger than the standard, not a conformance proof (it does not count in the matrix).
// IEEE 1516.1-2010 4.1.5 only requires the delivery of the reliable TSO messages of the lost federate with
// timestamps up to its "last known good logical timestamp", which the RTI determines; later ones "may or
// may not" be delivered. The CRC delivers every TSO message it accepted (answered with success) before the
// loss, in time order and before the grant that covers its time; this test fixes that choice.
func TestFederateLost_AcceptedTSODelivered(t *testing.T) {
	for _, lc := range lossCases {
		t.Run(lc.name, func(t *testing.T) {
			e := newClause6Env(t)
			// Watchdog off: only the resign of the lost federate may release the advance of A.
			e.srv.EnableAntiStall(false)
			e.a.expectType("5.8", NativeMsgSubscribeInteractionClass,
				mustMarshal(t, common.SubscribeInteractionClassPayload{ClassHandle: e.inter, Active: true}), NativeMsgSuccessOK)
			e.b.expectType("5.4", NativeMsgPublishInteractionClass, mustMarshal(t, common.InteractionClassPayload{ClassHandle: e.inter}), NativeMsgSuccessOK)
			e.b.expectType("8.2", NativeMsgEnableTimeRegulation, timePayload(t, 1), NativeMsgTimeRegulationEnabled)
			e.a.expectType("8.5", NativeMsgEnableTimeConstrained, nil, NativeMsgTimeConstrainedEnabled)
			e.b.expectType("6.12", NativeMsgSendInteraction, mustMarshal(t, common.SendInteractionPayload{
				ClassHandle: e.inter, Parameters: map[common.ParameterHandle][]byte{e.param: {7}}, HasTime: true, Time: 5}), NativeMsgSuccessOK)
			e.a.expectType("8.8", NativeMsgTimeAdvanceRequest, timePayload(t, 10), NativeMsgSuccessOK)
			lc.val4(t, e.b)

			var received common.SendInteractionPayload
			if err := received.UnmarshalBinary(e.a.expectNotification("6.13 TSO of the lost federate", NativeMsgReceiveInteraction)); err != nil {
				t.Fatalf("6.13 payload: %v", err)
			}
			if received.ClassHandle != e.inter || !received.HasTime || received.Time != 5 || !bytes.Equal(received.Parameters[e.param], []byte{7}) {
				t.Fatalf("6.13: received %+v, want class %d at time 5 with p=7", received, e.inter)
			}
			var grant common.TimeFloat64Payload
			if err := grant.UnmarshalBinary(e.a.expectNotification("8.13 grant after the TSO", NativeMsgTimeAdvanceGrant)); err != nil || grant.Time != 10 {
				t.Fatalf("8.13 grant: time %v, err %v; want 10", grant.Time, err)
			}
		})
	}
}

// Clause: IEEE 1516.1-2010 4.10: after an explicit resign, the end of the connection is not a loss: no
// second resign, and a log line distinct from the lost-federate one.
func TestFederateLost_ExplicitResignThenClose_NoSecondResign(t *testing.T) {
	nativeLog := captureModuleLog(t, logCRCNative)
	porticoLog := captureModuleLog(t, logCRCPortico)
	srv := newLostTestServer(t)
	// Watchdog off: no federate of this test regulates, but the decision is explicit in every test.
	srv.EnableAntiStall(false)
	a := dialVAL4Test(t, srv)
	a.createAndJoin(lostFederation, "A")

	b := dialVAL4Test(t, srv)
	bID := b.joinVAL4(lostFederation, "B")
	b.expectType("4.10", NativeMsgResign, mustMarshal(t, common.ResignFederationPayload{}), NativeMsgSuccessOK)
	abortConn(t, b.conn)

	c := dialPorticoTest(t, srv)
	c.join(lostFederation, "C")
	cID := federateID(t, srv, "C")
	c.expectOK("4.10", wire.MsgResignFederation, wire.NewResignFederationObject(lostFederation, "C", "ieee1516e", "NO_ACTION"))
	_ = c.conn.Close()

	waitServerConns(t, srv, 1)
	requireOneEnd(t, flushedLog(nativeLog), bID, "disconnected after resigning")
	requireOneEnd(t, flushedLog(porticoLog), uint32(cID), "disconnected after resigning")
	if names := federateNames(t, srv, lostFederation); len(names) != 1 || names[0] != "A" {
		t.Fatalf("joined federates %v, want only A", names)
	}
}

// Clause: IEEE 1516.1-2010 4.10 and 4.1.5: a resign and the loss of the connection at the same time
// produce exactly one resign: either the explicit one, followed by the disconnection, or the one on behalf
// of the lost federate (the reset may discard the request before the server reads it).
func TestFederateLost_ResignAndResetTogether_ExactlyOneResign(t *testing.T) {
	nativeLog := captureModuleLog(t, logCRCNative)
	srv := newLostTestServer(t)
	// Watchdog off: no federate of this test regulates, but the decision is explicit in every test.
	srv.EnableAntiStall(false)
	a := dialVAL4Test(t, srv)
	a.createAndJoin(lostFederation, "A")
	b := dialVAL4Test(t, srv)
	bID := b.joinVAL4(lostFederation, "B")

	if err := b.sess.SendMessage(NativeHeader{Magic: NativeHeaderMagic, Version: NativeProtocolVer, Flags: common.FlagNativeSSZ,
		MsgType: NativeMsgResign, ReqID: 1}, mustMarshal(t, common.ResignFederationPayload{})); err != nil {
		t.Fatalf("resign: %v", err)
	}
	abortConn(t, b.conn)

	waitServerConns(t, srv, 1)
	log := flushedLog(nativeLog)
	graceful := strings.Contains(log, logTag(bID, "resigned gracefully"))
	lost := strings.Contains(log, logTag(bID, "lost"))
	if graceful == lost {
		t.Fatalf("want exactly one resign of federate %d (graceful %v, lost %v); log:\n%s", bID, graceful, lost, log)
	}
	if strings.Contains(log, "failed to resign") {
		t.Fatalf("second resign attempted; log:\n%s", log)
	}
	if names := federateNames(t, srv, lostFederation); len(names) != 1 || names[0] != "A" {
		t.Fatalf("joined federates %v, want only A", names)
	}
}

// Clause: IEEE 1516.1-2010 4.1.5: stopping the server with several federates connected ends every
// connection, resigns every federate on its behalf and does not hang, also when the resigns release time
// advances of the others.
func TestFederateLost_StopWithManyFederates_NoHang(t *testing.T) {
	srv := newLostTestServer(t)
	// Watchdog off: the grants released during Stop must come from the resigns, as in the other tests.
	srv.EnableAntiStall(false)
	a := dialVAL4Test(t, srv)
	a.createAndJoin(lostFederation, "A")
	reg := dialVAL4Test(t, srv)
	reg.joinVAL4(lostFederation, "Reg")
	pendingAdvance(t, a, reg)
	for _, name := range []string{"V1", "V2", "V3"} {
		dialVAL4Test(t, srv).joinVAL4(lostFederation, name)
	}
	for _, name := range []string{"P1", "P2"} {
		dialPorticoTest(t, srv).join(lostFederation, name)
	}

	done := make(chan error, 1)
	go func() { done <- srv.Stop() }()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("Stop: %v", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("Stop did not return in 10 s with 7 federates connected")
	}
	if n := serverConnCount(srv); n != 0 {
		t.Fatalf("%d connections left after Stop", n)
	}
	if names := federateNames(t, srv, lostFederation); len(names) != 0 {
		t.Fatalf("federates %v still joined after Stop", names)
	}
}

// federateID returns the handle of the joined federate with the given name.
func federateID(t *testing.T, srv *Server, name string) int32 {
	t.Helper()
	fed, ok := srv.fedManager.GetFederation(lostFederation)
	if !ok {
		t.Fatalf("federation %s not found", lostFederation)
	}
	for _, f := range fed.GetAllFederates() {
		if f.Name == name {
			return f.ID
		}
	}
	t.Fatalf("federate %s not joined", name)
	return 0
}

func logTag(id uint32, what string) string {
	return "Federate [" + strconv.FormatUint(uint64(id), 10) + "] " + what
}

// requireOneEnd requires the log line of how the connection of federate id ended, and forbids the line of
// the other way and any second resign.
func requireOneEnd(t *testing.T, log string, id uint32, want string) {
	t.Helper()
	if !strings.Contains(log, logTag(id, want)) {
		t.Fatalf("missing %q; log:\n%s", logTag(id, want), log)
	}
	if strings.Contains(log, logTag(id, "lost")) {
		t.Fatalf("federate %d logged as lost after an explicit resign; log:\n%s", id, log)
	}
	if strings.Contains(log, "failed to resign") {
		t.Fatalf("second resign attempted; log:\n%s", log)
	}
}

// Clause: IEEE 1516.1-2010 4.1.5: when the lost federate is no longer in the federation (it left by another
// path before the end of its connection), the failed resign is logged and not hidden.
func TestEndOfConnection_FederateAlreadyGone_Logged(t *testing.T) {
	nativeLog := captureModuleLog(t, logCRCNative)
	fed, _, _ := setupTestFederation(t)
	endOfConnection(logCRCNative, fed, 99, 0, errors.New("connection reset by peer"))
	log := flushedLog(nativeLog)
	for _, want := range []string{"Federate [99] lost (connection reset by peer)", "failed to resign lost federate 99"} {
		if !strings.Contains(log, want) {
			t.Fatalf("missing %q; log:\n%s", want, log)
		}
	}
}

// Clause: IEEE 1516.1-2010 4.1.5 and 8.13: a grant computed for a federate that left the federation before
// the dispatch (for example, resigned on its behalf while the server stops) is skipped, and the grants of
// the federates still joined are delivered. Deterministic coverage of the skip, which the end-to-end tests
// reach only by the order in which connections close.
func TestDispatchTimeGrants_FederateNoLongerJoined_Skipped(t *testing.T) {
	fed, sess1, sess2 := setupTestFederation(t)
	ids := map[string]int32{}
	for _, f := range fed.GetAllFederates() {
		ids[f.Name] = f.ID
	}
	if _, err := fed.Resign(ids["Fed2"]); err != nil {
		t.Fatalf("Resign Fed2: %v", err)
	}
	before2 := len(sess2.notifs)
	dispatchTimeGrants(fed, []core.TimeGrantEvent{
		{Federate: common.FederateHandle(ids["Fed2"]), Time: 5},
		{Federate: common.FederateHandle(ids["Fed1"]), Time: 7},
	})
	if len(sess2.notifs) != before2 {
		t.Fatalf("8.13: federate no longer joined received %v", sess2.notifs[before2:])
	}
	if len(sess1.notifs) != 1 || sess1.notifs[0] != NativeMsgTimeAdvanceGrant {
		t.Fatalf("8.13: joined federate received %v, want one TimeAdvanceGrant", sess1.notifs)
	}
	var grant common.TimeFloat64Payload
	if err := grant.UnmarshalBinary(sess1.payloads[0]); err != nil || grant.Time != 7 {
		t.Fatalf("8.13: grant time %v, err %v; want 7", grant.Time, err)
	}
}
