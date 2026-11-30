package wire

import (
	"bytes"
	"encoding/binary"
	"fmt"

	"github.com/icemagno/valhalla/pkg/crc/portico/wire/metamodel"
)

// Canonical definitions of the Portico classes, delegated to the metamodel
var (
	ClassDescPorticoMessage          = metamodel.ClassDescPorticoMessage
	ClassDescArrayList               = metamodel.ClassDescArrayList
	ClassDescJoinFederation          = metamodel.ClassDescJoinFederation
	ClassDescCreateFederation        = metamodel.ClassDescCreateFederation
	ClassDescJavaEnum                = metamodel.ClassDescJavaEnum
	ClassDescJResignAction           = metamodel.ClassDescJResignAction
	ClassDescResignFederation        = metamodel.ClassDescResignFederation
	ClassDescSyncPointAchieved       = metamodel.ClassDescSyncPointAchieved
	ClassDescRtiProbe                = metamodel.ClassDescRtiProbe
	ClassDescWelcomePack             = metamodel.ClassDescWelcomePack
	ClassDescExtendedSuccessResponse = metamodel.ClassDescExtendedSuccessResponse
	ClassDescResponseMessage         = metamodel.ClassDescResponseMessage
	ClassDescHashMap                 = metamodel.ClassDescHashMap
	ClassDescInteger                 = metamodel.ClassDescInteger
	ClassDescLong                    = metamodel.ClassDescLong
	ClassDescBoolean                 = metamodel.ClassDescBoolean
	ClassDescNumber                  = metamodel.ClassDescNumber
	ClassDescObject                  = metamodel.ClassDescObject
)

// LookupKnownClassDesc looks up metadata in the global metamodel catalog
func LookupKnownClassDesc(name string) (*ClassDesc, bool) {
	return metamodel.LookupClassDesc(name)
}

// Compatible constructor functions
var (
	EmptyArrayList             = metamodel.NewArrayList
	NewJoinFederationObject    = metamodel.NewJoinFederation
	NewCreateFederationObject  = metamodel.NewCreateFederation
	NewResignFederationObject  = metamodel.NewResignFederation
	NewRegisterSyncPointObject = metamodel.NewRegisterSyncPoint
	NewSyncPointAchievedObject = metamodel.NewSyncPointAchieved
	NewRtiProbeObject          = metamodel.NewRtiProbe
)

// WelcomePackInfo gathers the essential information returned by Portico after the join
type WelcomePackInfo struct {
	FederationHandle int32
	FederateHandle   int32
	FederationName   string
	FederateName     string
	FederateType     string
}

func extractWelcomePackFromObject(obj *JavaObject) *JavaObject {
	if obj == nil || obj.Class == nil {
		return nil
	}
	if obj.Class.Name == metamodel.ClassDescWelcomePack.Name {
		return obj
	}
	if obj.Class.Name == metamodel.ClassDescExtendedSuccessResponse.Name {
		if resultsObj, ok := obj.Get("results").(*JavaObject); ok && resultsObj != nil {
			switch entries := resultsObj.Get("entries").(type) {
			case map[string]any:
				if wp, ok := entries["result"].(*JavaObject); ok {
					return wp
				}
			case map[any]any:
				if wp, ok := entries["result"].(*JavaObject); ok {
					return wp
				}
			}
		}
		if res, ok := obj.Get("result").(*JavaObject); ok && res != nil {
			return res
		}
	}
	return nil
}

// ParseWelcomePack decodes the Portico WelcomePack (Externalizable) canonically with the JOSDecoder
func ParseWelcomePack(payload []byte) (*WelcomePackInfo, error) {
	// Primary canonical path: full JOS stream (0xAC 0xED) decoded via JOSDecoder
	if len(payload) >= 2 && payload[0] == 0xAC && payload[1] == 0xED {
		decoded, err := DeserializePorticoControlMessage(payload)
		if err != nil {
			return nil, fmt.Errorf("jos wire: failed to decode the WelcomePack with the JOSDecoder: %w", err)
		}
		wpObj := extractWelcomePackFromObject(decoded)
		if wpObj == nil || wpObj.Class == nil || wpObj.Class.Name != metamodel.ClassDescWelcomePack.Name {
			return nil, fmt.Errorf("jos wire: payload does not contain a Portico WelcomePack")
		}
		fedHandle, _ := wpObj.Get("federationHandle").(int32)
		federateHandle, _ := wpObj.Get("federateHandle").(int32)
		fedName, _ := wpObj.Get("federationName").(string)
		federateName, _ := wpObj.Get("federateName").(string)
		federateType, _ := wpObj.Get("federateType").(string)
		return &WelcomePackInfo{
			FederationHandle: fedHandle,
			FederateHandle:   federateHandle,
			FederationName:   fedName,
			FederateName:     federateName,
			FederateType:     federateType,
		}, nil
	}

	// Legacy raw WelcomePack fragment without JOS stream header (parse block data via JOSDecoder)
	idx := bytes.Index(payload, []byte("WelcomePack"))
	if idx == -1 {
		return nil, fmt.Errorf("jos wire: payload does not contain a Portico WelcomePack")
	}
	blockStart := idx + len("WelcomePack") + 8 + 1 + 2 + 1 + 1
	if blockStart >= len(payload) {
		return nil, fmt.Errorf("jos wire: payload truncated before the WelcomePack data")
	}
	dec := NewJOSDecoder(payload[blockStart:])
	data, err := dec.ReadBlockData()
	if err != nil {
		// Fall back to direct slice if fragment has shorter data than declared block length
		if blockStart+2 > len(payload) {
			return nil, fmt.Errorf("jos wire: truncated data block: %w", err)
		}
		data = payload[blockStart+2:]
	}
	if len(data) < 8 {
		return nil, fmt.Errorf("jos wire: data block too short for the handles")
	}
	info := &WelcomePackInfo{
		FederationHandle: int32(binary.BigEndian.Uint32(data[0:4])),
		FederateHandle:   int32(binary.BigEndian.Uint32(data[4:8])),
	}
	offset := 8
	readUTF := func() (string, error) {
		if offset+2 > len(data) {
			return "", fmt.Errorf("not enough data for the UTF length")
		}
		sLen := int(binary.BigEndian.Uint16(data[offset : offset+2]))
		offset += 2
		if offset+sLen > len(data) {
			return "", fmt.Errorf("not enough data for the UTF string")
		}
		str := string(data[offset : offset+sLen])
		offset += sLen
		return str, nil
	}
	if info.FederationName, err = readUTF(); err != nil {
		return nil, fmt.Errorf("failed to read federationName: %w", err)
	}
	if info.FederateName, err = readUTF(); err != nil {
		return nil, fmt.Errorf("failed to read federateName: %w", err)
	}
	if info.FederateType, err = readUTF(); err != nil {
		return nil, fmt.Errorf("failed to read federateType: %w", err)
	}
	return info, nil
}

// SerializePorticoControlMessage serializes any Portico control object, inserting the 1-byte block prefix
// with false (ManualMarshal = false) required by MessageHelpers.inflate2
func SerializePorticoControlMessage(msg *JavaObject) ([]byte, error) {
	enc := NewJOSEncoder()
	enc.WriteStreamHeader()

	// Insert the false block required by the Portico MessageHelpers.deflate2:
	enc.WriteBlockData([]byte{0x00})

	// Serialize the generic object
	if err := enc.WriteObject(msg); err != nil {
		return nil, err
	}

	return enc.Bytes(), nil
}
