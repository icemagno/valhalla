package crc

// sendNativeException: resposta de erro do VAL4 com o código de exceção da norma (T0.4.0.2, TM-020).

import (
	"errors"
	"io"
	"net"
	"testing"
	"time"

	"github.com/icemagno/valhalla/pkg/common"
)

func TestSendNativeException_WritesErrorWithExceptionCode(t *testing.T) {
	c1, c2 := net.Pipe()
	defer c1.Close()
	defer c2.Close()
	sess := NewNativeSession(c1)

	type frame struct {
		hdr     NativeHeader
		payload []byte
		err     error
	}
	got := make(chan frame, 1)
	go func() {
		_ = c2.SetReadDeadline(time.Now().Add(5 * time.Second))
		hdr, err := common.ReadNativeHeader(c2)
		if err != nil {
			got <- frame{err: err}
			return
		}
		payload := make([]byte, hdr.PayloadLen)
		_, err = io.ReadFull(c2, payload)
		got <- frame{hdr: hdr, payload: payload, err: err}
	}()

	if err := sendNativeException(sess, 4242, common.ExcObjectInstanceNotKnown, errors.New("objeto 7 desconhecido")); err != nil {
		t.Fatalf("sendNativeException: %v", err)
	}
	f := <-got
	if f.err != nil {
		t.Fatalf("leitura da resposta: %v", f.err)
	}
	if f.hdr.MsgType != NativeMsgError || f.hdr.ReqID != 4242 || f.hdr.Flags != 0x01 {
		t.Fatalf("cabeçalho: tipo %d, ReqID %d, flags 0x%02X; esperado tipo %d, ReqID 4242, flags 0x01",
			f.hdr.MsgType, f.hdr.ReqID, f.hdr.Flags, NativeMsgError)
	}
	var resp common.ErrorResponsePayload
	if err := resp.UnmarshalBinary(f.payload); err != nil {
		t.Fatalf("payload: %v", err)
	}
	if resp.ErrorCode != common.ExcObjectInstanceNotKnown || resp.ErrorCode.Name() != "ObjectInstanceNotKnown" {
		t.Fatalf("código %d (%q), esperado ObjectInstanceNotKnown", resp.ErrorCode, resp.ErrorCode.Name())
	}
	if resp.Message != "objeto 7 desconhecido" {
		t.Fatalf("mensagem %q", resp.Message)
	}
}

func TestSendNativeException_ClosedSessionReturnsError(t *testing.T) {
	c1, c2 := net.Pipe()
	defer c2.Close()
	sess := NewNativeSession(c1)
	sess.Close()
	if err := sendNativeException(sess, 1, common.ExcRTIinternalError, errors.New("x")); err == nil {
		t.Fatal("envio em sessão fechada deveria falhar")
	}
}
