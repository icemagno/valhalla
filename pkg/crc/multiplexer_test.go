package crc

import (
	"net"
	"testing"
	"time"
)

func TestMultiplexer_DetectNativeVAL4(t *testing.T) {
	server, client := net.Pipe()
	defer server.Close()
	defer client.Close()

	go func() {
		_, _ = client.Write([]byte("VAL4ExtraData"))
	}()

	proto, wrapped, err := DetectProtocol(server, 100*time.Millisecond)
	if err != nil {
		t.Fatalf("protocol detection error: %v", err)
	}

	if proto != ProtocolNative {
		t.Errorf("expected ProtocolNative, got %s", proto)
	}

	// Check that the 4 VAL4 bytes were discarded and "ExtraData" remains
	buf := make([]byte, 9)
	n, err := wrapped.Read(buf)
	if err != nil {
		t.Fatalf("error reading the remaining data: %v", err)
	}
	if string(buf[:n]) != "ExtraData" {
		t.Errorf("expected 'ExtraData', got '%s'", string(buf[:n]))
	}
}

func TestMultiplexer_DetectPorticoPassive(t *testing.T) {
	server, client := net.Pipe()
	defer server.Close()
	defer client.Close()

	// The client writes NOTHING (passive behavior of Portico/Thor)
	proto, _, err := DetectProtocol(server, 50*time.Millisecond)
	if err != nil {
		t.Fatalf("protocol detection error: %v", err)
	}

	if proto != ProtocolPortico {
		t.Errorf("expected ProtocolPortico, got %s", proto)
	}
}

func TestMultiplexer_AlienProtocolRejected(t *testing.T) {
	alienPayloads := [][]byte{
		[]byte("HTTP/1.1 200 OK\r\n"),
		[]byte("POST /api/v1 HTTP/1.1\r\n"),
		[]byte("SSH-2.0-OpenSSH_8.2\r\n"),
		{0xDE, 0xAD, 0xBE, 0xEF},
		{0x00, 0x00, 0x00, 0x01},
	}

	for _, payload := range alienPayloads {
		server, client := net.Pipe()

		go func(p []byte) {
			_, _ = client.Write(p)
			_ = client.Close()
		}(payload)

		proto, _, err := DetectProtocol(server, 20*time.Millisecond)
		_ = server.Close()

		if err == nil {
			t.Errorf("expected an error detecting the foreign payload %q, but got nil (proto=%s)", string(payload), proto)
		}
		if proto != ProtocolUnknown {
			t.Errorf("expected ProtocolUnknown for the foreign payload %q, got %s", string(payload), proto)
		}
	}
}

func TestMultiplexer_PartialNativePreamble_NotClassifiedAsPortico(t *testing.T) {
	// The client sends "VAL" (3 bytes of the native preamble) and stops/pauses
	server, client := net.Pipe()
	defer server.Close()
	defer client.Close()

	go func() {
		_, _ = client.Write([]byte{'V', 'A', 'L'})
		// It does not send the '4' immediately
		time.Sleep(50 * time.Millisecond)
		_ = client.Close()
	}()

	proto, _, err := DetectProtocol(server, 10*time.Millisecond)
	if proto == ProtocolPortico {
		t.Fatalf("VULNERABILITY: partial native preamble ('VAL') was wrongly classified as ProtocolPortico!")
	}
	if err == nil {
		t.Fatalf("expected an incomplete preamble error, got success with proto=%s", proto)
	}
}

func TestMultiplexer_SegmentedNativePreamble_Success(t *testing.T) {
	// High-latency native client sending the preamble fragmented byte by byte
	server, client := net.Pipe()
	defer server.Close()
	defer client.Close()

	go func() {
		for _, b := range []byte{'V', 'A', 'L', '4'} {
			_, _ = client.Write([]byte{b})
			time.Sleep(5 * time.Millisecond)
		}
		_, _ = client.Write([]byte("PayloadData"))
	}()

	proto, wrapped, err := DetectProtocol(server, 15*time.Millisecond)
	if err != nil {
		t.Fatalf("failed to detect the fragmented native preamble: %v", err)
	}
	if proto != ProtocolNative {
		t.Fatalf("expected ProtocolNative for the fragmented preamble 'VAL4', got %s", proto)
	}

	buf := make([]byte, 11)
	n, err := wrapped.Read(buf)
	if err != nil {
		t.Fatalf("error reading the data after the fragmented preamble: %v", err)
	}
	if string(buf[:n]) != "PayloadData" {
		t.Errorf("expected 'PayloadData', got '%s'", string(buf[:n]))
	}
}
