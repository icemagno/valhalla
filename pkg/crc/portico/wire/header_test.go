package wire

import (
	"testing"
)

func TestHeader_Roundtrip(t *testing.T) {
	orig := Header{
		Flags:         FlagManualMarshal | FlagValhallaExtended,
		PayloadLength: 1024,
		FederationID:  7,
		CallType:      CallTypeControlRequest,
		MessageType:   MsgCreateFederation,
		RequestId:     42,
		SourceHandle:  100,
		TargetHandle:  200,
	}

	data, err := orig.MarshalBinary()
	if err != nil {
		t.Fatalf("failed to serialize the header: %v", err)
	}

	if len(data) != HeaderLength {
		t.Fatalf("wrong size: expected %d, got %d", HeaderLength, len(data))
	}

	// Check byte by byte
	// Byte 0: Flags (0x08 | 0x80 = 0x88)
	if data[0] != 0x88 {
		t.Errorf("wrong Flags byte: expected 0x88, got 0x%02X", data[0])
	}

	// Bytes 1-3: PayloadLength 1024 (0x00, 0x04, 0x00)
	if data[1] != 0 || data[2] != 4 || data[3] != 0 {
		t.Errorf("wrong PayloadLength bytes: %02X %02X %02X", data[1], data[2], data[3])
	}

	// Byte 4: FederationID (7 << 4 = 0x70) | CallType (2 = 0x02) = 0x72
	if data[4] != 0x72 {
		t.Errorf("wrong byte 4 nibbles: expected 0x72, got 0x%02X", data[4])
	}

	// Byte 5: MsgCreateFederation (3)
	if data[5] != 3 {
		t.Errorf("wrong byte 5 MessageType: expected 3, got %d", data[5])
	}

	var parsed Header
	if err := parsed.UnmarshalBinary(data); err != nil {
		t.Fatalf("failed to decode the header: %v", err)
	}

	if parsed != orig {
		t.Errorf("decoded header differs from the original:\nOriginal: %+v\nDecoded:  %+v", orig, parsed)
	}
}

func TestHeader_Bitfield_Nibbles(t *testing.T) {
	// Test the limits of FederationID (0..15) and CallType (0..4)
	for fedID := uint8(0); fedID <= 15; fedID++ {
		for cType := CallType(0); cType <= 4; cType++ {
			h := Header{
				FederationID: fedID,
				CallType:     cType,
				MessageType:  MsgRtiProbe,
			}
			buf, err := h.MarshalBinary()
			if err != nil {
				t.Fatalf("failed to serialize: %v", err)
			}

			var parsed Header
			if err := parsed.UnmarshalBinary(buf); err != nil {
				t.Fatalf("failed to deserialize: %v", err)
			}

			if parsed.FederationID != fedID {
				t.Errorf("corrupted FederationID: expected %d, got %d", fedID, parsed.FederationID)
			}
			if parsed.CallType != cType {
				t.Errorf("corrupted CallType: expected %d, got %d", cType, parsed.CallType)
			}
		}
	}
}

func TestHeader_PayloadLength_Limits(t *testing.T) {
	h := Header{
		PayloadLength: 0x00FFFFFF, // Maximum supported by 24 bits
		MessageType:   MsgUpdateAttributes,
	}

	buf, err := h.MarshalBinary()
	if err != nil {
		t.Fatalf("failed to serialize the 24-bit maximum: %v", err)
	}

	var parsed Header
	if err := parsed.UnmarshalBinary(buf); err != nil {
		t.Fatalf("failed to decode: %v", err)
	}
	if parsed.PayloadLength != 0x00FFFFFF {
		t.Errorf("expected %d, got %d", 0x00FFFFFF, parsed.PayloadLength)
	}

	// Test overflow (> 24 bits)
	hOver := Header{
		PayloadLength: 0x01000000, // 16 MB + 1 byte
	}
	err = hOver.MarshalTo(buf)
	if err != ErrPayloadTooLarge {
		t.Errorf("expected ErrPayloadTooLarge, got %v", err)
	}
}

func TestHeader_BufferTooShort(t *testing.T) {
	buf := make([]byte, 11) // shorter than 12 bytes
	var h Header
	if err := h.UnmarshalBinary(buf); err != ErrBufferTooShort {
		t.Errorf("expected ErrBufferTooShort, got %v", err)
	}

	if err := h.MarshalTo(buf); err != ErrBufferTooShort {
		t.Errorf("expected ErrBufferTooShort, got %v", err)
	}
}

func BenchmarkHeader_MarshalTo(b *testing.B) {
	h := NewDataMessage(MsgUpdateAttributes, 1, 100, 200, 512)
	buf := make([]byte, HeaderLength)

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		if err := h.MarshalTo(buf); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkHeader_UnmarshalBinary(b *testing.B) {
	h := NewDataMessage(MsgUpdateAttributes, 1, 100, 200, 512)
	buf, _ := h.MarshalBinary()

	var parsed Header
	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		if err := parsed.UnmarshalBinary(buf); err != nil {
			b.Fatal(err)
		}
	}
}
