package metamodel

// ClassDescRtiProbe represents the presence probe of the RTI executive
// Official SUID: 98121116105109L
var ClassDescRtiProbe = &ClassDesc{
	Name:             "org.portico2.common.services.federation.msg.RtiProbe",
	SerialVersionUID: 98121116105109,
	Flags:            SC_SERIALIZABLE,
	Fields:           nil, // No extra fields in the subclass
	Super:            ClassDescPorticoMessage,
}

func init() {
	RegisterClassDesc(ClassDescRtiProbe)
}

// NewRtiProbe builds an RtiProbe instance
func NewRtiProbe() *JavaObject {
	obj := NewJavaObject(ClassDescRtiProbe)
	obj.Set("isAsync", false)
	obj.Set("isFromRti", false)
	obj.Set("sourceFederate", int32(-1))
	obj.Set("targetFederate", int32(0))
	obj.Set("targetFederation", int32(-1))
	obj.Set("timestamp", float64(-1.0))
	return obj
}
