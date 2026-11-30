package wire

import (
	"github.com/icemagno/valhalla/pkg/crc/core"
	"github.com/icemagno/valhalla/pkg/crc/portico/wire/metamodel"
	"github.com/icemagno/valhalla/pkg/logger"
)

var logWireTemplates = logger.NewLogger("Portico-Wire")

func mustSerializeControl(op string, obj *metamodel.JavaObject) []byte {
	data, err := SerializePorticoControlMessage(obj)
	if err != nil {
		logWireTemplates.Error("failed to serialize %s: %v", op, err)
		return nil
	}
	return data
}

// BuildSuccessResponsePayload builds the official success ResponseMessage in Go
func BuildSuccessResponsePayload() []byte {
	return mustSerializeControl("SuccessResponse", metamodel.NewResponseMessage(false))
}

// BuildCreateFederationResponsePayload builds the ExtendedSuccessResponse in Go, with the federation handle
// packed in a java.lang.Integer under the official keys "result" and "federationHandle"
func BuildCreateFederationResponsePayload(fedHandle int32, optFedName ...string) []byte {
	fedName := "ExampleFederation"
	if len(optFedName) > 0 && optFedName[0] != "" {
		fedName = optFedName[0]
	}

	intObj := metamodel.NewJavaInteger(fedHandle)
	resp := metamodel.NewExtendedSuccessResponse(intObj)

	// The Portico CreateFederationHandler explicitly calls context.getSuccessResultAsInt("federationHandle")
	if hm, ok := resp.Get("results").(*metamodel.JavaObject); ok {
		if entries, ok := hm.Get("entries").(map[string]any); ok {
			entries["federationHandle"] = intObj
			entries["federationName"] = fedName
		}
	}

	return mustSerializeControl("CreateFederationResponse", resp)
}

// BuildWelcomePackPayload builds the official WelcomePack in Go with the assigned handles
func BuildWelcomePackPayload(fedHandle, federateHandle int32, optNames ...string) ([]byte, error) {
	return BuildWelcomePackPayloadWithFOM(fedHandle, federateHandle, nil, optNames...)
}

// BuildWelcomePackPayloadWithFOM builds the official WelcomePack in Go with the assigned handles and a synthesized ObjectModel
func BuildWelcomePackPayloadWithFOM(fedHandle, federateHandle int32, omt *core.OMTRegistry, optNames ...string) ([]byte, error) {
	fedName := "ExampleFederation"
	federateName := "Thor"
	federateType := "ieee1516e"
	if len(optNames) > 0 && optNames[0] != "" {
		fedName = optNames[0]
	}
	if len(optNames) > 1 && optNames[1] != "" {
		federateName = optNames[1]
	}
	if len(optNames) > 2 && optNames[2] != "" {
		federateType = optNames[2]
	}

	wp := metamodel.NewWelcomePack(fedHandle, federateHandle, fedName, federateName, federateType)
	if omt != nil {
		fomObj := SynthesizePorticoObjectModel(omt)
		wp.Set("fom", fomObj)
	}
	resp := metamodel.NewExtendedSuccessResponse(wp)
	return SerializePorticoControlMessage(resp)
}

// BuildAnnounceSyncPointPayload builds the AnnounceSyncPoint notification payload
func BuildAnnounceSyncPointPayload(label string) ([]byte, error) {
	obj := metamodel.NewAnnounceSyncPoint(label)
	return SerializePorticoControlMessage(obj)
}

// BuildFederationSynchronizedPayload builds the FederationSynchronized notification payload
func BuildFederationSynchronizedPayload(label string) ([]byte, error) {
	obj := metamodel.NewFederationSynchronized(label)
	return SerializePorticoControlMessage(obj)
}

// BuildErrorResponsePayload builds the official error ResponseMessage in Go
func BuildErrorResponsePayload(errMsg string) []byte {
	resp := metamodel.NewResponseMessage(true)
	if errMsg != "" {
		resp.Set("exception", errMsg)
	}
	return mustSerializeControl("ErrorResponse", resp)
}

// BuildDoubleResponsePayload builds the ExtendedSuccessResponse in Go
// packing a java.lang.Double as the result (e.g. EnableTimeRegulation)
func BuildDoubleResponsePayload(val float64) []byte {
	dblObj := metamodel.NewJavaDouble(val)
	resp := metamodel.NewExtendedSuccessResponse(dblObj)
	return mustSerializeControl("DoubleResponse", resp)
}

// BuildIntegerResponsePayload builds the ExtendedSuccessResponse in Go
// packing a java.lang.Integer as the result (e.g. RegisterObjectInstance returning the ObjectHandle)
func BuildIntegerResponsePayload(val int32) []byte {
	intObj := metamodel.NewJavaInteger(val)
	resp := metamodel.NewExtendedSuccessResponse(intObj)
	return mustSerializeControl("IntegerResponse", resp)
}

// BuildRegisterObjectResponsePayload builds the ExtendedSuccessResponse in Go, with the keys required by the
// Portico RegisterObjectHandler ("object-handle", "object-name", "object-class", "result")
func BuildRegisterObjectResponsePayload(objHandle, classHandle int32, objName string) []byte {
	intObj := metamodel.NewJavaInteger(objHandle)
	resp := metamodel.NewExtendedSuccessResponse(intObj)

	if hm, ok := resp.Get("results").(*metamodel.JavaObject); ok {
		if entries, ok := hm.Get("entries").(map[string]any); ok {
			entries["object-handle"] = intObj
			entries["object-name"] = objName
			entries["object-class"] = metamodel.NewJavaInteger(classHandle)
			entries["result"] = intObj
		}
	}

	return mustSerializeControl("RegisterObjectResponse", resp)
}

// BuildTimeAdvanceGrantPayload builds the TimeAdvanceGrant notification payload
func BuildTimeAdvanceGrantPayload(targetFederate int32, time float64) ([]byte, error) {
	tag := metamodel.NewTimeAdvanceGrant(targetFederate, time)
	return SerializePorticoControlMessage(tag)
}

// BuildDiscoverObjectPayload builds the DiscoverObject notification payload for Portico federates
func BuildDiscoverObjectPayload(objectHandle, classHandle int32, objectName string) ([]byte, error) {
	obj := metamodel.NewDiscoverObject(objectHandle, classHandle, objectName)
	return SerializePorticoControlMessage(obj)
}

// BuildDeleteObjectPayload builds the DeleteObject notification payload for Portico federates
func BuildDeleteObjectPayload(objectHandle int32, tag []byte) ([]byte, error) {
	obj := metamodel.NewDeleteObject(objectHandle, tag)
	return SerializePorticoControlMessage(obj)
}

// BuildReflectAttributesPayload builds the ReflectAttributes notification payload for Portico federates
func BuildReflectAttributesPayload(objectId int32, attrs map[int32][]byte, tag []byte) ([]byte, error) {
	return BuildReflectAttributesWithTimePayload(objectId, attrs, tag, false, 0)
}

// BuildReflectAttributesWithTimePayload builds ReflectAttributes keeping the TSO logical timestamp when hasTime=true
func BuildReflectAttributesWithTimePayload(objectId int32, attrs map[int32][]byte, tag []byte, hasTime bool, timestamp float64) ([]byte, error) {
	entries := make(map[any]any, len(attrs))
	for k, v := range attrs {
		entries[metamodel.NewJavaInteger(k)] = v
	}
	obj := metamodel.NewReflectAttributes(objectId, entries, tag)
	if hasTime {
		obj.Set("timestamp", timestamp)
	}
	return SerializePorticoControlMessage(obj)
}

// BuildReceiveInteractionPayload builds the ReceiveInteraction notification payload for Portico federates
func BuildReceiveInteractionPayload(interactionId int32, params map[int32][]byte, tag []byte) ([]byte, error) {
	return BuildReceiveInteractionWithTimePayload(interactionId, params, tag, false, 0)
}

// BuildReceiveInteractionWithTimePayload builds ReceiveInteraction keeping the TSO logical timestamp when hasTime=true
func BuildReceiveInteractionWithTimePayload(interactionId int32, params map[int32][]byte, tag []byte, hasTime bool, timestamp float64) ([]byte, error) {
	entries := make(map[any]any, len(params))
	for k, v := range params {
		entries[metamodel.NewJavaInteger(k)] = v
	}
	obj := metamodel.NewReceiveInteraction(interactionId, entries, tag)
	if hasTime {
		obj.Set("timestamp", timestamp)
	}
	return SerializePorticoControlMessage(obj)
}

// NewRegisterObjectMsg builds the Portico RegisterObject request payload
func NewRegisterObjectMsg(classHandle int32, objectName string) ([]byte, error) {
	obj := metamodel.NewRegisterObject(classHandle, objectName)
	return SerializePorticoControlMessage(obj)
}

// NewUpdateAttributesMsg builds the Portico UpdateAttributes request payload
func NewUpdateAttributesMsg(objectId int32, attrs map[int32][]byte, tag []byte) ([]byte, error) {
	entries := make(map[any]any, len(attrs))
	for k, v := range attrs {
		entries[metamodel.NewJavaInteger(k)] = v
	}
	obj := metamodel.NewUpdateAttributes(objectId, entries, tag)
	return SerializePorticoControlMessage(obj)
}

// ExtractFederateNameFromJoinPayload extracts the federateName from the raw JoinFederation payload, as a
// fallback when complex, optional FOM structures fail in the tree
func ExtractFederateNameFromJoinPayload(payload []byte) string {
	dec := NewJOSDecoder(payload)
	if err := dec.ReadStreamHeader(); err != nil {
		return ""
	}

	// Try to read the JoinFederation root object
	objAny, err := dec.ReadObject()
	if err != nil {
		return ""
	}

	if jo, ok := objAny.(*metamodel.JavaObject); ok {
		if fn, ok := jo.Get("federateName").(string); ok && fn != "" {
			return fn
		}
	}
	return ""
}
