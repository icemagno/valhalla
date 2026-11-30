package transport

import (
	"bufio"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"sync"
	"time"

	"github.com/icemagno/valhalla/pkg/crc/portico/wire"
)

// Synchronization and framing codes of the Portico TCP transport
const (
	MagicWelcome   int32 = 0xbeef // 48879 - welcome sent by the Portico server
	MagicReady     int32 = 0xfeed // 65261 - two-way ready signal
	MagicTCPBundle int32 = 0xcafe // 52094 - packet/bundle framing marker
)

var (
	ErrInvalidWelcomeMagic = errors.New("portico transport: invalid welcome magic (want 0xBEEF)")
	ErrInvalidReadyCode    = errors.New("portico transport: invalid ready code (want 0xFEED)")
	ErrInvalidBundleMagic  = errors.New("portico transport: invalid bundle marker (want 0xCAFE)")
	ErrNotConnected        = errors.New("portico transport: client not connected")
	ErrBundleTooLarge      = errors.New("portico transport: bundle exceeds the maximum supported size (16 MB)")
)

// TCPClient manages the physical TCP control and data connection with the Portico executive (LRC/RTI).
// It supports full-duplex operation with independent send and receive locks.
type TCPClient struct {
	endpoint   string
	conn       net.Conn
	reader     *bufio.Reader
	writer     *bufio.Writer
	welcomeMsg string

	stateMu   sync.RWMutex
	connected bool

	sendMu sync.Mutex
	recvMu sync.Mutex
}

// NewTCPClient creates a new client for the given endpoint (e.g. "192.168.1.226:52295")
func NewTCPClient(endpoint string) *TCPClient {
	return &TCPClient{
		endpoint: endpoint,
	}
}

// Connect opens the TCP socket and runs the 0xBEEF / 0xFEED handshake right away
func (c *TCPClient) Connect(timeout time.Duration) error {
	c.stateMu.Lock()
	defer c.stateMu.Unlock()

	if c.connected {
		return nil
	}

	conn, err := net.DialTimeout("tcp", c.endpoint, timeout)
	if err != nil {
		return fmt.Errorf("failed to connect to the Portico endpoint %s: %w", c.endpoint, err)
	}

	c.conn = conn
	c.reader = bufio.NewReader(conn)
	c.writer = bufio.NewWriter(conn)

	if timeout > 0 {
		if err := conn.SetDeadline(time.Now().Add(timeout)); err != nil {
			_ = c.conn.Close()
			c.conn = nil
			c.reader = nil
			c.writer = nil
			return fmt.Errorf("failed to set the handshake deadline: %w", err)
		}
	}

	// Runs the handshake negotiation required by the Portico TcpClientProxy.java
	if err := c.performHandshake(); err != nil {
		_ = c.conn.Close()
		c.conn = nil
		c.reader = nil
		c.writer = nil
		return err
	}

	if timeout > 0 {
		_ = conn.SetDeadline(time.Time{})
	}

	c.connected = true
	return nil
}

// performHandshake implements the strict binary logic of the Portico TcpClientProxy.java
func (c *TCPClient) performHandshake() error {
	// 1. Read the welcome magic (int32 = 0xBEEF)
	var magic int32
	if err := binary.Read(c.reader, binary.BigEndian, &magic); err != nil {
		return fmt.Errorf("error reading the welcome magic: %w", err)
	}
	if magic != MagicWelcome {
		return fmt.Errorf("%w: got 0x%X", ErrInvalidWelcomeMagic, magic)
	}

	// 2. Read the length of the welcome string (int32)
	var strLen int32
	if err := binary.Read(c.reader, binary.BigEndian, &strLen); err != nil {
		return fmt.Errorf("error reading the length of the welcome message: %w", err)
	}
	if strLen < 0 || strLen > 65536 {
		return fmt.Errorf("invalid welcome message length: %d bytes", strLen)
	}

	// 3. Read the text of the welcome message
	msgBuf := make([]byte, strLen)
	if _, err := io.ReadFull(c.reader, msgBuf); err != nil {
		return fmt.Errorf("error reading the text of the welcome message: %w", err)
	}
	c.welcomeMsg = string(msgBuf)

	// 4. Read the ready code of the server (int32 = 0xFEED)
	var srvReady int32
	if err := binary.Read(c.reader, binary.BigEndian, &srvReady); err != nil {
		return fmt.Errorf("error reading the ready code of the server: %w", err)
	}
	if srvReady != MagicReady {
		return fmt.Errorf("%w: got 0x%X", ErrInvalidReadyCode, srvReady)
	}

	// 5. Answer with the client confirmation (int32 = 0xFEED)
	if err := binary.Write(c.writer, binary.BigEndian, MagicReady); err != nil {
		return fmt.Errorf("error sending the 0xFEED confirmation to the server: %w", err)
	}

	if err := c.writer.Flush(); err != nil {
		return fmt.Errorf("error flushing the handshake buffer: %w", err)
	}

	return nil
}

// WelcomeMessage returns the greeting message sent by the Portico server
func (c *TCPClient) WelcomeMessage() string {
	c.stateMu.RLock()
	defer c.stateMu.RUnlock()
	return c.welcomeMsg
}

// IsConnected reports whether the connection is active
func (c *TCPClient) IsConnected() bool {
	c.stateMu.RLock()
	defer c.stateMu.RUnlock()
	return c.connected
}

// Close closes the connection gracefully
func (c *TCPClient) Close() error {
	c.stateMu.Lock()
	defer c.stateMu.Unlock()

	if !c.connected {
		return nil
	}

	c.connected = false
	var err error
	if c.conn != nil {
		err = c.conn.Close()
	}
	c.conn = nil
	c.reader = nil
	c.writer = nil
	return err
}

// SendPacket packs a Portico header and payload in the official TCP bundle framing (0xCAFE):
//
//	[int32: 0xCAFE] [int32: bundleLength] [Header: 12 bytes] [Payload: N bytes]
func (c *TCPClient) SendPacket(hdr wire.Header, payload []byte) error {
	c.sendMu.Lock()
	defer c.sendMu.Unlock()

	c.stateMu.RLock()
	connected := c.connected
	writer := c.writer
	c.stateMu.RUnlock()

	if !connected || writer == nil {
		return ErrNotConnected
	}

	if len(payload) > 0x00FFFFFF {
		return fmt.Errorf("%w: %d bytes (max 16777215)", ErrBundleTooLarge, len(payload))
	}

	hdr.PayloadLength = uint32(len(payload))
	bundleLength := int32(wire.HeaderLength + len(payload))

	// Build and validate the whole header (8B TCP bundle + 12B Portico) before writing to the stream
	var frameHdr [8 + wire.HeaderLength]byte
	if err := hdr.MarshalTo(frameHdr[8:]); err != nil {
		return fmt.Errorf("failed to serialize the Portico header: %w", err)
	}
	binary.BigEndian.PutUint32(frameHdr[0:4], uint32(MagicTCPBundle))
	binary.BigEndian.PutUint32(frameHdr[4:8], uint32(bundleLength))

	if _, err := writer.Write(frameHdr[:]); err != nil {
		return fmt.Errorf("failed to send the bundle header: %w", err)
	}

	// Write the payload (if any)
	if len(payload) > 0 {
		if _, err := writer.Write(payload); err != nil {
			return fmt.Errorf("failed to send the payload: %w", err)
		}
	}

	return writer.Flush()
}

// ReadPacket waits for and receives the next packet framed with 0xCAFE:
//
//	[int32: 0xCAFE] [int32: bundleLength] [Header: 12 bytes] [Payload: N bytes]
func (c *TCPClient) ReadPacket() (wire.Header, []byte, error) {
	c.recvMu.Lock()
	defer c.recvMu.Unlock()

	var hdr wire.Header
	c.stateMu.RLock()
	connected := c.connected
	reader := c.reader
	c.stateMu.RUnlock()

	if !connected || reader == nil {
		return hdr, nil, ErrNotConnected
	}

	for {
		// 1. Read the bundle magic (int32 = 0xCAFE)
		var magic int32
		if err := binary.Read(reader, binary.BigEndian, &magic); err != nil {
			return hdr, nil, fmt.Errorf("failed reading the bundle magic: %w", err)
		}
		if magic != MagicTCPBundle {
			return hdr, nil, fmt.Errorf("%w: got 0x%X", ErrInvalidBundleMagic, magic)
		}

		// 2. Read the bundle length
		var bundleLen int32
		if err := binary.Read(reader, binary.BigEndian, &bundleLen); err != nil {
			return hdr, nil, fmt.Errorf("failed reading the bundle length: %w", err)
		}
		if bundleLen == 0 {
			// Heartbeat / keepalive / empty bundle sent by Portico: skip it and read the next one
			continue
		}
		if bundleLen < wire.HeaderLength {
			return hdr, nil, fmt.Errorf("bundle smaller than the minimum header size (12 bytes): %d", bundleLen)
		}
		if bundleLen > 0x01000000 { // 16 MB max
			return hdr, nil, ErrBundleTooLarge
		}

		// 3. Read the 12-byte header
		var hdrBuf [wire.HeaderLength]byte
		if _, err := io.ReadFull(reader, hdrBuf[:]); err != nil {
			return hdr, nil, fmt.Errorf("failed reading the bundle header: %w", err)
		}
		if err := hdr.UnmarshalBinary(hdrBuf[:]); err != nil {
			return hdr, nil, fmt.Errorf("failed decoding the header: %w", err)
		}

		// 4. Read the rest of the packet payload
		payloadLen := int(bundleLen) - wire.HeaderLength
		var payload []byte
		if payloadLen > 0 {
			payload = make([]byte, payloadLen)
			if _, err := io.ReadFull(reader, payload); err != nil {
				return hdr, nil, fmt.Errorf("failed reading the bundle payload: %w", err)
			}
		}

		return hdr, payload, nil
	}
}

// ReadPacketTimeout waits for the next network packet with a configurable timeout
func (c *TCPClient) ReadPacketTimeout(timeout time.Duration) (wire.Header, []byte, error) {
	c.stateMu.RLock()
	conn := c.conn
	c.stateMu.RUnlock()

	if timeout > 0 && conn != nil {
		_ = conn.SetReadDeadline(time.Now().Add(timeout))
		defer func() {
			_ = conn.SetReadDeadline(time.Time{})
		}()
	}
	return c.ReadPacket()
}
