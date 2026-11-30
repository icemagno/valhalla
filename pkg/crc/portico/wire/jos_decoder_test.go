package wire

import (
	"testing"
)

func TestJOSDecoder_Roundtrip_RtiProbe(t *testing.T) {
	obj := NewRtiProbeObject()
	buf, err := SerializePorticoControlMessage(obj)
	if err != nil {
		t.Fatalf("failed to serialize RtiProbe: %v", err)
	}

	decodedObj, err := DeserializePorticoControlMessage(buf)
	if err != nil {
		t.Fatalf("failed to deserialize RtiProbe: %v", err)
	}

	if decodedObj.Class.Name != ClassDescRtiProbe.Name {
		t.Errorf("expected class %s, got %s", ClassDescRtiProbe.Name, decodedObj.Class.Name)
	}

	if decodedObj.Get("targetFederate") != int32(0) {
		t.Errorf("targetFederate expected 0, got %v", decodedObj.Get("targetFederate"))
	}
}

func TestJOSDecoder_Roundtrip_JoinFederation(t *testing.T) {
	fedName := "ExampleFederation"
	nodeName := "ValhallaNode"
	nodeType := "ieee1516e"

	obj := NewJoinFederationObject(fedName, nodeName, nodeType)
	buf, err := SerializePorticoControlMessage(obj)
	if err != nil {
		t.Fatalf("failed to serialize JoinFederation: %v", err)
	}

	decodedObj, err := DeserializePorticoControlMessage(buf)
	if err != nil {
		t.Fatalf("failed to deserialize JoinFederation: %v", err)
	}

	if decodedObj.Class.Name != ClassDescJoinFederation.Name {
		t.Fatalf("expected class %s, got %s", ClassDescJoinFederation.Name, decodedObj.Class.Name)
	}

	if decodedObj.Get("federationName") != fedName {
		t.Errorf("federationName expected %s, got %v", fedName, decodedObj.Get("federationName"))
	}
	if decodedObj.Get("federateName") != nodeName {
		t.Errorf("federateName expected %s, got %v", nodeName, decodedObj.Get("federateName"))
	}
	if decodedObj.Get("federateType") != nodeType {
		t.Errorf("federateType expected %s, got %v", nodeType, decodedObj.Get("federateType"))
	}
}

func TestJOSDecoder_Roundtrip_ResignFederationWithEnum(t *testing.T) {
	fedName := "ExampleFederation"
	nodeName := "ValhallaWarrior"
	nodeType := "ieee1516e"
	action := "NO_ACTION"

	obj := NewResignFederationObject(fedName, nodeName, nodeType, action)
	buf, err := SerializePorticoControlMessage(obj)
	if err != nil {
		t.Fatalf("failed to serialize ResignFederation: %v", err)
	}

	decodedObj, err := DeserializePorticoControlMessage(buf)
	if err != nil {
		t.Fatalf("failed to deserialize ResignFederation: %v", err)
	}

	if decodedObj.Class.Name != ClassDescResignFederation.Name {
		t.Fatalf("expected class %s, got %s", ClassDescResignFederation.Name, decodedObj.Class.Name)
	}

	enumVal := decodedObj.Get("resignAction")
	enumObj, ok := enumVal.(*JavaEnum)
	if !ok {
		t.Fatalf("resignAction expected *JavaEnum, got %T (%v)", enumVal, enumVal)
	}
	if enumObj.Name != action {
		t.Errorf("expected enum constant %s, got %s", action, enumObj.Name)
	}
	if enumObj.Class.Name != ClassDescJResignAction.Name {
		t.Errorf("expected enum class %s, got %s", ClassDescJResignAction.Name, enumObj.Class.Name)
	}
}

func TestJOSDecoder_Roundtrip_SyncPointAchieved(t *testing.T) {
	label := "ReadyToRun"
	obj := NewSyncPointAchievedObject(label, 7)
	buf, err := SerializePorticoControlMessage(obj)
	if err != nil {
		t.Fatalf("failed to serialize SyncPointAchieved: %v", err)
	}

	decodedObj, err := DeserializePorticoControlMessage(buf)
	if err != nil {
		t.Fatalf("failed to deserialize SyncPointAchieved: %v", err)
	}

	if decodedObj.Class.Name != ClassDescSyncPointAchieved.Name {
		t.Fatalf("expected class %s, got %s", ClassDescSyncPointAchieved.Name, decodedObj.Class.Name)
	}
	if decodedObj.Get("label") != label {
		t.Errorf("label expected %s, got %v", label, decodedObj.Get("label"))
	}
}

func TestJOSDecoder_ParseWelcomePack(t *testing.T) {
	// Payload simulating the serialized block of the WelcomePack
	// "WelcomePack" + SUID (8b) + Flags (1b: 0x0C) + NumFields (2b: 0x0000) + TC_ENDBLOCKDATA (1b: 0x78) + SuperClass (1b: 0x70) + TC_BLOCKDATA (1b: 0x77) + BlockLen (1b: 0x41)
	prefix := []byte("WelcomePack\x03\xCC\x42\xB0\xDA\x80\x25\xD4\x0C\x00\x00\x78\x70\x77\x41")
	// 4 bytes fedHandle (1), 4 bytes federateHandle (42)
	handles := []byte{0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x2A}
	// UTF strings:
	fedName := []byte("\x00\x11ExampleFederation")
	fedNode := []byte("\x00\x0CValhallaNode")
	fedType := []byte("\x00\x09ieee1516e")

	var raw []byte
	raw = append(raw, prefix...)
	raw = append(raw, handles...)
	raw = append(raw, fedName...)
	raw = append(raw, fedNode...)
	raw = append(raw, fedType...)

	info, err := ParseWelcomePack(raw)
	if err != nil {
		t.Fatalf("failed to parse the WelcomePack: %v", err)
	}

	if info.FederationHandle != 1 {
		t.Errorf("FederationHandle expected 1, got %d", info.FederationHandle)
	}
	if info.FederateHandle != 42 {
		t.Errorf("FederateHandle expected 42, got %d", info.FederateHandle)
	}
	if info.FederationName != "ExampleFederation" {
		t.Errorf("FederationName expected ExampleFederation, got %s", info.FederationName)
	}
	if info.FederateName != "ValhallaNode" {
		t.Errorf("FederateName expected ValhallaNode, got %s", info.FederateName)
	}
	if info.FederateType != "ieee1516e" {
		t.Errorf("FederateType expected ieee1516e, got %s", info.FederateType)
	}
}

func TestJOSDecoder_InvalidHeaders(t *testing.T) {
	// 1. Data too short
	dec := NewJOSDecoder([]byte{0xAC, 0xED})
	if err := dec.ReadStreamHeader(); err == nil {
		t.Error("expected an error for a truncated header")
	}

	// 2. Wrong magic
	dec2 := NewJOSDecoder([]byte{0x12, 0x34, 0x00, 0x05})
	if err := dec2.ReadStreamHeader(); err == nil {
		t.Error("expected an error for a wrong STREAM_MAGIC")
	}
}
