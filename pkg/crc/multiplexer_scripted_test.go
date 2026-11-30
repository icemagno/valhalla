package crc

// Grace path of the segmented VAL4 preamble, driven by a scripted connection so that the result does
// not depend on timers (TM-039). The timing-based tests in multiplexer_test.go stay as they are.

import (
	"errors"
	"io"
	"net"
	"os"
	"testing"
	"time"
)

// scriptedRead is the result of one Read call: data, or an error.
type scriptedRead struct {
	data []byte
	err  error
}

// scriptedConn returns the scripted reads in order; after the script ends, every Read returns io.EOF.
type scriptedConn struct {
	net.Conn
	reads []scriptedRead
}

func (c *scriptedConn) Read(b []byte) (int, error) {
	if len(c.reads) == 0 {
		return 0, io.EOF
	}
	r := c.reads[0]
	c.reads = c.reads[1:]
	if r.err != nil {
		return 0, r.err
	}
	return copy(b, r.data), nil
}

func (c *scriptedConn) SetReadDeadline(time.Time) error { return nil }

// The first wait ends by timeout with "VAL" buffered; the "4" arrives during the grace period.
func TestMultiplexer_SegmentedPreamble_GracePathCompletes(t *testing.T) {
	conn := &scriptedConn{reads: []scriptedRead{
		{data: []byte("VAL")},
		{err: os.ErrDeadlineExceeded},
		{data: []byte("4")},
		{data: []byte("PayloadData")},
	}}
	proto, wrapped, err := DetectProtocol(conn, time.Millisecond)
	if err != nil || proto != ProtocolNative {
		t.Fatalf("DetectProtocol = %s, %v; want ProtocolNative without error", proto, err)
	}
	buf := make([]byte, 32)
	n, err := wrapped.Read(buf)
	if err != nil || string(buf[:n]) != "PayloadData" {
		t.Fatalf("data after the preamble: %q, %v; want \"PayloadData\" (the preamble must be discarded)", buf[:n], err)
	}
}

// The first wait ends by timeout with "VAL" buffered, and the grace period also ends without the "4".
func TestMultiplexer_SegmentedPreamble_GracePathIncomplete(t *testing.T) {
	conn := &scriptedConn{reads: []scriptedRead{
		{data: []byte("VAL")},
		{err: os.ErrDeadlineExceeded},
		{err: os.ErrDeadlineExceeded},
	}}
	proto, _, err := DetectProtocol(conn, time.Millisecond)
	if proto != ProtocolUnknown || !errors.Is(err, ErrIncompletePreamble) {
		t.Fatalf("DetectProtocol = %s, %v; want ProtocolUnknown with ErrIncompletePreamble", proto, err)
	}
}
