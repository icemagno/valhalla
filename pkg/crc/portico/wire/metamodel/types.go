package metamodel

import (
	"fmt"
	"sort"
)

// Canonical constants of the Java Object Serialization (JOS) specification
const (
	TC_NULL           byte = 0x70
	TC_REFERENCE      byte = 0x71
	TC_CLASSDESC      byte = 0x72
	TC_OBJECT         byte = 0x73
	TC_STRING         byte = 0x74
	TC_ARRAY          byte = 0x75
	TC_CLASS          byte = 0x76
	TC_BLOCKDATA      byte = 0x77
	TC_ENDBLOCKDATA   byte = 0x78
	TC_RESET          byte = 0x79
	TC_BLOCKDATALONG  byte = 0x7A
	TC_EXCEPTION      byte = 0x7B
	TC_LONGSTRING     byte = 0x7C
	TC_PROXYCLASSDESC byte = 0x7D
	TC_ENUM           byte = 0x7E

	SC_WRITE_METHOD   byte = 0x01
	SC_SERIALIZABLE   byte = 0x02
	SC_EXTERNALIZABLE byte = 0x04
	SC_BLOCK_DATA     byte = 0x08
	SC_ENUM           byte = 0x10

	BaseWireHandle uint32 = 0x007E0000
)

// FieldType represents the primitive or object type code of the JOS specification
type FieldType byte

const (
	TypeBoolean FieldType = 'Z' // 0x5A
	TypeByte    FieldType = 'B' // 0x42
	TypeChar    FieldType = 'C' // 0x43
	TypeShort   FieldType = 'S' // 0x53
	TypeInt     FieldType = 'I' // 0x49
	TypeLong    FieldType = 'J' // 0x4A
	TypeFloat   FieldType = 'F' // 0x46
	TypeDouble  FieldType = 'D' // 0x44
	TypeObject  FieldType = 'L' // 0x4C
	TypeArray   FieldType = '[' // 0x5B
)

func (t FieldType) String() string {
	return string([]byte{byte(t)})
}

// FieldDesc describes the metadata of a field in the Java class declaration
type FieldDesc struct {
	Name      string
	Type      FieldType
	ClassName string // Used when Type == TypeObject or TypeArray (e.g. "Ljava/lang/String;")
}

// JOSWriter defines the write interface for custom methods (writeObject / writeExternal)
type JOSWriter interface {
	WriteByte(b byte) error
	WriteInt16(v int16)
	WriteInt32(v int32)
	WriteUint16(v uint16)
	WriteUint64(v uint64)
	WriteDouble(v float64)
	WriteBlockData(data []byte)
	WriteObject(obj any) error
	WriteString(s string)
}

// JOSReader defines the read interface for custom methods (readObject / readExternal)
type JOSReader interface {
	ReadByte() (byte, error)
	ReadInt16() (int16, error)
	ReadInt32() (int32, error)
	ReadUint16() (uint16, error)
	ReadUint64() (uint64, error)
	ReadDouble() (float64, error)
	ReadBlockData() ([]byte, error)
	ReadObject() (any, error)
	ReadString() (string, error)
}

// ClassDesc represents the metadata tree of a serializable Java class
type ClassDesc struct {
	Name             string
	SerialVersionUID uint64
	Flags            byte
	Fields           []FieldDesc
	Super            *ClassDesc
	CustomOnly       bool // If true, the writeObject of the class does not run defaultWriteObject (e.g. PorticoMessage, ResponseMessage)

	// CustomWriter lets classes with writeObject/writeExternal inject their data blocks
	CustomWriter func(w JOSWriter, obj *JavaObject) error

	// CustomReader lets classes with readObject/readExternal consume their data blocks
	CustomReader func(r JOSReader, obj *JavaObject) error
}

// JavaObject represents a live instance of a serializable Java object
type JavaObject struct {
	Class  *ClassDesc
	Fields map[string]any
}

// NewJavaObject creates a new generic object with an initialized field map
func NewJavaObject(class *ClassDesc) *JavaObject {
	return &JavaObject{
		Class:  class,
		Fields: make(map[string]any),
	}
}

// Set assigns a value to a field, with fluent chaining
func (o *JavaObject) Set(name string, value any) *JavaObject {
	o.Fields[name] = value
	return o
}

// Get returns the value of a field
func (o *JavaObject) Get(name string) any {
	return o.Fields[name]
}

func (o *JavaObject) String() string {
	if o == nil {
		return "<nil>"
	}
	if o.Class == nil {
		return "JavaObject{Class: <nil>}"
	}
	keys := make([]string, 0, len(o.Fields))
	for k := range o.Fields {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return fmt.Sprintf("JavaObject{Class: %s, FieldKeys: %v}", o.Class.Name, keys)
}

// JavaEnum represents a serializable Java enum constant
type JavaEnum struct {
	Class *ClassDesc
	Name  string
}

// NewJavaEnum creates a new reference to an enum constant
func NewJavaEnum(class *ClassDesc, name string) *JavaEnum {
	return &JavaEnum{
		Class: class,
		Name:  name,
	}
}

func (e *JavaEnum) String() string {
	if e.Class == nil {
		return fmt.Sprintf("JavaEnum{Class: <nil>, Name: %s}", e.Name)
	}
	return fmt.Sprintf("JavaEnum{Class: %s, Name: %s}", e.Class.Name, e.Name)
}
