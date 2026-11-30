package transport

import (
	"encoding/binary"
	"io"
	"net"
	"testing"
	"time"

	"github.com/icemagno/valhalla/pkg/crc/portico/wire"
)

// mockPorticoServer faithfully simulates the routine of the Portico TcpServerTransport and TcpClientProxy
func mockPorticoServer(t *testing.T, ln net.Listener, welcomeText string) {
	conn, err := ln.Accept()
	if err != nil {
		return
	}
	defer conn.Close()

	// 1. Send the welcome magic 0xBEEF
	if err := binary.Write(conn, binary.BigEndian, MagicWelcome); err != nil {
		t.Errorf("mock: error sending 0xBEEF: %v", err)
		return
	}

	// 2. Send the length of the welcome string
	msgBytes := []byte(welcomeText)
	if err := binary.Write(conn, binary.BigEndian, int32(len(msgBytes))); err != nil {
		t.Errorf("mock: error sending the length: %v", err)
		return
	}

	// 3. Send the welcome text
	if _, err := conn.Write(msgBytes); err != nil {
		t.Errorf("mock: error sending the text: %v", err)
		return
	}

	// 4. Send the ready signal 0xFEED
	if err := binary.Write(conn, binary.BigEndian, MagicReady); err != nil {
		t.Errorf("mock: error sending 0xFEED: %v", err)
		return
	}

	// 5. Read the ready answer of the client (0xFEED)
	var clientReady int32
	if err := binary.Read(conn, binary.BigEndian, &clientReady); err != nil {
		t.Errorf("mock: error reading the client answer: %v", err)
		return
	}
	if clientReady != MagicReady {
		t.Errorf("mock: invalid client answer: 0x%X", clientReady)
		return
	}

	// 6. Echo/receive loop of 0xCAFE bundles
	for {
		var magic int32
		if err := binary.Read(conn, binary.BigEndian, &magic); err != nil {
			return // Connection closed normally
		}
		if magic != MagicTCPBundle {
			t.Errorf("mock: unexpected bundle magic: 0x%X", magic)
			return
		}

		var bundleLen int32
		if err := binary.Read(conn, binary.BigEndian, &bundleLen); err != nil {
			return
		}

		buf := make([]byte, bundleLen)
		if _, err := io.ReadFull(conn, buf); err != nil {
			return
		}

		var hdr wire.Header
		if err := hdr.UnmarshalBinary(buf[:wire.HeaderLength]); err != nil {
			t.Errorf("mock: error decoding the header: %v", err)
			return
		}

		// Answer back with a success confirmation (ControlResponseOK)
		respHdr := wire.Header{
			Flags:         0,
			PayloadLength: 0,
			FederationID:  hdr.FederationID,
			CallType:      wire.CallTypeControlResponseOK,
			MessageType:   hdr.MessageType,
			RequestId:     hdr.RequestId,
			SourceHandle:  0, // RTI handle
			TargetHandle:  hdr.SourceHandle,
		}

		var respBuf [wire.HeaderLength]byte
		_ = respHdr.MarshalTo(respBuf[:])

		_ = binary.Write(conn, binary.BigEndian, MagicTCPBundle)
		_ = binary.Write(conn, binary.BigEndian, int32(wire.HeaderLength))
		_, _ = conn.Write(respBuf[:])
	}
}

func TestTCPClient_HandshakeAndExchange(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("failed to open the local listener: %v", err)
	}
	defer ln.Close()

	welcomeStr := "Portico 2.2.0 (Valhalla Mock Server)"
	go mockPorticoServer(t, ln, welcomeStr)

	client := NewTCPClient(ln.Addr().String())
	err = client.Connect(2 * time.Second)
	if err != nil {
		t.Fatalf("failed to connect and run the handshake: %v", err)
	}
	defer client.Close()

	if !client.IsConnected() {
		t.Fatal("expected the client to be connected")
	}

	if client.WelcomeMessage() != welcomeStr {
		t.Errorf("wrong welcome message: expected %q, got %q", welcomeStr, client.WelcomeMessage())
	}

	// Test sending a packet (RtiProbe)
	reqHdr := wire.NewControlRequest(wire.MsgRtiProbe, 101, 10, 0, 0)
	if err := client.SendPacket(reqHdr, nil); err != nil {
		t.Fatalf("failed to send the bundle packet: %v", err)
	}

	// Receive the control response
	respHdr, payload, err := client.ReadPacket()
	if err != nil {
		t.Fatalf("failed to receive the bundle response: %v", err)
	}

	if respHdr.CallType != wire.CallTypeControlResponseOK {
		t.Errorf("unexpected CallType in the response: %s", respHdr.CallType)
	}
	if respHdr.RequestId != 101 {
		t.Errorf("unexpected RequestId in the response: expected 101, got %d", respHdr.RequestId)
	}
	if len(payload) != 0 {
		t.Errorf("unexpected payload in the response: %d bytes", len(payload))
	}
}

func TestTCPClient_ConnectionFailure(t *testing.T) {
	// Try to connect to a closed port
	client := NewTCPClient("127.0.0.1:54321")
	err := client.Connect(200 * time.Millisecond)
	if err == nil {
		t.Fatal("expected a connection error, but it succeeded")
	}
	if client.IsConnected() {
		t.Fatal("the client should not be marked as connected")
	}
}
