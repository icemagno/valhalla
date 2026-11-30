package common

// Strict ErrorResponsePayload codec (T0.4.0.8, TM-020, TM-032): code 0 ("no exception") and codes
// outside the IEEE 1516.1-2010 table are rejected when encoding and when decoding.

import (
	"errors"
	"testing"
)

func TestErrorResponsePayload_RejectsCodesOutsideTable(t *testing.T) {
	for _, code := range []ExceptionCode{ExceptionNone, 111, 999, Exception2025First, 0xFFFF} {
		if _, err := (ErrorResponsePayload{ErrorCode: code, Message: "x"}).MarshalBinary(); !errors.Is(err, ErrInvalidExceptionCode) {
			t.Errorf("MarshalBinary with code %d: error %v, want ErrInvalidExceptionCode", code, err)
		}
		data := []byte{byte(code), byte(code >> 8), 0x06, 0x00, 0x00, 0x00, 'x'}
		var p ErrorResponsePayload
		if err := p.UnmarshalBinary(data); !errors.Is(err, ErrInvalidExceptionCode) {
			t.Errorf("UnmarshalBinary with code %d: error %v, want ErrInvalidExceptionCode", code, err)
		}
	}
	// The first and the last codes of the table stay valid in both directions.
	for _, code := range []ExceptionCode{ExcAlreadyConnected, ExcUnsupportedCallbackModel} {
		data, err := ErrorResponsePayload{ErrorCode: code}.MarshalBinary()
		if err != nil {
			t.Fatalf("MarshalBinary with code %d: %v", code, err)
		}
		var p ErrorResponsePayload
		if err := p.UnmarshalBinary(data); err != nil || p.ErrorCode != code {
			t.Fatalf("UnmarshalBinary with code %d: (%d, %v)", code, p.ErrorCode, err)
		}
	}
}
