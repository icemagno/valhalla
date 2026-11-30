package metamodel

// ClassDescTimeAdvanceGrant represents the official Portico TimeAdvanceGrant message
// Official SUID: 98121116105109L
var ClassDescTimeAdvanceGrant = &ClassDesc{
	Name:             "org.portico2.common.services.time.msg.TimeAdvanceGrant",
	SerialVersionUID: 98121116105109,
	Flags:            SC_SERIALIZABLE,
	Fields: []FieldDesc{
		{Name: "time", Type: TypeDouble},
	},
	Super: ClassDescPorticoMessage,
}

// ClassDescTimeAdvanceRequest represents the Portico TimeAdvanceRequest request
var ClassDescTimeAdvanceRequest = &ClassDesc{
	Name:             "org.portico2.common.services.time.msg.TimeAdvanceRequest",
	SerialVersionUID: 98121116105109,
	Flags:            SC_SERIALIZABLE,
	Fields: []FieldDesc{
		{Name: "time", Type: TypeDouble},
		{Name: "tara", Type: TypeBoolean},
	},
	Super: ClassDescPorticoMessage,
}

func init() {
	RegisterClassDesc(ClassDescTimeAdvanceGrant)
	RegisterClassDesc(ClassDescTimeAdvanceRequest)
}

// NewTimeAdvanceGrant builds a TimeAdvanceGrant instance for the target federate
func NewTimeAdvanceGrant(targetFederate int32, time float64) *JavaObject {
	obj := NewJavaObject(ClassDescTimeAdvanceGrant)
	obj.Set("isAsync", true)
	obj.Set("isFromRti", true)
	obj.Set("sourceFederate", int32(0))
	obj.Set("targetFederate", targetFederate)
	obj.Set("targetFederation", int32(1))
	obj.Set("timestamp", time)
	obj.Set("time", time)
	return obj
}
