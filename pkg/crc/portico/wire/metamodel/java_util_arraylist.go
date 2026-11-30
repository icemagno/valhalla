package metamodel

import "fmt"

// ClassDescArrayList represents the canonical java.util.ArrayList list
// Official JVM SUID: 8683452581122892189L (0x7881D21D99C7619D)
var ClassDescArrayList = &ClassDesc{
	Name:             "java.util.ArrayList",
	SerialVersionUID: 0x7881D21D99C7619D,
	Flags:            SC_WRITE_METHOD | SC_SERIALIZABLE,
	Fields: []FieldDesc{
		{Name: "size", Type: TypeInt},
	},
	Super: ClassDescObject,
	CustomWriter: func(w JOSWriter, obj *JavaObject) error {
		elements, _ := obj.Get("elements").([]any)
		w.WriteBlockData([]byte{0x00, 0x00, 0x00, 0x00}) // capacity
		for _, el := range elements {
			if err := w.WriteObject(el); err != nil {
				return err
			}
		}
		w.WriteByte(TC_ENDBLOCKDATA)
		return nil
	},
	CustomReader: func(r JOSReader, obj *JavaObject) error {
		sizeVal, _ := obj.Get("size").(int32)
		if sizeVal < 0 || int(sizeVal) > maxMetamodelCollectionSize {
			return fmt.Errorf("jos metamodel: ArrayList size %d out of bounds [0, %d]", sizeVal, maxMetamodelCollectionSize)
		}
		size := int(sizeVal)

		// Consume the capacity block
		if _, err := r.ReadBlockData(); err != nil {
			return err
		}

		elements := make([]any, 0, size)
		for i := 0; i < size; i++ {
			el, err := r.ReadObject()
			if err != nil {
				return err
			}
			elements = append(elements, el)
		}

		// Consume TC_ENDBLOCKDATA
		b, err := r.ReadByte()
		if err != nil {
			return fmt.Errorf("jos metamodel: ArrayList missing TC_ENDBLOCKDATA: %w", err)
		}
		if b != TC_ENDBLOCKDATA {
			return fmt.Errorf("jos metamodel: ArrayList expected TC_ENDBLOCKDATA (0x78), got 0x%02X", b)
		}

		obj.Set("elements", elements)
		return nil
	},
}

func init() {
	RegisterClassDesc(ClassDescArrayList)
}

// NewArrayList creates a new empty java.util.ArrayList object
func NewArrayList() *JavaObject {
	return NewJavaArrayList(nil)
}

// NewJavaArrayList creates a new initialized java.util.ArrayList object
func NewJavaArrayList(elements []any) *JavaObject {
	obj := NewJavaObject(ClassDescArrayList)
	obj.Set("size", int32(len(elements)))
	obj.Set("elements", elements)
	return obj
}
