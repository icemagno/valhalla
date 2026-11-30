package crc

// Deterministic coverage of the failure paths that the end-to-end tests reached only by the order in which
// connections closed or goroutines ran (T0.4.0.10.5a.2). With the ordered shutdown of the test helpers,
// those paths are no longer reached by chance; each one has its own test here.

import (
	"bytes"
	"errors"
	"fmt"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/icemagno/valhalla/pkg/common"
	"github.com/icemagno/valhalla/pkg/crc/core"
	"github.com/icemagno/valhalla/pkg/crc/portico/wire"
	"github.com/icemagno/valhalla/pkg/logger"
)

// closedNativeSession is a native session whose every write fails: its connection is already closed.
func closedNativeSession() *NativeSession {
	serverSide, clientSide := net.Pipe()
	_ = clientSide.Close()
	_ = serverSide.Close()
	return NewNativeSession(serverSide)
}

// Clause: IEEE 1516.1-2010 8.13 (Time Advance Grant): when the grant cannot be delivered to one federate,
// the CRC logs the failure and still delivers the grants of the others.
func TestDomainService_TimeAdvanceGrantSendFailure(t *testing.T) {
	logBuf := captureDomainLog(t)
	fed := NewFederationExecution(1, "GrantSendFailure")
	healthySess := &recordSession{id: 1, proto: ProtocolNative}
	healthy, err := fed.Join("Healthy", "native", ProtocolNative, healthySess)
	if err != nil {
		t.Fatalf("Join Healthy: %v", err)
	}
	broken, err := fed.Join("Broken", "native", ProtocolNative, closedNativeSession())
	if err != nil {
		t.Fatalf("Join Broken: %v", err)
	}

	dispatchTimeGrants(fed, []core.TimeGrantEvent{
		{Federate: common.FederateHandle(broken.ID), Time: 5},
		{Federate: common.FederateHandle(healthy.ID), Time: 7},
	})

	logger.Flush()
	logged := logBuf.String()
	if want := fmt.Sprintf("failed to deliver TimeAdvanceGrant to federate %d:", broken.ID); !strings.Contains(logged, want) {
		t.Fatalf("missing warning %q in the log:\n%s", want, logged)
	}
	if len(healthySess.notifs) != 1 || healthySess.notifs[0] != NativeMsgTimeAdvanceGrant {
		t.Fatalf("8.13: healthy federate received %v, want one TimeAdvanceGrant", healthySess.notifs)
	}
	var grant common.TimeFloat64Payload
	if err := grant.UnmarshalBinary(healthySess.payloads[0]); err != nil || grant.Time != 7 {
		t.Fatalf("8.13: grant time %v, err %v; want 7", grant.Time, err)
	}
}

// scriptedStreamConn feeds a fixed byte stream to the reader and accepts writes until the whole stream has
// been read; from then on every write fails. It drives a handler to the point where the response to the
// last request cannot be written, without depending on timing.
type scriptedStreamConn struct {
	stream     *bytes.Reader
	failWrites bool
	written    bytes.Buffer
}

var errScriptedWrite = errors.New("scripted write failure")

func (c *scriptedStreamConn) Read(b []byte) (int, error) {
	n, err := c.stream.Read(b)
	if c.stream.Len() == 0 {
		c.failWrites = true
	}
	return n, err
}

func (c *scriptedStreamConn) Write(b []byte) (int, error) {
	if c.failWrites {
		return 0, errScriptedWrite
	}
	return c.written.Write(b)
}

func (c *scriptedStreamConn) Close() error                     { return nil }
func (c *scriptedStreamConn) LocalAddr() net.Addr              { return &net.TCPAddr{} }
func (c *scriptedStreamConn) RemoteAddr() net.Addr             { return &net.TCPAddr{} }
func (c *scriptedStreamConn) SetDeadline(time.Time) error      { return nil }
func (c *scriptedStreamConn) SetReadDeadline(time.Time) error  { return nil }
func (c *scriptedStreamConn) SetWriteDeadline(time.Time) error { return nil }

// val4Frame is one VAL4 request: header and payload.
func val4Frame(t *testing.T, msgType uint8, reqID uint16, payload []byte) []byte {
	t.Helper()
	hdr := common.WriteNativeHeader(NativeHeader{Magic: NativeHeaderMagic, Version: NativeProtocolVer, Flags: common.FlagNativeSSZ,
		MsgType: msgType, ReqID: reqID, PayloadLen: uint32(len(payload))})
	return append(hdr[:], payload...)
}

// requireResignedOnce checks, after the connection of the federate ended, that the explicit resign happened
// once, that the end of the connection was logged as a disconnection after the resign, and that there was no
// second resign.
func requireResignedOnce(t *testing.T, fed *FederationExecution, log string, id int32) {
	t.Helper()
	if n := len(fed.GetAllFederates()); n != 0 {
		t.Fatalf("4.10: %d federates still joined after the resign", n)
	}
	for _, want := range []string{logTag(uint32(id), "resigned gracefully"), logTag(uint32(id), "disconnected after resigning")} {
		if !strings.Contains(log, want) {
			t.Fatalf("missing %q; log:\n%s", want, log)
		}
	}
	for _, unwanted := range []string{logTag(uint32(id), "lost"), "failed to resign"} {
		if strings.Contains(log, unwanted) {
			t.Fatalf("unexpected %q; log:\n%s", unwanted, log)
		}
	}
}

// Clauses: IEEE 1516.1-2010 4.10 and 4.1.5: when the response to an explicit VAL4 resign cannot be written,
// the federate is resigned once, the connection ends with the write error, and the end of the connection is
// a disconnection after the resign, not a loss.
func TestNativeResign_ResponseSendFailure_ResignsOnce(t *testing.T) {
	nativeLog := captureModuleLog(t, logCRCNative)
	fm := NewFederationManager()
	fed, err := fm.CreateFederation("ResignSendFailure")
	if err != nil {
		t.Fatalf("CreateFederation: %v", err)
	}
	var stream []byte
	stream = append(stream, val4Frame(t, NativeMsgJoin, 1,
		mustMarshal(t, common.JoinFederationPayload{FederateName: "B", FederateType: "t", FederationName: "ResignSendFailure"}))...)
	stream = append(stream, val4Frame(t, NativeMsgResign, 2, mustMarshal(t, common.ResignFederationPayload{}))...)
	conn := &scriptedStreamConn{stream: bytes.NewReader(stream)}

	err = HandleNativeConnection(conn, conn, fm)
	if !errors.Is(err, errScriptedWrite) {
		t.Fatalf("HandleNativeConnection = %v, want the write failure of the resign response", err)
	}
	log := flushedLog(nativeLog)
	if !strings.Contains(log, "failed to send response (msgType=90, reqID=2) to federate 1") {
		t.Fatalf("missing the warning of the failed resign response; log:\n%s", log)
	}
	requireResignedOnce(t, fed, log, 1)
}

// porticoFrame is one Portico control request, as a bundle on the wire.
func porticoFrame(t *testing.T, msgType wire.MessageType, reqID uint16, obj *wire.JavaObject) []byte {
	t.Helper()
	payload, err := wire.SerializePorticoControlMessage(obj)
	if err != nil {
		t.Fatalf("serialization of %s: %v", msgType, err)
	}
	capture := &scriptedStreamConn{stream: bytes.NewReader(nil)}
	if err := NewPorticoSession(capture).SendPacket(wire.NewControlRequest(msgType, reqID, 0, 0, uint32(len(payload))), payload); err != nil {
		t.Fatalf("framing of %s: %v", msgType, err)
	}
	return capture.written.Bytes()
}

// Clauses: IEEE 1516.1-2010 4.10 and 4.1.5: the same as TestNativeResign_ResponseSendFailure_ResignsOnce,
// on the Portico path.
func TestPorticoResign_ResponseSendFailure_ResignsOnce(t *testing.T) {
	porticoLog := captureModuleLog(t, logCRCPortico)
	fm := NewFederationManager()
	fed, err := fm.CreateFederation("ResignSendFailure")
	if err != nil {
		t.Fatalf("CreateFederation: %v", err)
	}
	var stream []byte
	stream = append(stream, 0x00, 0x00, 0xFE, 0xED) // client answer to the server-first handshake
	stream = append(stream, porticoFrame(t, wire.MsgJoinFederation, 1, wire.NewJoinFederationObject("ResignSendFailure", "B", "ieee1516e"))...)
	stream = append(stream, porticoFrame(t, wire.MsgResignFederation, 2, wire.NewResignFederationObject("ResignSendFailure", "B", "ieee1516e", "NO_ACTION"))...)
	conn := &scriptedStreamConn{stream: bytes.NewReader(stream)}

	err = HandlePorticoConnection(conn, conn, fm)
	if !errors.Is(err, errScriptedWrite) {
		t.Fatalf("HandlePorticoConnection = %v, want the write failure of the resign response", err)
	}
	requireResignedOnce(t, fed, flushedLog(porticoLog), 1)
}

// Clause: IEEE 1516.1-2010 4.1.5: a protocol error on the dedicated native port ends the connection, and
// the server logs the termination with its cause.
func TestServer_DedicatedNativePort_ProtocolErrorLogged(t *testing.T) {
	nativeLog := captureModuleLog(t, logCRCNative)
	srv := NewServer("127.0.0.1:0")
	srv.SetNativeAddr("127.0.0.1:0")
	if err := srv.Start(); err != nil {
		t.Fatalf("Server.Start: %v", err)
	}
	t.Cleanup(func() { stopWhenIdle(t, srv) })
	conn, err := net.Dial("tcp", srv.NativeAddr().String())
	if err != nil {
		t.Fatalf("Dial: %v", err)
	}
	hdr := common.WriteNativeHeader(NativeHeader{Magic: NativeHeaderMagic, Version: NativeProtocolVer, Flags: common.FlagNativeSSZ,
		MsgType: NativeMsgHeartbeat, PayloadLen: common.MaxNativePayloadLen + 1})
	if _, err := conn.Write(append([]byte("VAL4"), hdr[:]...)); err != nil {
		t.Fatalf("oversized header: %v", err)
	}
	// The server ends the connection by itself; the client only waits for that. First the server must have
	// accepted the connection (it may not have yet when the write returns), then it must stop serving it.
	client := conn.LocalAddr().String()
	deadline := time.Now().Add(5 * time.Second)
	for !serverServes(srv, client) && !strings.Contains(flushedLog(nativeLog), "Dedicated Native connection "+client) {
		if time.Now().After(deadline) {
			t.Fatalf("the server did not accept the connection within 5 s")
		}
		time.Sleep(time.Millisecond)
	}
	for serverServes(srv, client) {
		if time.Now().After(deadline) {
			t.Fatalf("the server still serves the connection 5 s after the protocol error")
		}
		time.Sleep(time.Millisecond)
	}
	_ = conn.Close()
	log := flushedLog(nativeLog)
	if want := "Dedicated Native connection " + client + " terminated:"; !strings.Contains(log, want) {
		t.Fatalf("missing %q; log:\n%s", want, log)
	}
}

// cloneObjectInstance is the snapshot that GetObjectInstance and GetAllObjects return: the attributes are
// copied, a nil value stays nil, and changing the copy does not change the instance of the federation.
func TestCloneObjectInstance_CopiesAttributes(t *testing.T) {
	orig := &ObjectInstance{Handle: 7, ClassHandle: 3, Name: "O", OwnerID: 1,
		Attributes: map[int32][]byte{1: {1, 2}, 2: nil}}
	snap := cloneObjectInstance(orig)
	if len(snap.Attributes) != 2 || !bytes.Equal(snap.Attributes[1], []byte{1, 2}) {
		t.Fatalf("snapshot attributes %v, want 1:[1 2] and 2:nil", snap.Attributes)
	}
	if v, ok := snap.Attributes[2]; !ok || v != nil {
		t.Fatalf("attribute 2 of the snapshot: %v (present %v), want present and nil", v, ok)
	}
	snap.Attributes[1][0] = 9
	if orig.Attributes[1][0] != 1 {
		t.Fatalf("changing the snapshot changed the instance: %v", orig.Attributes[1])
	}
	if cloneObjectInstance(nil) != nil {
		t.Fatal("cloneObjectInstance(nil) != nil")
	}
}
