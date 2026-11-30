package metamodel

// ClassDescNumber represents the abstract superclass of Java numbers (java.lang.Number)
// Official JVM SUID: -8742448824652078972L (0x86AC951D0B94E08B)
var ClassDescNumber = &ClassDesc{
	Name:             "java.lang.Number",
	SerialVersionUID: 0x86AC951D0B94E08B,
	Flags:            SC_SERIALIZABLE,
	Fields:           nil,
	Super:            ClassDescObject,
}

func init() {
	RegisterClassDesc(ClassDescNumber)
}
