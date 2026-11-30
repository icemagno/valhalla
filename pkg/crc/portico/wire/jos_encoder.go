package wire

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"math"
)

// JOSEncoder is the generic, agnostic Java serialization engine in Go (equivalent to ObjectOutputStream)
type JOSEncoder struct {
	w          *bytes.Buffer
	writtenHdr bool
	refMap     map[string]uint32
	nextHandle uint32
	err        error
}

// NewJOSEncoder creates a new JOS encoder
func NewJOSEncoder() *JOSEncoder {
	return &JOSEncoder{
		w:          &bytes.Buffer{},
		refMap:     make(map[string]uint32),
		nextHandle: BaseWireHandle,
	}
}

// WriteStreamHeader writes the official Java stream header (0xACED 0x0005)
func (e *JOSEncoder) WriteStreamHeader() {
	if !e.writtenHdr {
		binary.Write(e.w, binary.BigEndian, uint16(0xACED))
		binary.Write(e.w, binary.BigEndian, uint16(0x0005))
		e.writtenHdr = true
	}
}

// WriteByte writes a byte to the stream
func (e *JOSEncoder) WriteByte(b byte) error {
	return e.w.WriteByte(b)
}

// WriteInt16 writes a Big-Endian 16-bit integer to the stream
func (e *JOSEncoder) WriteInt16(v int16) {
	binary.Write(e.w, binary.BigEndian, v)
}

// WriteInt32 writes a Big-Endian 32-bit integer to the stream
func (e *JOSEncoder) WriteInt32(v int32) {
	binary.Write(e.w, binary.BigEndian, v)
}

// WriteUint16 writes a Big-Endian 16-bit unsigned integer to the stream
func (e *JOSEncoder) WriteUint16(v uint16) {
	binary.Write(e.w, binary.BigEndian, v)
}

// WriteUint64 writes a Big-Endian 64-bit unsigned integer to the stream
func (e *JOSEncoder) WriteUint64(v uint64) {
	binary.Write(e.w, binary.BigEndian, v)
}

// WriteDouble writes a 64-bit floating point number to the stream
func (e *JOSEncoder) WriteDouble(v float64) {
	binary.Write(e.w, binary.BigEndian, math.Float64bits(v))
}

// WriteString writes a Java string as TC_STRING or TC_REFERENCE, recording a sticky error if it exceeds MaxUint16.
func (e *JOSEncoder) WriteString(s string) {
	if e.err != nil {
		return
	}
	if err := e.writeString(s); err != nil {
		e.err = err
	}
}

// Err returns any sticky error accumulated during CustomWrite.
func (e *JOSEncoder) Err() error {
	return e.err
}

// WriteBlockData writes an opaque block of binary data (TC_BLOCKDATA, or TC_BLOCKDATALONG if > 255B)
func (e *JOSEncoder) WriteBlockData(data []byte) {
	if len(data) <= 255 {
		e.w.WriteByte(TC_BLOCKDATA)
		e.w.WriteByte(byte(len(data)))
	} else {
		e.w.WriteByte(0x7A) // TC_BLOCKDATALONG
		_ = binary.Write(e.w, binary.BigEndian, int32(len(data)))
	}
	e.w.Write(data)
}

// WriteObject serializes any Java object from its class descriptor tree
func (e *JOSEncoder) WriteObject(obj any) error {
	e.WriteStreamHeader()

	if obj == nil {
		e.w.WriteByte(TC_NULL)
		return nil
	}

	var err error
	switch v := obj.(type) {
	case string:
		err = e.writeString(v)
	case *JavaObject:
		err = e.writeJavaObject(v)
	case *JavaEnum:
		err = e.writeJavaEnum(v)
	case []byte:
		if v == nil {
			e.w.WriteByte(TC_NULL)
		} else {
			err = e.writeByteArray(v)
		}
	default:
		return fmt.Errorf("jos encoder: type not supported for direct serialization: %T", obj)
	}
	if err != nil {
		return err
	}
	return e.err
}

// writeJavaEnum serializes a Java enum constant (TC_ENUM)
func (e *JOSEncoder) writeJavaEnum(en *JavaEnum) error {
	if en == nil || en.Class == nil {
		e.w.WriteByte(TC_NULL)
		return nil
	}

	refKey := fmt.Sprintf("enum:%p", en)
	if handle, exists := e.refMap[refKey]; exists {
		e.writeReference(handle)
		return nil
	}

	e.w.WriteByte(TC_ENUM)
	if err := e.writeClassDesc(en.Class); err != nil {
		return err
	}
	e.assignHandle(refKey)
	// Java readEnum strictly requires TC_STRING (0x74) or TC_LONGSTRING (0x7C), never TC_REFERENCE (0x71)
	e.w.WriteByte(TC_STRING)
	if err := e.writeUTF(en.Name); err != nil {
		return err
	}
	e.assignHandle(fmt.Sprintf("enum_name:%d", e.nextHandle))
	return nil
}

// writeString writes a Java string as TC_STRING, or as TC_REFERENCE if already pooled
func (e *JOSEncoder) writeString(s string) error {
	refKey := "str:" + s
	if handle, exists := e.refMap[refKey]; exists {
		e.writeReference(handle)
		return nil
	}

	if len(s) > math.MaxUint16 {
		return fmt.Errorf("jos encoder: string length %d exceeds uint16 maximum (%d)", len(s), math.MaxUint16)
	}
	e.w.WriteByte(TC_STRING)
	if err := e.writeUTF(s); err != nil {
		return err
	}
	e.assignHandle(refKey)
	return nil
}

func (e *JOSEncoder) writeReference(handle uint32) {
	e.w.WriteByte(TC_REFERENCE)
	binary.Write(e.w, binary.BigEndian, handle)
}

func (e *JOSEncoder) assignHandle(key string) uint32 {
	h := e.nextHandle
	e.refMap[key] = h
	e.nextHandle++
	return h
}

func (e *JOSEncoder) writeUTF(s string) error {
	if len(s) > math.MaxUint16 {
		return fmt.Errorf("jos encoder: UTF string length %d exceeds uint16 maximum (%d)", len(s), math.MaxUint16)
	}
	binary.Write(e.w, binary.BigEndian, uint16(len(s)))
	e.w.WriteString(s)
	return nil
}

// writeJavaObject serializes the Java object instance (TC_OBJECT) and its hierarchy
func (e *JOSEncoder) writeJavaObject(obj *JavaObject) error {
	if obj.Class == nil {
		return fmt.Errorf("jos encoder: object without a class descriptor (ClassDesc nil)")
	}

	refKey := fmt.Sprintf("obj:%p", obj)
	if handle, exists := e.refMap[refKey]; exists {
		e.writeReference(handle)
		return nil
	}

	e.w.WriteByte(TC_OBJECT)
	if err := e.writeClassDesc(obj.Class); err != nil {
		return err
	}
	e.assignHandle(refKey)

	// Collect the class hierarchy from the root (Object) down to the leaf (concrete class)
	chain := getClassHierarchy(obj.Class)

	// If the object is Externalizable, only its own CustomWriter (writeExternal) runs
	if obj.Class.Flags&SC_EXTERNALIZABLE != 0 {
		if obj.Class.CustomWriter != nil {
			if err := obj.Class.CustomWriter(e, obj); err != nil {
				return err
			}
		}
		return nil
	}

	// Standard Serializable object: walk from the base class to the concrete class
	for _, cls := range chain {
		// 1. Write the declared fields of the class (defaultWriteObject) unless it is CustomOnly
		if !cls.CustomOnly {
			for _, field := range cls.Fields {
				val := obj.Fields[field.Name]
				if err := e.writeFieldValue(field, val); err != nil {
					return fmt.Errorf("failed to write field %q of class %s: %w", field.Name, cls.Name, err)
				}
			}
		}

		// 2. If the class has a custom writeObject (SC_WRITE_METHOD), run it
		if cls.Flags&SC_WRITE_METHOD != 0 && cls.CustomWriter != nil {
			if err := cls.CustomWriter(e, obj); err != nil {
				return err
			}
		}
	}

	return nil
}

// writeClassDesc writes the metadata chain of the class (TC_CLASSDESC)
func (e *JOSEncoder) writeClassDesc(cls *ClassDesc) error {
	if cls == nil {
		e.w.WriteByte(TC_NULL)
		return nil
	}

	refKey := "cls:" + cls.Name
	if handle, exists := e.refMap[refKey]; exists {
		e.writeReference(handle)
		return nil
	}

	if len(cls.Fields) > math.MaxUint16 {
		return fmt.Errorf("jos encoder: class %q field count %d exceeds uint16 maximum", cls.Name, len(cls.Fields))
	}
	e.w.WriteByte(TC_CLASSDESC)
	if err := e.writeUTF(cls.Name); err != nil {
		return err
	}
	binary.Write(e.w, binary.BigEndian, cls.SerialVersionUID)
	e.w.WriteByte(cls.Flags)
	binary.Write(e.w, binary.BigEndian, uint16(len(cls.Fields)))

	// Register the handle of the class descriptor
	e.assignHandle(refKey)

	// Describe the declared fields
	for _, field := range cls.Fields {
		e.w.WriteByte(byte(field.Type))
		if err := e.writeUTF(field.Name); err != nil {
			return err
		}
		if field.Type == TypeObject || field.Type == TypeArray {
			if err := e.writeString(field.ClassName); err != nil {
				return err
			}
		}
	}

	e.w.WriteByte(TC_ENDBLOCKDATA)

	// Write the superclass recursively
	return e.writeClassDesc(cls.Super)
}

func (e *JOSEncoder) writeFieldValue(field FieldDesc, val any) error {
	switch field.Type {
	case TypeBoolean:
		b, _ := val.(bool)
		if b {
			e.w.WriteByte(1)
		} else {
			e.w.WriteByte(0)
		}
	case TypeByte:
		b, _ := val.(byte)
		e.w.WriteByte(b)
	case TypeShort:
		s, _ := val.(int16)
		binary.Write(e.w, binary.BigEndian, s)
	case TypeInt:
		var i int32
		switch v := val.(type) {
		case int:
			i = int32(v)
		case int32:
			i = v
		case uint32:
			i = int32(v)
		}
		binary.Write(e.w, binary.BigEndian, i)
	case TypeLong:
		var l int64
		switch v := val.(type) {
		case int64:
			l = v
		case uint64:
			l = int64(v)
		case int:
			l = int64(v)
		}
		binary.Write(e.w, binary.BigEndian, l)
	case TypeFloat:
		var f float32
		switch v := val.(type) {
		case float32:
			f = v
		case float64:
			f = float32(v)
		}
		binary.Write(e.w, binary.BigEndian, math.Float32bits(f))
	case TypeDouble:
		d, _ := val.(float64)
		binary.Write(e.w, binary.BigEndian, math.Float64bits(d))
	case TypeChar:
		var c uint16
		switch v := val.(type) {
		case rune:
			c = uint16(v)
		case uint16:
			c = v
		}
		binary.Write(e.w, binary.BigEndian, c)
	case TypeObject, TypeArray:
		return e.WriteObject(val)
	default:
		return fmt.Errorf("unknown field type: %s", field.Type)
	}
	return nil
}

func getClassHierarchy(cls *ClassDesc) []*ClassDesc {
	var list []*ClassDesc
	for c := cls; c != nil; c = c.Super {
		list = append([]*ClassDesc{c}, list...) // Insert at the start to reverse the order (base first)
	}
	return list
}

func (e *JOSEncoder) writeByteArray(data []byte) error {
	refKey := fmt.Sprintf("arr:%p", data)
	if handle, exists := e.refMap[refKey]; exists {
		e.writeReference(handle)
		return nil
	}

	e.w.WriteByte(TC_ARRAY)
	byteArrDesc := &ClassDesc{
		Name:             "[B",
		SerialVersionUID: 0,
		Flags:            SC_SERIALIZABLE,
		Fields:           nil,
		Super:            nil,
	}
	if err := e.writeClassDesc(byteArrDesc); err != nil {
		return err
	}
	e.assignHandle(refKey)
	binary.Write(e.w, binary.BigEndian, int32(len(data)))
	e.w.Write(data)
	return nil
}

// Bytes returns the full generated byte slice
func (e *JOSEncoder) Bytes() []byte {
	return e.w.Bytes()
}

// WriteTo flushes the serialized bytes to an arbitrary writer
func (e *JOSEncoder) WriteTo(w io.Writer) (int64, error) {
	n, err := w.Write(e.w.Bytes())
	return int64(n), err
}
