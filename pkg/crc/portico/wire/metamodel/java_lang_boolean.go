package metamodel

// ClassDescBoolean represents the java.lang.Boolean wrapper
// Official JVM SUID: -3665804199014368530L (0xCD207280D59CFAEE)
var ClassDescBoolean = &ClassDesc{
	Name:             "java.lang.Boolean",
	SerialVersionUID: 0xCD207280D59CFAEE,
	Flags:            SC_SERIALIZABLE,
	Fields: []FieldDesc{
		{Name: "value", Type: TypeBoolean},
	},
	Super: ClassDescObject,
}

func init() {
	RegisterClassDesc(ClassDescBoolean)
}

// NewJavaBoolean creates a serializable java.lang.Boolean object
func NewJavaBoolean(val bool) *JavaObject {
	obj := NewJavaObject(ClassDescBoolean)
	obj.Set("value", val)
	return obj
}
