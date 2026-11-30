package crc

// Confirmation of the CRC side of the VAL4 session (T0.4.1), only through the wire: the tests use the
// val4TestConn client and check only what a client observes (responses, exceptions, notifications and
// the end of the connection). The connect and disconnect services are local to the LRC (TM-019); the CRC
// side is the session itself.

import (
	"errors"
	"net"
	"testing"
	"time"

	"github.com/icemagno/valhalla/pkg/common"
)

const sessionFederation = "SessionFed"

// requireClosedByServer reads from c until the server ends the connection, failing if data arrives or if
// the connection is still open after 5 s.
func requireClosedByServer(t *testing.T, c net.Conn) {
	t.Helper()
	_ = c.SetReadDeadline(time.Now().Add(5 * time.Second))
	buf := make([]byte, 64)
	n, err := c.Read(buf)
	if err == nil {
		t.Fatalf("the server sent %d bytes (%q) instead of ending the connection", n, buf[:n])
	}
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		t.Fatal("the server did not end the connection within 5 s")
	}
}

// Decision of the VAL4 protocol (TM-019): the session is the TCP connection opened with the VAL4 preamble.
// A connection that opens with other bytes is not a VAL4 session, and the CRC ends it without answering;
// the same CRC answers a request on a connection opened with the preamble.
func TestVAL4Session_PreambleRequired(t *testing.T) {
	srv := newVAL4TestServer(t)
	conn, err := net.Dial("tcp", srv.Addr().String())
	if err != nil {
		t.Fatalf("Dial: %v", err)
	}
	defer closeAndWaitServer(t, srv, conn)
	if _, err := conn.Write([]byte("GET /status HTTP/1.1\r\nHost: crc\r\n\r\n")); err != nil {
		t.Fatalf("write: %v", err)
	}
	requireClosedByServer(t, conn)

	dialVAL4Test(t, srv).expectType("4.5", NativeMsgCreateFederation,
		mustMarshal(t, common.FederationExecutionPayload{FederationName: sessionFederation}), NativeMsgSuccessOK)
}

// Clause: IEEE 1516.1-2010 4.1.5 (a lost federate is resigned on its behalf)
// Clause: IEEE 1516.1-2010 4.3 (the end of the session is the disconnection, local to the LRC; TM-019)
// Decision: any end of the read loop of a joined federate is a loss (TM-040).
//
// B regulates and A, constrained, waits for an advance that only B holds. Whatever ends the session of B,
// A observes the resign: the grant arrives, and after A resigns the federation can be destroyed, which
// fails with FederatesCurrentlyJoined (4.6) while any federate is joined.
func TestVAL4Session_EndResignsFederate(t *testing.T) {
	header := func(payloadLen uint32) []byte {
		h := common.WriteNativeHeader(NativeHeader{Magic: NativeHeaderMagic, Version: NativeProtocolVer,
			Flags: common.FlagNativeSSZ, MsgType: NativeMsgHeartbeat, PayloadLen: payloadLen})
		return h[:]
	}
	for _, mode := range []struct {
		name string
		end  func(t *testing.T, b *val4TestConn)
	}{
		{"orderly close", func(t *testing.T, b *val4TestConn) { _ = b.conn.Close() }},
		{"connection reset", func(t *testing.T, b *val4TestConn) { abortConn(t, b.conn) }},
		{"truncated header", func(t *testing.T, b *val4TestConn) {
			if _, err := b.conn.Write(header(0)[:common.NativeHeaderLength/2]); err != nil {
				t.Fatalf("partial header: %v", err)
			}
			_ = b.conn.Close()
		}},
		{"truncated payload", func(t *testing.T, b *val4TestConn) {
			if _, err := b.conn.Write(append(header(16), 1, 2, 3, 4, 5)); err != nil {
				t.Fatalf("header with partial payload: %v", err)
			}
			_ = b.conn.Close()
		}},
		{"payload above the maximum", func(t *testing.T, b *val4TestConn) {
			if _, err := b.conn.Write(header(common.MaxNativePayloadLen + 1)); err != nil {
				t.Fatalf("oversized header: %v", err)
			}
			requireClosedByServer(t, b.conn)
		}},
	} {
		t.Run(mode.name, func(t *testing.T) {
			srv := newVAL4TestServer(t)
			a := dialVAL4Test(t, srv)
			a.createAndJoin(sessionFederation, "A")
			b := dialVAL4Test(t, srv)
			b.joinVAL4(sessionFederation, "B")
			pendingAdvance(t, a, b)

			mode.end(t, b)

			var grant common.TimeFloat64Payload
			if err := grant.UnmarshalBinary(a.expectNotification("4.1.5 grant released by the resign of B", NativeMsgTimeAdvanceGrant)); err != nil || grant.Time != 10 {
				t.Fatalf("8.13 grant: time %v, err %v; want 10", grant.Time, err)
			}
			a.expectType("4.10", NativeMsgResign, mustMarshal(t, common.ResignFederationPayload{}), NativeMsgSuccessOK)
			a.expectType("4.6 destroy with no federate joined", NativeMsgDestroyFederation,
				mustMarshal(t, common.FederationExecutionPayload{FederationName: sessionFederation}), NativeMsgSuccessOK)
		})
	}
}
