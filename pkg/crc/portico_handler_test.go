package crc

import (
	"io"
	"net"
	"testing"
	"time"

	"github.com/icemagno/valhalla/pkg/crc/portico/wire"
)

func TestPorticoHandler_FullLifecycle(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("failed to create the listener: %v", err)
	}
	defer ln.Close()

	fedManager := NewFederationManager()

	// Start the server handler in a goroutine accepting a real TCP connection
	serverErrChan := make(chan error, 1)
	go func() {
		serverConn, err := ln.Accept()
		if err != nil {
			serverErrChan <- err
			return
		}
		defer serverConn.Close()
		err = HandlePorticoConnection(serverConn, serverConn, fedManager)
		serverErrChan <- err
	}()

	clientConn, err := net.Dial("tcp", ln.Addr().String())
	if err != nil {
		t.Fatalf("failed to connect the client: %v", err)
	}
	defer clientConn.Close()

	// Simulate a Portico client (e.g. Thor)
	clientSession := NewPorticoSession(clientConn)

	readControlResponse := func() (wire.Header, []byte, error) {
		for {
			hdr, payload, err := clientSession.ReadPacket(clientConn)
			if err != nil {
				return hdr, nil, err
			}
			if hdr.CallType == wire.CallTypeControlResponseOK || hdr.CallType == wire.CallTypeControlResponseErr {
				return hdr, payload, nil
			}
			// Asynchronous notifications (e.g. AnnounceSyncPoint, FederationSynchronized) are consumed
		}
	}

	// 1. Client handshake: read 0xBEEF, send 0xFEED
	var welcomeMagic int32
	var welcomeLen int32
	if err := clientConn.SetReadDeadline(time.Now().Add(1 * time.Second)); err != nil {
		t.Fatalf("set deadline failed: %v", err)
	}

	buf := make([]byte, 8)
	if _, err := io.ReadFull(clientConn, buf); err != nil {
		t.Fatalf("failed to read the welcome magic: %v", err)
	}
	welcomeMagic = int32(wire.HeaderLength) // variable only
	_ = welcomeMagic
	_ = welcomeLen

	msgBuf := make([]byte, len(PorticoWelcomeMsg))
	if _, err := io.ReadFull(clientConn, msgBuf); err != nil {
		t.Fatalf("failed to read the welcome text: %v", err)
	}

	// Read 0xFEED from the server
	var srvFeed [4]byte
	if _, err := io.ReadFull(clientConn, srvFeed[:]); err != nil {
		t.Fatalf("failed to read 0xFEED from the server: %v", err)
	}

	// Answer with 0xFEED (65261)
	var ready [4]byte
	ready[0], ready[1], ready[2], ready[3] = 0x00, 0x00, 0xFE, 0xED
	if _, err := clientConn.Write(ready[:]); err != nil {
		t.Fatalf("failed to send 0xFEED: %v", err)
	}

	// 1.5. Send RtiProbe (MessageType 2), as the Portico 3.0 client does right after the handshake
	probeObj := wire.NewRtiProbeObject()
	probePayload, err := wire.SerializePorticoControlMessage(probeObj)
	if err != nil {
		t.Fatalf("failed to serialize RtiProbe: %v", err)
	}
	probeHdr := wire.NewControlRequest(wire.MsgRtiProbe, 100, 0, 0, uint32(len(probePayload)))
	if err := clientSession.SendPacket(probeHdr, probePayload); err != nil {
		t.Fatalf("failed to send RtiProbe: %v", err)
	}
	probeResHdr, _, err := readControlResponse()
	if err != nil {
		t.Fatalf("failed to read the RtiProbe response: %v", err)
	}
	if probeResHdr.CallType != wire.CallTypeControlResponseOK {
		t.Fatalf("expected ControlResponseOK for RtiProbe, got %s", probeResHdr.CallType)
	}

	// 2. Send CreateFederation
	createObj := wire.NewCreateFederationObject("ExampleFederation")
	createPayload, err := wire.SerializePorticoControlMessage(createObj)
	if err != nil {
		t.Fatalf("failed to serialize CreateFederation: %v", err)
	}
	createHdr := wire.NewControlRequest(wire.MsgCreateFederation, 1, 0, 0, uint32(len(createPayload)))
	if err := clientSession.SendPacket(createHdr, createPayload); err != nil {
		t.Fatalf("failed to send CreateFederation: %v", err)
	}
	cfHdr, cfPayload, err := readControlResponse()
	if err != nil {
		t.Fatalf("failed to read the CreateFederation response: %v", err)
	}
	if cfHdr.CallType != wire.CallTypeControlResponseOK || len(cfPayload) == 0 {
		t.Fatalf("expected ControlResponseOK for CreateFederation, got %s", cfHdr.CallType)
	}

	// 3. Send JoinFederation
	joinObj := wire.NewJoinFederationObject("ExampleFederation", "Thor", "ieee1516e")
	joinPayload, err := wire.SerializePorticoControlMessage(joinObj)
	if err != nil {
		t.Fatalf("failed to serialize Join: %v", err)
	}

	joinHdr := wire.NewControlRequest(wire.MsgJoinFederation, 2, 0, 0, uint32(len(joinPayload)))
	if err := clientSession.SendPacket(joinHdr, joinPayload); err != nil {
		t.Fatalf("failed to send Join: %v", err)
	}

	// Read the Join response (WelcomePack)
	resHdr, resPayload, err := readControlResponse()
	if err != nil {
		t.Fatalf("failed to read the Join response: %v", err)
	}

	if resHdr.CallType != wire.CallTypeControlResponseOK {
		t.Fatalf("expected ControlResponseOK, got %s", resHdr.CallType)
	}

	wpInfo, err := wire.ParseWelcomePack(resPayload)
	if err != nil {
		t.Fatalf("failed to parse the WelcomePack returned by the Valhalla CRC: %v", err)
	}

	if wpInfo.FederateHandle != 1 {
		t.Errorf("assigned FederateHandle expected 1, got %d", wpInfo.FederateHandle)
	}
	if wpInfo.FederationName != "ExampleFederation" {
		t.Errorf("FederationName expected ExampleFederation, got %s", wpInfo.FederationName)
	}

	// 4. Register the SyncPoint before achieving it
	regSyncObj := wire.NewRegisterSyncPointObject("ReadyToRun", 1)
	regSyncPayload, err := wire.SerializePorticoControlMessage(regSyncObj)
	if err != nil {
		t.Fatalf("failed to serialize RegisterSyncPoint: %v", err)
	}
	regSyncHdr := wire.NewControlRequest(wire.MsgRegisterSyncPoint, 3, 1, 0, uint32(len(regSyncPayload)))
	if err := clientSession.SendPacket(regSyncHdr, regSyncPayload); err != nil {
		t.Fatalf("failed to send RegisterSyncPoint: %v", err)
	}
	regSyncResHdr, _, err := readControlResponse()
	if err != nil {
		t.Fatalf("failed to read the RegisterSyncPoint response: %v", err)
	}
	if regSyncResHdr.CallType != wire.CallTypeControlResponseOK {
		t.Fatalf("expected ControlResponseOK for RegisterSyncPoint, got %s", regSyncResHdr.CallType)
	}

	// 5. Send SyncPointAchieved
	syncObj := wire.NewSyncPointAchievedObject("ReadyToRun", 1)
	syncPayload, err := wire.SerializePorticoControlMessage(syncObj)
	if err != nil {
		t.Fatalf("failed to serialize SyncPointAchieved: %v", err)
	}

	syncHdr := wire.NewControlRequest(wire.MsgAchieveSyncPoint, 4, 1, 0, uint32(len(syncPayload)))
	if err := clientSession.SendPacket(syncHdr, syncPayload); err != nil {
		t.Fatalf("failed to send SyncPointAchieved: %v", err)
	}

	syncResHdr, _, err := readControlResponse()
	if err != nil {
		t.Fatalf("failed to read the Sync response: %v", err)
	}
	if syncResHdr.CallType != wire.CallTypeControlResponseOK {
		t.Errorf("expected ControlResponseOK on Sync, got %s", syncResHdr.CallType)
	}

	// 6. Send ResignFederation
	resignObj := wire.NewResignFederationObject("ExampleFederation", "Thor", "ieee1516e", "NO_ACTION")
	resignPayload, err := wire.SerializePorticoControlMessage(resignObj)
	if err != nil {
		t.Fatalf("failed to serialize Resign: %v", err)
	}

	resignHdr := wire.NewControlRequest(wire.MsgResignFederation, 5, 1, 0, uint32(len(resignPayload)))
	if err := clientSession.SendPacket(resignHdr, resignPayload); err != nil {
		t.Fatalf("failed to send Resign: %v", err)
	}

	resignResHdr, _, err := readControlResponse()
	if err != nil {
		t.Fatalf("failed to read the Resign response: %v", err)
	}
	if resignResHdr.CallType != wire.CallTypeControlResponseOK {
		t.Errorf("expected ControlResponseOK on Resign, got %s", resignResHdr.CallType)
	}

	// The client disconnects by closing the socket
	_ = clientConn.Close()

	// Wait for the graceful end of the server
	select {
	case err := <-serverErrChan:
		if err != nil {
			t.Errorf("server ended with an error: %v", err)
		}
	case <-time.After(1 * time.Second):
		t.Error("timeout waiting for the server to end")
	}
}
