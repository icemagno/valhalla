package integration

import (
	"bytes"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/icemagno/valhalla/pkg/crc/portico/transport"
	"github.com/icemagno/valhalla/pkg/crc/portico/wire"
)

func TestIntegration_LivePortico_HandshakeAndProbe(t *testing.T) {
	endpoint := os.Getenv("VALHALLA_LIVE_PORTICO_ADDR")
	if endpoint == "" {
		endpoint = os.Getenv("PORTICO_ENDPOINT")
	}
	if os.Getenv("PORTICO_LIVE_TEST") != "true" || endpoint == "" {
		t.Skip("Skipping live Portico test (set PORTICO_LIVE_TEST=true and VALHALLA_LIVE_PORTICO_ADDR=host:port to run)")
	}

	t.Logf("Starting the live connection to the Portico executive: %s", endpoint)

	client := transport.NewTCPClient(endpoint)
	err := client.Connect(3 * time.Second)
	if err != nil {
		t.Fatalf("failed to connect and handshake with the real Portico at %s: %v", endpoint, err)
	}
	defer client.Close()

	if !client.IsConnected() {
		t.Fatal("expected the client to be connected")
	}

	welcome := client.WelcomeMessage()
	t.Logf(">>> HANDSHAKE SUCCEEDED. Portico answer: [%s]", welcome)

	if !strings.Contains(welcome, "Portico") {
		t.Errorf("unexpected welcome message: %s", welcome)
	}

	// 1. Send JoinFederation with the generic JOS serializer and a unique dynamic name
	fedName := "ExampleFederation"
	nodeName := fmt.Sprintf("Valhalla_%d", time.Now().UnixNano()%1000000)
	fedType := "ExampleFederateType"

	joinObj := wire.NewJoinFederationObject(fedName, nodeName, fedType)
	joinPayload, err := wire.SerializePorticoControlMessage(joinObj)
	if err != nil {
		t.Fatalf("failed to serialize JoinFederation with the generic serializer: %v", err)
	}

	joinHdr := wire.NewControlRequest(wire.MsgJoinFederation, 1, 0, 0, uint32(len(joinPayload)))

	t.Logf("Sending a generic JoinFederation to %s as %s (payload %d bytes)...", fedName, nodeName, len(joinPayload))
	if err := client.SendPacket(joinHdr, joinPayload); err != nil {
		t.Fatalf("failed to send JoinFederation: %v", err)
	}

	// Wait for the Portico join answer (WelcomePack)
	joinRespHdr, joinRespPayload, err := client.ReadPacketTimeout(3 * time.Second)
	if err != nil {
		t.Fatalf("failed to receive the Portico JoinFederation answer: %v", err)
	}

	t.Logf(">>> PORTICO ANSWER TO JoinFederation:")
	t.Logf("    Message type  : %s", joinRespHdr.MessageType)
	t.Logf("    Call type     : %s", joinRespHdr.CallType)
	t.Logf("    Request ID    : %d", joinRespHdr.RequestId)
	t.Logf("    Source Handle : %d", joinRespHdr.SourceHandle)
	t.Logf("    Target Handle : %d", joinRespHdr.TargetHandle)
	t.Logf("    Packet size   : %d bytes (WelcomePack)", len(joinRespPayload))
	if len(joinRespPayload) > 64 {
		t.Logf("    Leading hex   : %X", joinRespPayload[:64])
	}

	if joinRespHdr.CallType != wire.CallTypeControlResponseOK {
		t.Fatalf("the RTI answered with an error: %s", joinRespHdr.CallType)
	}

	t.Logf("Federate %s joined (WelcomePack received, TargetHandle %d)", nodeName, joinRespHdr.TargetHandle)

	// Inspect the deserialized WelcomePack object
	wpObj, wpErr := wire.DeserializePorticoControlMessage(joinRespPayload)
	if wpErr != nil {
		t.Fatalf("failed to deserialize the WelcomePack: %v", wpErr)
	}
	t.Logf("WelcomePack Class: %s (Flags: 0x%02X)", wpObj.Class.Name, wpObj.Class.Flags)
	if idxWP := bytes.Index(joinRespPayload, []byte("WelcomePack")); idxWP != -1 {
		end := idxWP + 80
		if end > len(joinRespPayload) {
			end = len(joinRespPayload)
		}
		t.Logf("WelcomePack at index %d. Next %d bytes HEX: %X", idxWP, end-idxWP, joinRespPayload[idxWP:end])
	}

	wpInfo, err := wire.ParseWelcomePack(joinRespPayload)
	if err != nil {
		t.Fatalf("failed to parse the WelcomePack: %v", err)
	}
	t.Logf("Federate %s joined: FedHandle=%d, FederateHandle=%d (%s)",
		wpInfo.FederateName, wpInfo.FederationHandle, wpInfo.FederateHandle, wpInfo.FederateType)

	// 2. Announce that the ReadyToRun synchronization point was achieved, with the REAL handle
	syncObj := wire.NewSyncPointAchievedObject("ReadyToRun", wpInfo.FederateHandle)
	syncObj.Set("targetFederation", wpInfo.FederationHandle)
	syncObj.Set("sourceFederate", wpInfo.FederateHandle)

	syncPayload, err := wire.SerializePorticoControlMessage(syncObj)
	if err != nil {
		t.Fatalf("failed to serialize SyncPointAchieved: %v", err)
	}

	syncHdr := wire.NewControlRequest(wire.MsgAchieveSyncPoint, 2, uint16(wpInfo.FederateHandle), 0, uint32(len(syncPayload)))
	syncHdr.SourceHandle = uint16(wpInfo.FederateHandle)
	if err := client.SendPacket(syncHdr, syncPayload); err != nil {
		t.Fatalf("failed to send SyncPointAchieved: %v", err)
	}
	t.Logf("SyncPointAchieved ('ReadyToRun') sent by federate %s (Handle %d).", nodeName, wpInfo.FederateHandle)

	// Wait for and process the RTI answer to SyncPointAchieved
	syncRespHdr, syncRespPayload, err := client.ReadPacketTimeout(3 * time.Second)
	if err != nil {
		t.Fatalf("failed waiting for the SyncPointAchieved answer: %v", err)
	}
	t.Logf(">>> PORTICO ANSWER TO SyncPointAchieved: %s / %s (req=%d, %d bytes)",
		syncRespHdr.MessageType, syncRespHdr.CallType, syncRespHdr.RequestId, len(syncRespPayload))

	// 3. Send a canonical ResignFederation for a graceful exit, releasing the federate in the RTI
	resignObj := wire.NewResignFederationObject(fedName, nodeName, "ieee1516e", "NO_ACTION")
	resignPayload, err := wire.SerializePorticoControlMessage(resignObj)
	if err != nil {
		t.Fatalf("failed to serialize ResignFederation: %v", err)
	}

	resignHdr := wire.NewControlRequest(wire.MsgResignFederation, 3, uint16(wpInfo.FederateHandle), 0, uint32(len(resignPayload)))
	resignHdr.SourceHandle = uint16(wpInfo.FederateHandle)
	if err := client.SendPacket(resignHdr, resignPayload); err != nil {
		t.Fatalf("failed to send ResignFederation: %v", err)
	}
	t.Logf("ResignFederation sent for the graceful exit of federate %s.", nodeName)

	// Wait for and process the RTI answer to the resign
	resignRespHdr, _, err := client.ReadPacketTimeout(3 * time.Second)
	if err != nil {
		t.Fatalf("failed waiting for the Resign answer: %v", err)
	}
	t.Logf(">>> PORTICO ANSWER TO ResignFederation: %s / %s", resignRespHdr.MessageType, resignRespHdr.CallType)

	t.Logf("Session finished.")
}
