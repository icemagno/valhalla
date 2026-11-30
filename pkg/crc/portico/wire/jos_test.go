package wire

import (
	"encoding/binary"
	"testing"
)

func TestJOS_GenericEncoder_RtiProbe(t *testing.T) {
	obj := NewRtiProbeObject()
	payload, err := SerializePorticoControlMessage(obj)
	if err != nil {
		t.Fatalf("failed to serialize RtiProbe with the generic engine: %v", err)
	}
	if len(payload) < 7 {
		t.Fatalf("RtiProbe payload too short: %d bytes", len(payload))
	}

	// 1. Check Magic (0xACED), Version (0x0005) and ManualMarshal=false
	if binary.BigEndian.Uint16(payload[0:2]) != 0xACED || binary.BigEndian.Uint16(payload[2:4]) != 0x0005 {
		t.Fatalf("invalid JOS header: %X", payload[:4])
	}
	if payload[4] != TC_BLOCKDATA || payload[5] != 1 || payload[6] != 0 {
		t.Fatalf("wrong manual marshal block: %02X %02X %02X", payload[4], payload[5], payload[6])
	}

	// 2. Real structural round trip through DeserializePorticoControlMessage
	dec, err := DeserializePorticoControlMessage(payload)
	if err != nil {
		t.Fatalf("failed to deserialize RtiProbe: %v", err)
	}
	if dec.Class == nil || dec.Class.Name != ClassDescRtiProbe.Name {
		t.Fatalf("wrong deserialized class: got %+v, want %s", dec.Class, ClassDescRtiProbe.Name)
	}
	if dec.Class.Super == nil || dec.Class.Super.Name != ClassDescPorticoMessage.Name {
		t.Fatalf("expected superclass %s, got %+v", ClassDescPorticoMessage.Name, dec.Class.Super)
	}
}

func TestJOS_GenericEncoder_JoinFederation(t *testing.T) {
	fedName := "ExampleFederation"
	fedType := "ExampleFederateType"
	nodeName := "ValhallaNode"

	obj := NewJoinFederationObject(fedName, nodeName, fedType)
	payload, err := SerializePorticoControlMessage(obj)
	if err != nil {
		t.Fatalf("failed to serialize JoinFederation with the generic engine: %v", err)
	}

	dec, err := DeserializePorticoControlMessage(payload)
	if err != nil {
		t.Fatalf("failed to deserialize JoinFederation: %v", err)
	}
	if dec.Class == nil || dec.Class.Name != ClassDescJoinFederation.Name {
		t.Fatalf("expected class %s, got %+v", ClassDescJoinFederation.Name, dec.Class)
	}
	if dec.Get("federationName") != fedName {
		t.Errorf("federationName = %v, want %q", dec.Get("federationName"), fedName)
	}
	if dec.Get("federateName") != nodeName {
		t.Errorf("federateName = %v, want %q", dec.Get("federateName"), nodeName)
	}
	if dec.Get("federateType") != fedType {
		t.Errorf("federateType = %v, want %q", dec.Get("federateType"), fedType)
	}
}

func TestJOS_GenericEncoder_CreateAndResign(t *testing.T) {
	createObj := NewCreateFederationObject("ValhallaExecution")
	createBuf, err := SerializePorticoControlMessage(createObj)
	if err != nil {
		t.Fatalf("failed to serialize CreateFederation: %v", err)
	}
	createDec, err := DeserializePorticoControlMessage(createBuf)
	if err != nil {
		t.Fatalf("failed to deserialize CreateFederation: %v", err)
	}
	if createDec.Class == nil || createDec.Class.Name != ClassDescCreateFederation.Name || createDec.Get("federationName") != "ValhallaExecution" {
		t.Fatalf("CreateFederation round trip differs: %+v", createDec)
	}

	resignObj := NewResignFederationObject("ValhallaExecution", "ValhallaNode", "ieee1516e", "NO_ACTION")
	resignBuf, err := SerializePorticoControlMessage(resignObj)
	if err != nil {
		t.Fatalf("failed to serialize ResignFederation: %v", err)
	}
	resignDec, err := DeserializePorticoControlMessage(resignBuf)
	if err != nil {
		t.Fatalf("failed to deserialize ResignFederation: %v", err)
	}
	if resignDec.Class == nil || resignDec.Class.Name != ClassDescResignFederation.Name {
		t.Fatalf("ResignFederation wrong class: %+v", resignDec.Class)
	}
	if resignDec.Get("federationName") != "ValhallaExecution" || resignDec.Get("federateName") != "ValhallaNode" {
		t.Fatalf("ResignFederation fields differ: %+v", resignDec.Fields)
	}

	syncObj := NewSyncPointAchievedObject("ReadyToRun", 3)
	syncBuf, err := SerializePorticoControlMessage(syncObj)
	if err != nil {
		t.Fatalf("failed to serialize SyncPointAchieved: %v", err)
	}
	syncDec, err := DeserializePorticoControlMessage(syncBuf)
	if err != nil {
		t.Fatalf("failed to deserialize SyncPointAchieved: %v", err)
	}
	if syncDec.Class == nil || syncDec.Class.Name != ClassDescSyncPointAchieved.Name || syncDec.Get("label") != "ReadyToRun" {
		t.Fatalf("SyncPointAchieved round trip differs: %+v", syncDec)
	}
}
