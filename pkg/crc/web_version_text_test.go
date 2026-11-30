package crc

// Texts about the implemented standard that the Web gateway sends out (T0.4.0.10.7, TM-054). The gateway is
// not part of the standard (R7), so it states the standard of the CRC and calls itself non-standard.

import (
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"testing"
	"time"

	"github.com/icemagno/valhalla/pkg/common"
)

// /api/v1/status reports the standard of the current phase, HLA Evolved.
func TestWebGateway_StatusReportsHLAEvolved(t *testing.T) {
	srv := newVAL4TestServer(t)
	resp, err := http.Get(fmt.Sprintf("http://%s/api/v1/status", srv.WebAddr().String()))
	if err != nil {
		t.Fatalf("GET /api/v1/status: %v", err)
	}
	defer resp.Body.Close()
	var status map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&status); err != nil {
		t.Fatalf("decode /api/v1/status: %v", err)
	}
	if got, want := status["standard"], "IEEE 1516-2010 (HLA Evolved)"; got != want {
		t.Fatalf("standard = %v, want %q", got, want)
	}
	if status["standard"] != common.StandardVersion {
		t.Fatalf("standard = %v, want common.StandardVersion %q", status["standard"], common.StandardVersion)
	}
}

// The connect of the Web gateway answers a neutral text, without naming a profile of the standard.
func TestWebGateway_ConnectAnswersNonStandardGateway(t *testing.T) {
	serverSide, clientSide := net.Pipe()
	defer clientSide.Close()
	sess := NewWebSession(serverSide)
	defer sess.Close()
	var fed *FederationExecution
	var id int32
	ctx := &webContext{session: sess, currentFed: &fed, federateID: &id, reqID: 7}

	done := make(chan bool, 1)
	go func() { done <- ctx.handleFederationManagement("connect", nil) }()

	_ = clientSide.SetReadDeadline(time.Now().Add(5 * time.Second))
	header := make([]byte, 2)
	if _, err := io.ReadFull(clientSide, header); err != nil {
		t.Fatalf("frame header: %v", err)
	}
	if header[0] != 0x81 || header[1] >= 126 {
		t.Fatalf("unexpected frame header %x (a short text frame was expected)", header)
	}
	payload := make([]byte, header[1])
	if _, err := io.ReadFull(clientSide, payload); err != nil {
		t.Fatalf("frame payload: %v", err)
	}
	if !<-done {
		t.Fatal("connect was not handled")
	}
	var msg struct {
		Status string            `json:"status"`
		Result map[string]string `json:"result"`
	}
	if err := json.Unmarshal(payload, &msg); err != nil {
		t.Fatalf("decode %q: %v", payload, err)
	}
	if msg.Status != "OK" {
		t.Fatalf("status = %q, want OK", msg.Status)
	}
	if got, want := msg.Result["version"], "Valhalla Web gateway (non-standard)"; got != want {
		t.Fatalf("version = %q, want %q", got, want)
	}
}
