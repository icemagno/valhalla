package common

// Encoding of the VAL4 ErrorResponsePayload with the exception code of the standard (T0.4.0.2, TM-020).

import (
	"bytes"
	"encoding/binary"
	"errors"
	"testing"
)

// Fixed byte vector: any change in the layout [ErrorCode:2 LE, Offset0:4 LE] + Heap [Message] breaks
// this test.
func TestErrorResponsePayload_GoldenVector(t *testing.T) {
	p := ErrorResponsePayload{ErrorCode: ExcRTIinternalError, Message: "boom"}
	want := []byte{
		0x5B, 0x00, // ErrorCode = 91 (RTIinternalError)
		0x06, 0x00, 0x00, 0x00, // Offset0 = 6
		'b', 'o', 'o', 'm',
	}
	got, err := p.MarshalBinary()
	if err != nil {
		t.Fatalf("MarshalBinary: %v", err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("bytes = % X, want % X", got, want)
	}
	var back ErrorResponsePayload
	if err := back.UnmarshalBinary(want); err != nil {
		t.Fatalf("UnmarshalBinary: %v", err)
	}
	if back != p {
		t.Fatalf("decoded %+v, want %+v", back, p)
	}

	empty, err := ErrorResponsePayload{ErrorCode: ExcAlreadyConnected}.MarshalBinary()
	if err != nil {
		t.Fatalf("MarshalBinary without message: %v", err)
	}
	if wantEmpty := []byte{0x01, 0x00, 0x06, 0x00, 0x00, 0x00}; !bytes.Equal(empty, wantEmpty) {
		t.Fatalf("bytes without message = % X, want % X", empty, wantEmpty)
	}
}

// Codes pinned in the VAL4 protocol. The names are literal strings, not the generated constants: if
// the table order changes by accident (new exception, renamed one, different sorting), this test
// breaks, besides the -check mode of the generator. Changing a number here changes the protocol.
func TestExceptionCodes_PinnedOnWire(t *testing.T) {
	pinned := []struct {
		name string
		code uint16
	}{
		{"AlreadyConnected", 1}, // first
		{"FederateNotExecutionMember", 36},
		{"InvalidRegion", 67},
		{"NotConnected", 81},
		{"ObjectInstanceNotKnown", 88},
		{"RTIexception", 90},
		{"RTIinternalError", 91},
		{"RegionDoesNotContainSpecifiedDimension", 92},
		{"UnsupportedCallbackModel", 110}, // last
	}
	if n := len(Exceptions2010()); n != 110 {
		t.Fatalf("table with %d codes, want 110 (the last pinned code is no longer the last)", n)
	}
	for _, p := range pinned {
		c, ok := ExceptionCodeByName(p.name)
		if !ok {
			t.Errorf("%s missing from the table", p.name)
			continue
		}
		if uint16(c) != p.code {
			t.Errorf("%s = %d, pinned in the protocol as %d", p.name, c, p.code)
		}
		if got := ExceptionCode(p.code).Name(); got != p.name {
			t.Errorf("code %d = %q, pinned in the protocol as %q", p.code, got, p.name)
		}
		data, err := ErrorResponsePayload{ErrorCode: c, Message: p.name}.MarshalBinary()
		if err != nil {
			t.Fatalf("MarshalBinary(%s): %v", p.name, err)
		}
		if wire := binary.LittleEndian.Uint16(data[0:2]); wire != p.code {
			t.Errorf("%s on the wire = %d, pinned as %d", p.name, wire, p.code)
		}
		var back ErrorResponsePayload
		if err := back.UnmarshalBinary(data); err != nil {
			t.Fatalf("UnmarshalBinary(%s): %v", p.name, err)
		}
		if back.ErrorCode.Name() != p.name {
			t.Errorf("%s decoded as %q", p.name, back.ErrorCode.Name())
		}
	}
}

// A malformed error payload is rejected with a typed error, never half decoded.
func TestErrorResponsePayload_RejectsMalformed(t *testing.T) {
	cases := []struct {
		name string
		data []byte
		want error
	}{
		{"empty", nil, ErrSSZBufferTooShort},
		{"5 bytes", []byte{0x5B, 0x00, 0x06, 0x00, 0x00}, ErrSSZBufferTooShort},
		{"offset 5 inside the header", []byte{0x5B, 0x00, 0x05, 0x00, 0x00, 0x00, 'x'}, ErrSSZInvalidOffset},
		{"offset 7 past the end", []byte{0x5B, 0x00, 0x07, 0x00, 0x00, 0x00}, ErrSSZInvalidOffset},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var p ErrorResponsePayload
			if err := p.UnmarshalBinary(c.data); !errors.Is(err, c.want) {
				t.Fatalf("error %v, want %v", err, c.want)
			}
		})
	}
}
