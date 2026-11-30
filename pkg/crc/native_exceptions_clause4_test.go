package crc

// VAL4 error responses of the clause 4 services and of the protocol errors (T0.4.0.3, TM-020): each
// send carries the exception of the standard declared in the service throws clause, or RTIinternalError.

import (
	"io"
	"net"
	"testing"
	"time"

	"github.com/icemagno/valhalla/pkg/common"
)

type val4TestConn struct {
	t      *testing.T
	conn   net.Conn
	sess   *NativeSession
	nextID uint16
}

func newVAL4TestServer(t *testing.T) *Server {
	t.Helper()
	srv := NewServer("127.0.0.1:0")
	if err := srv.Start(); err != nil {
		t.Fatalf("Server.Start: %v", err)
	}
	t.Cleanup(func() { stopWhenIdle(t, srv) })
	return srv
}

// closeAndWaitServer closes a client connection and waits until the server no longer serves it (ordered
// shutdown, T0.4.0.10.5a.2). A connection leaves the server set only in the deferred function of the
// goroutine that serves it (server.go), which runs after the handler returned; the handler returns only
// after endOfConnection resigned the federate and dispatched, synchronously, the grants the resign
// releases (federate_lost.go, models.go). So, when the condition holds, the CRC finished everything this
// connection caused. The wait polls that observable condition, without a fixed sleep, and reports a failure
// if it does not hold within 5 s.
func closeAndWaitServer(t *testing.T, srv *Server, c net.Conn) {
	t.Helper()
	client := c.LocalAddr().String()
	_ = c.Close()
	deadline := time.Now().Add(5 * time.Second)
	for serverServes(srv, client) {
		if time.Now().After(deadline) {
			t.Errorf("server still serves the connection from %s 5 s after the client closed it", client)
			return
		}
		time.Sleep(time.Millisecond)
	}
}

// serverServes reports whether the server still serves the connection whose client address is client.
func serverServes(srv *Server, client string) bool {
	srv.connsMu.Lock()
	defer srv.connsMu.Unlock()
	for c := range srv.conns {
		if c.RemoteAddr().String() == client {
			return true
		}
	}
	return false
}

// stopWhenIdle waits until the server serves no connection and then stops it. A connection still served
// after 5 s is reported as a failure, and the server is stopped anyway.
func stopWhenIdle(t *testing.T, srv *Server) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for serverConnCount(srv) > 0 {
		if time.Now().After(deadline) {
			t.Errorf("server still serves %d connections 5 s after the test closed its clients", serverConnCount(srv))
			break
		}
		time.Sleep(time.Millisecond)
	}
	_ = srv.Stop()
}

func dialVAL4Test(t *testing.T, srv *Server) *val4TestConn {
	t.Helper()
	conn, err := net.Dial("tcp", srv.Addr().String())
	if err != nil {
		t.Fatalf("Dial: %v", err)
	}
	t.Cleanup(func() { closeAndWaitServer(t, srv, conn) })
	if _, err := conn.Write([]byte("VAL4")); err != nil {
		t.Fatalf("preamble: %v", err)
	}
	return &val4TestConn{t: t, conn: conn, sess: NewNativeSession(conn), nextID: 100}
}

// request sends a message and returns the response with the same ReqID, skipping notifications (ReqID 0).
func (c *val4TestConn) request(msgType, flags uint8, payload []byte) (NativeHeader, []byte) {
	c.t.Helper()
	c.nextID++
	reqID := c.nextID
	hdr := NativeHeader{Magic: NativeHeaderMagic, Version: NativeProtocolVer, Flags: flags, MsgType: msgType, ReqID: reqID}
	if err := c.sess.SendMessage(hdr, payload); err != nil {
		c.t.Fatalf("send of type %d: %v", msgType, err)
	}
	_ = c.conn.SetReadDeadline(time.Now().Add(5 * time.Second))
	defer func() { _ = c.conn.SetReadDeadline(time.Time{}) }()
	for {
		resp, err := ReadNativeHeader(c.conn)
		if err != nil {
			c.t.Fatalf("response to type %d: %v", msgType, err)
		}
		body := make([]byte, resp.PayloadLen)
		if _, err := io.ReadFull(c.conn, body); err != nil {
			c.t.Fatalf("payload of the response to type %d: %v", msgType, err)
		}
		if resp.ReqID == reqID {
			return resp, body
		}
	}
}

func (c *val4TestConn) expectException(clause string, msgType, flags uint8, payload []byte, want common.ExceptionCode) {
	c.t.Helper()
	hdr, body := c.request(msgType, flags, payload)
	if hdr.MsgType != NativeMsgError {
		c.t.Fatalf("%s: response type %d, want error (%d) with %s", clause, hdr.MsgType, NativeMsgError, want.Name())
	}
	var resp common.ErrorResponsePayload
	if err := resp.UnmarshalBinary(body); err != nil {
		c.t.Fatalf("%s: error payload: %v", clause, err)
	}
	if resp.ErrorCode != want {
		c.t.Fatalf("%s: exception %d (%q), want %d (%s); message %q",
			clause, resp.ErrorCode, resp.ErrorCode.Name(), want, want.Name(), resp.Message)
	}
}

// expectNotification reads the next message and requires a notification (ReqID 0) of the given type.
func (c *val4TestConn) expectNotification(clause string, want uint8) []byte {
	c.t.Helper()
	_ = c.conn.SetReadDeadline(time.Now().Add(5 * time.Second))
	defer func() { _ = c.conn.SetReadDeadline(time.Time{}) }()
	hdr, err := ReadNativeHeader(c.conn)
	if err != nil {
		c.t.Fatalf("%s: notification of type %d: %v", clause, want, err)
	}
	body := make([]byte, hdr.PayloadLen)
	if _, err := io.ReadFull(c.conn, body); err != nil {
		c.t.Fatalf("%s: payload of the notification of type %d: %v", clause, want, err)
	}
	if hdr.ReqID != 0 || hdr.MsgType != want {
		c.t.Fatalf("%s: message type %d with ReqID %d, want notification %d with ReqID 0", clause, hdr.MsgType, hdr.ReqID, want)
	}
	return body
}

func (c *val4TestConn) expectType(clause string, msgType uint8, payload []byte, want uint8) {
	c.t.Helper()
	if hdr, _ := c.request(msgType, common.FlagNativeSSZ, payload); hdr.MsgType != want {
		c.t.Fatalf("%s: response type %d, want %d", clause, hdr.MsgType, want)
	}
}

func mustMarshal(t *testing.T, m interface{ MarshalBinary() ([]byte, error) }) []byte {
	t.Helper()
	b, err := m.MarshalBinary()
	if err != nil {
		t.Fatalf("MarshalBinary: %v", err)
	}
	return b
}

func (c *val4TestConn) createAndJoin(federation, federate string) {
	c.t.Helper()
	c.expectType("4.5", NativeMsgCreateFederation, mustMarshal(c.t, common.FederationExecutionPayload{FederationName: federation}), NativeMsgSuccessOK)
	c.expectType("4.9", NativeMsgJoin, mustMarshal(c.t, common.JoinFederationPayload{FederateName: federate, FederateType: "t", FederationName: federation}), NativeMsgJoinSuccess)
}

var malformedPayload = []byte{0xFF}

// Decision I-2 of T0.4.0 (TM-032): protocol errors (PQC bit, unknown type) become RTIinternalError.
func TestVAL4Exceptions_ProtocolErrors(t *testing.T) {
	c := dialVAL4Test(t, newVAL4TestServer(t))
	c.expectException("I-2 PQC", NativeMsgCreateFederation, common.FlagNativePQC, nil, common.ExcRTIinternalError)
	c.expectException("I-2 unknown type", 0xEE, common.FlagNativeSSZ, nil, common.ExcRTIinternalError)
}

// Clause: IEEE 1516.1-2010 4.5 (Create Federation Execution).
func TestVAL4Exceptions_CreateFederationExecution(t *testing.T) {
	c := dialVAL4Test(t, newVAL4TestServer(t))
	c.expectException("4.5 malformed payload", NativeMsgCreateFederation, common.FlagNativeSSZ, malformedPayload, common.ExcRTIinternalError)
	c.expectException("4.5 empty name", NativeMsgCreateFederation, common.FlagNativeSSZ,
		mustMarshal(t, common.FederationExecutionPayload{}), common.ExcRTIinternalError)
	ok := mustMarshal(t, common.FederationExecutionPayload{FederationName: "Clause4Create"})
	c.expectType("4.5", NativeMsgCreateFederation, ok, NativeMsgSuccessOK)
	c.expectException("4.5 already exists", NativeMsgCreateFederation, common.FlagNativeSSZ, ok, common.ExcFederationExecutionAlreadyExists)
	c.expectException("4.5 missing FDD", NativeMsgCreateFederation, common.FlagNativeSSZ,
		mustMarshal(t, common.FederationExecutionPayload{FederationName: "Clause4NoFDD", FOMModules: []string{"missing-fdd-t0403.xml"}}),
		common.ExcCouldNotOpenFDD)
	c.expectException("4.5 malformed FDD", NativeMsgCreateFederation, common.FlagNativeSSZ,
		mustMarshal(t, common.FederationExecutionPayload{FederationName: "Clause4BadFDD", FOMModules: []string{"<objectModel><objects>"}}),
		common.ExcErrorReadingFDD)
	// None of the failures above created the federation.
	c.expectException("4.6 after an invalid FDD", NativeMsgDestroyFederation, common.FlagNativeSSZ,
		mustMarshal(t, common.FederationExecutionPayload{FederationName: "Clause4BadFDD"}), common.ExcFederationExecutionDoesNotExist)
}

// Clause: IEEE 1516.1-2010 4.6 (Destroy Federation Execution).
func TestVAL4Exceptions_DestroyFederationExecution(t *testing.T) {
	srv := newVAL4TestServer(t)
	c := dialVAL4Test(t, srv)
	c.expectException("4.6 malformed payload", NativeMsgDestroyFederation, common.FlagNativeSSZ, malformedPayload, common.ExcRTIinternalError)
	c.expectException("4.6 empty name", NativeMsgDestroyFederation, common.FlagNativeSSZ,
		mustMarshal(t, common.FederationExecutionPayload{}), common.ExcRTIinternalError)
	c.expectException("4.6 does not exist", NativeMsgDestroyFederation, common.FlagNativeSSZ,
		mustMarshal(t, common.FederationExecutionPayload{FederationName: "Clause4Nope"}), common.ExcFederationExecutionDoesNotExist)
	c.createAndJoin("Clause4Destroy", "Joined")
	other := dialVAL4Test(t, srv)
	other.expectException("4.6 federates joined", NativeMsgDestroyFederation, common.FlagNativeSSZ,
		mustMarshal(t, common.FederationExecutionPayload{FederationName: "Clause4Destroy"}), common.ExcFederatesCurrentlyJoined)
}

// Clause: IEEE 1516.1-2010 4.9 (Join Federation Execution).
func TestVAL4Exceptions_JoinFederationExecution(t *testing.T) {
	srv := newVAL4TestServer(t)
	c := dialVAL4Test(t, srv)
	c.expectException("4.9 malformed payload", NativeMsgJoin, common.FlagNativeSSZ, malformedPayload, common.ExcRTIinternalError)
	// Characterization, not conformance evidence (plan 6.7): 4.9.1 a has the RTI assign a unique name; the
	// divergence is in quarantine (TestVAL4Pending_Join_EmptyNameAssignedByRTI, Sprint 3), and this assertion
	// leaves when Sprint 3 corrects it (TM-057).
	c.expectException("4.9 empty federate name", NativeMsgJoin, common.FlagNativeSSZ,
		mustMarshal(t, common.JoinFederationPayload{FederateType: "t", FederationName: "X"}), common.ExcRTIinternalError)
	c.expectException("4.9 federation does not exist", NativeMsgJoin, common.FlagNativeSSZ,
		mustMarshal(t, common.JoinFederationPayload{FederateName: "A", FederateType: "t", FederationName: "Clause4Nope"}),
		common.ExcFederationExecutionDoesNotExist)
	c.createAndJoin("Clause4Join", "A")
	c.expectException("4.9 already joined", NativeMsgJoin, common.FlagNativeSSZ,
		mustMarshal(t, common.JoinFederationPayload{FederateName: "B", FederateType: "t", FederationName: "Clause4Join"}),
		common.ExcFederateAlreadyExecutionMember)
	other := dialVAL4Test(t, srv)
	other.expectException("4.9 name in use", NativeMsgJoin, common.FlagNativeSSZ,
		mustMarshal(t, common.JoinFederationPayload{FederateName: "A", FederateType: "t", FederationName: "Clause4Join"}),
		common.ExcFederateNameAlreadyInUse)
}

// Clause: IEEE 1516.1-2010 4.11 (Register Federation Synchronization Point).
func TestVAL4Exceptions_RegisterFederationSynchronizationPoint(t *testing.T) {
	c := dialVAL4Test(t, newVAL4TestServer(t))
	label := mustMarshal(t, common.RegisterSyncPointPayload{Label: "P1"})
	c.expectException("4.11 not joined", NativeMsgRegisterSyncPoint, common.FlagNativeSSZ, label, common.ExcFederateNotExecutionMember)
	c.createAndJoin("Clause4Reg", "A")
	c.expectException("4.11 malformed payload", NativeMsgRegisterSyncPoint, common.FlagNativeSSZ, malformedPayload, common.ExcRTIinternalError)
	c.expectException("4.11 empty label", NativeMsgRegisterSyncPoint, common.FlagNativeSSZ,
		mustMarshal(t, common.RegisterSyncPointPayload{}), common.ExcRTIinternalError)
	c.expectType("4.11", NativeMsgRegisterSyncPoint, label, NativeMsgSuccessOK)
	// Repeated label: the standard declares no exception (the result comes through the 4.12 callback);
	// without a suitable declared exception, RTIinternalError (TM-022).
	// Characterization, not conformance evidence (plan 6.7): the divergence is in quarantine
	// (TestVAL4Pending_SyncPoint_RepeatedLabelHasNoException, Sprint 3), and this assertion leaves when
	// Sprint 3 corrects it (TM-057).
	c.expectException("4.11 repeated label", NativeMsgRegisterSyncPoint, common.FlagNativeSSZ, label, common.ExcRTIinternalError)
}

// Clause: IEEE 1516.1-2010 4.14 (Synchronization Point Achieved).
func TestVAL4Exceptions_SynchronizationPointAchieved(t *testing.T) {
	c := dialVAL4Test(t, newVAL4TestServer(t))
	label := mustMarshal(t, common.SyncPointLabelPayload{Label: "P1"})
	c.expectException("4.14 not joined", NativeMsgAchieveSyncPoint, common.FlagNativeSSZ, label, common.ExcFederateNotExecutionMember)
	c.createAndJoin("Clause4Achieve", "A")
	c.expectException("4.14 malformed payload", NativeMsgAchieveSyncPoint, common.FlagNativeSSZ, malformedPayload, common.ExcRTIinternalError)
	c.expectException("4.14 empty label", NativeMsgAchieveSyncPoint, common.FlagNativeSSZ,
		mustMarshal(t, common.SyncPointLabelPayload{}), common.ExcRTIinternalError)
	c.expectException("4.14 label not announced", NativeMsgAchieveSyncPoint, common.FlagNativeSSZ, label,
		common.ExcSynchronizationPointLabelNotAnnounced)
	c.expectType("4.11", NativeMsgRegisterSyncPoint, mustMarshal(t, common.RegisterSyncPointPayload{Label: "P1"}), NativeMsgSuccessOK)
	c.expectType("4.14", NativeMsgAchieveSyncPoint, label, NativeMsgSuccessOK)
	// The only federate achieved P1: the CRC must send Federation Synchronized (4.15) before the test ends
	// (TM-039; otherwise the connection may close before the send).
	var synced common.SyncPointLabelPayload
	if err := synced.UnmarshalBinary(c.expectNotification("4.15", NativeMsgFederationSynchronized)); err != nil || synced.Label != "P1" {
		t.Fatalf("4.15: label %q, err %v; want P1", synced.Label, err)
	}
}
