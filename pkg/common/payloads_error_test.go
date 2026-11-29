package common

// Codificação do ErrorResponsePayload do VAL4 com o código de exceção da norma (T0.4.0.2, TM-020).

import (
	"bytes"
	"encoding/binary"
	"errors"
	"testing"
)

// Vetor de bytes fixo: qualquer mudança no layout [ErrorCode:2 LE, Offset0:4 LE] + Heap [Message]
// quebra este teste.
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
		t.Fatalf("bytes = % X, esperado % X", got, want)
	}
	var back ErrorResponsePayload
	if err := back.UnmarshalBinary(want); err != nil {
		t.Fatalf("UnmarshalBinary: %v", err)
	}
	if back != p {
		t.Fatalf("decodificado %+v, esperado %+v", back, p)
	}

	empty, err := ErrorResponsePayload{ErrorCode: ExcAlreadyConnected}.MarshalBinary()
	if err != nil {
		t.Fatalf("MarshalBinary sem mensagem: %v", err)
	}
	if wantEmpty := []byte{0x01, 0x00, 0x06, 0x00, 0x00, 0x00}; !bytes.Equal(empty, wantEmpty) {
		t.Fatalf("bytes sem mensagem = % X, esperado % X", empty, wantEmpty)
	}
}

// Códigos fixados no protocolo VAL4. Os nomes são textos literais, não as constantes geradas: se a
// ordem da tabela mudar por acidente (nova exceção, nome trocado, ordenação diferente), este teste
// quebra, além do modo -check do gerador. Mudar um número aqui é mudar o protocolo.
func TestExceptionCodes_PinnedOnWire(t *testing.T) {
	pinned := []struct {
		name string
		code uint16
	}{
		{"AlreadyConnected", 1}, // primeiro
		{"FederateNotExecutionMember", 36},
		{"InvalidRegion", 67},
		{"NotConnected", 81},
		{"ObjectInstanceNotKnown", 88},
		{"RTIexception", 90},
		{"RTIinternalError", 91},
		{"RegionDoesNotContainSpecifiedDimension", 92},
		{"UnsupportedCallbackModel", 110}, // último
	}
	if n := len(Exceptions2010()); n != 110 {
		t.Fatalf("tabela com %d códigos, esperado 110 (o último fixado deixou de ser o último)", n)
	}
	for _, p := range pinned {
		c, ok := ExceptionCodeByName(p.name)
		if !ok {
			t.Errorf("%s ausente da tabela", p.name)
			continue
		}
		if uint16(c) != p.code {
			t.Errorf("%s = %d, fixado no protocolo como %d", p.name, c, p.code)
		}
		if got := ExceptionCode(p.code).Name(); got != p.name {
			t.Errorf("código %d = %q, fixado no protocolo como %q", p.code, got, p.name)
		}
		data, err := ErrorResponsePayload{ErrorCode: c, Message: p.name}.MarshalBinary()
		if err != nil {
			t.Fatalf("MarshalBinary(%s): %v", p.name, err)
		}
		if wire := binary.LittleEndian.Uint16(data[0:2]); wire != p.code {
			t.Errorf("%s no fio = %d, fixado como %d", p.name, wire, p.code)
		}
		var back ErrorResponsePayload
		if err := back.UnmarshalBinary(data); err != nil {
			t.Fatalf("UnmarshalBinary(%s): %v", p.name, err)
		}
		if back.ErrorCode.Name() != p.name {
			t.Errorf("%s decodificado como %q", p.name, back.ErrorCode.Name())
		}
	}
}

// Payload de erro malformado é rejeitado com erro tipado, nunca decodificado pela metade.
func TestErrorResponsePayload_RejectsMalformed(t *testing.T) {
	cases := []struct {
		name string
		data []byte
		want error
	}{
		{"vazio", nil, ErrSSZBufferTooShort},
		{"5 bytes", []byte{0x5B, 0x00, 0x06, 0x00, 0x00}, ErrSSZBufferTooShort},
		{"offset 5 dentro do cabeçalho", []byte{0x5B, 0x00, 0x05, 0x00, 0x00, 0x00, 'x'}, ErrSSZInvalidOffset},
		{"offset 7 além do fim", []byte{0x5B, 0x00, 0x07, 0x00, 0x00, 0x00}, ErrSSZInvalidOffset},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var p ErrorResponsePayload
			if err := p.UnmarshalBinary(c.data); !errors.Is(err, c.want) {
				t.Fatalf("erro %v, esperado %v", err, c.want)
			}
		})
	}
}
