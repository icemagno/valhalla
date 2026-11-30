package metamodel

// ClassDescInteger represents the java.lang.Integer wrapper
// Official JVM SUID: 1360196720211904840L (0x12E2A0A4F7818738)
var ClassDescInteger = &ClassDesc{
	Name:             "java.lang.Integer",
	SerialVersionUID: 0x12E2A0A4F7818738,
	Flags:            SC_SERIALIZABLE,
	Fields: []FieldDesc{
		{Name: "value", Type: TypeInt},
	},
	Super: ClassDescNumber,
}

func init() {
	RegisterClassDesc(ClassDescInteger)
}

// NewJavaInteger creates a serializable java.lang.Integer object
func NewJavaInteger(val int32) *JavaObject {
	obj := NewJavaObject(ClassDescInteger)
	obj.Set("value", val)
	return obj
}
