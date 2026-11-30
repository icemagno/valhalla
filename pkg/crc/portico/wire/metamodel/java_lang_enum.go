package metamodel

// ClassDescJavaEnum is the canonical superclass of Java language enums
var ClassDescJavaEnum = &ClassDesc{
	Name:             "java.lang.Enum",
	SerialVersionUID: 0,
	Flags:            SC_SERIALIZABLE | SC_ENUM,
	Fields:           nil,
	Super:            ClassDescObject,
}

func init() {
	RegisterClassDesc(ClassDescJavaEnum)
}
