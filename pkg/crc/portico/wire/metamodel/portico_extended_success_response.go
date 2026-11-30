package metamodel

// ClassDescExtendedSuccessResponse represents the Portico extended response with a map of results
// Official SUID: 98121116105109L
var ClassDescExtendedSuccessResponse = &ClassDesc{
	Name:             "org.portico2.common.messaging.ExtendedSuccessResponse",
	SerialVersionUID: 98121116105109,
	Flags:            SC_EXTERNALIZABLE | SC_BLOCK_DATA,
	Fields:           nil,
	Super:            ClassDescResponseMessage,
	CustomWriter: func(w JOSWriter, obj *JavaObject) error {
		// ExtendedSuccessResponse.writeExternal writes the results HashMap
		resultsObj := obj.Get("results")
		if resultsObj == nil {
			resultsObj = NewJavaHashMap(nil)
		}
		if err := w.WriteObject(resultsObj); err != nil {
			return err
		}
		w.WriteByte(TC_ENDBLOCKDATA)
		return nil
	},
	CustomReader: func(r JOSReader, obj *JavaObject) error {
		results, err := r.ReadObject()
		if err != nil {
			return err
		}
		obj.Set("results", results)
		_, _ = r.ReadByte() // Consume the TC_ENDBLOCKDATA of the Externalizable
		return nil
	},
}

func init() {
	RegisterClassDesc(ClassDescExtendedSuccessResponse)
}

// NewExtendedSuccessResponse creates an extended response holding the given result
func NewExtendedSuccessResponse(result any) *JavaObject {
	entries := make(map[string]any)
	if result != nil {
		entries["result"] = result
	}
	hashMap := NewJavaHashMap(entries)

	obj := NewJavaObject(ClassDescExtendedSuccessResponse)
	obj.Set("isError", false)
	obj.Set("results", hashMap)
	return obj
}
