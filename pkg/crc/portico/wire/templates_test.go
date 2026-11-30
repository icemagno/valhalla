package wire

import (
	"testing"

	"github.com/icemagno/valhalla/pkg/crc/portico/wire/metamodel"
)

func TestTemplates_BuildWelcomePackAndSuccess(t *testing.T) {
	succ := BuildSuccessResponsePayload()
	if len(succ) != 83 {
		t.Errorf("expected ResponseMessage size 83, got %d", len(succ))
	}

	wp, err := BuildWelcomePackPayload(1, 42)
	if err != nil {
		t.Fatalf("failed to build the WelcomePack: %v", err)
	}

	info, err := ParseWelcomePack(wp)
	if err != nil {
		t.Fatalf("failed to parse the built WelcomePack: %v", err)
	}

	if info.FederationHandle != 1 {
		t.Errorf("FederationHandle expected 1, got %d", info.FederationHandle)
	}
	if info.FederateHandle != 42 {
		t.Errorf("FederateHandle expected 42, got %d", info.FederateHandle)
	}

	cfResp := BuildCreateFederationResponsePayload(7)
	if len(cfResp) == 0 {
		t.Fatal("expected a non-empty payload for CreateFederationResponse")
	}

	errResp := BuildErrorResponsePayload("test error")
	decErr, err := DeserializePorticoControlMessage(errResp)
	if err != nil {
		t.Fatalf("failed to deserialize ErrorResponse: %v", err)
	}
	if isErr, _ := decErr.Get("isError").(bool); !isErr {
		t.Errorf("expected isError=true in ErrorResponse")
	}
	if exc, _ := decErr.Get("exception").(string); exc != "test error" {
		t.Errorf("expected exception='test error', got %q", exc)
	}
	regResp := BuildRegisterObjectResponsePayload(10, 1034, "Thor_Soda")
	if len(regResp) == 0 {
		t.Fatal("expected a non-empty payload for RegisterObjectResponse")
	}
	decReg, err := DeserializePorticoControlMessage(regResp)
	if err != nil {
		t.Fatalf("failed to deserialize RegisterObjectResponse: %v", err)
	}
	results := decReg.Get("results").(*metamodel.JavaObject)
	var handleVal any
	var nameVal any
	switch m := results.Get("entries").(type) {
	case map[string]any:
		handleVal = m["object-handle"]
		nameVal = m["object-name"]
	case map[any]any:
		handleVal = m["object-handle"]
		nameVal = m["object-name"]
	}
	if handleVal == nil {
		t.Errorf("key 'object-handle' not found in RegisterObjectResponse")
	}
	if nameVal != "Thor_Soda" {
		t.Errorf("unexpected key 'object-name': %v", nameVal)
	}
}

func TestHashSet_MetamodelRoundtrip(t *testing.T) {
	hs := metamodel.NewJavaHashSet([]any{"item1", "item2"})
	enc := NewJOSEncoder()
	if err := enc.WriteObject(hs); err != nil {
		t.Fatalf("failed to encode the HashSet: %v", err)
	}

	dec := NewJOSDecoder(enc.Bytes())
	objAny, err := dec.ReadObject()
	if err != nil {
		t.Fatalf("failed to decode the HashSet: %v", err)
	}

	obj, ok := objAny.(*metamodel.JavaObject)
	if !ok {
		t.Fatalf("expected *JavaObject, got %T", objAny)
	}

	elements, ok := obj.Get("elements").([]any)
	if !ok || len(elements) != 2 {
		t.Fatalf("expected 2 elements in the HashSet, got %v", elements)
	}
}

func TestTimeManagement_MetamodelPayloads(t *testing.T) {
	dblResp := BuildDoubleResponsePayload(0.0)
	if len(dblResp) == 0 {
		t.Fatal("expected a non-empty payload for DoubleResponse")
	}

	obj, err := DeserializePorticoControlMessage(dblResp)
	if err != nil {
		t.Fatalf("failed to decode DoubleResponse: %v", err)
	}
	resultsMap, ok := obj.Get("results").(*metamodel.JavaObject)
	if !ok {
		t.Fatalf("expected results HashMap, got %T", obj.Get("results"))
	}
	entries, ok := resultsMap.Get("entries").(map[any]any)
	if !ok {
		t.Fatalf("expected entries map, got %T", resultsMap.Get("entries"))
	}
	resObj, ok := entries["result"].(*metamodel.JavaObject)
	if !ok {
		t.Fatalf("expected resObj *JavaObject, got %T", entries["result"])
	}
	val, ok := resObj.Get("value").(float64)
	if !ok || val != 0.0 {
		t.Fatalf("expected double 0.0, got %v", resObj.Get("value"))
	}

	tagPayload, err := BuildTimeAdvanceGrantPayload(1, 1.0)
	if err != nil {
		t.Fatalf("failed to build TimeAdvanceGrant: %v", err)
	}
	if len(tagPayload) == 0 {
		t.Fatal("expected a non-empty payload for TimeAdvanceGrant")
	}
}
