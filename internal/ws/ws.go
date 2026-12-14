package ws

import (
	"bufio"
	"crypto/sha1"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

const (
	wsGUID = "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"

	OpContinuation = 0x0
	OpText         = 0x1
	OpBinary       = 0x2
	OpClose        = 0x8
	OpPing         = 0x9
	OpPong         = 0xA
)

var (
	ErrNotWebSocket   = errors.New("ws: not a websocket upgrade request")
	ErrMessageTooBig  = errors.New("ws: message exceeds max size")
	ErrUnmaskedClient = errors.New("ws: client frame must be masked")
	ErrClosed         = errors.New("ws: connection closed")
)

// Conn represents a server-side RFC 6455 WebSocket connection.
type Conn struct {
	rwc     net.Conn
	br      *bufio.Reader
	writeMu sync.Mutex
	closeMu sync.Mutex
	closed  bool
	maxRead int64

	// OnPong, when set, is called for every Pong control frame received.
	// The server uses it to extend the read deadline of an otherwise idle
	// but healthy connection. Call it before the first ReadMessage.
	OnPong func()
}

// ComputeAcceptKey calculates Sec-WebSocket-Accept per RFC 6455 Section 4.2.2.
func ComputeAcceptKey(challengeKey string) string {
	h := sha1.New()
	_, _ = io.WriteString(h, strings.TrimSpace(challengeKey))
	_, _ = io.WriteString(h, wsGUID)
	return base64.StdEncoding.EncodeToString(h.Sum(nil))
}

// Upgrade hijacks an HTTP connection and completes the RFC 6455 handshake.
func Upgrade(w http.ResponseWriter, r *http.Request, maxReadBytes int64) (*Conn, error) {
	if !headerContainsToken(r.Header, "Connection", "upgrade") ||
		!strings.EqualFold(strings.TrimSpace(r.Header.Get("Upgrade")), "websocket") {
		return nil, ErrNotWebSocket
	}
	key := strings.TrimSpace(r.Header.Get("Sec-WebSocket-Key"))
	if key == "" {
		return nil, ErrNotWebSocket
	}
	if ver := strings.TrimSpace(r.Header.Get("Sec-WebSocket-Version")); ver != "" && ver != "13" {
		http.Error(w, "Unsupported WebSocket version", http.StatusUpgradeRequired)
		return nil, fmt.Errorf("ws: unsupported version %s", ver)
	}

	hj, ok := w.(http.Hijacker)
	if !ok {
		return nil, errors.New("ws: http.ResponseWriter does not support Hijacker")
	}

	netConn, brw, err := hj.Hijack()
	if err != nil {
		return nil, err
	}

	accept := ComputeAcceptKey(key)
	resp := "HTTP/1.1 101 Switching Protocols\r\n" +
		"Upgrade: websocket\r\n" +
		"Connection: Upgrade\r\n" +
		"Sec-WebSocket-Accept: " + accept + "\r\n\r\n"

	if _, err := netConn.Write([]byte(resp)); err != nil {
		_ = netConn.Close()
		return nil, err
	}

	if maxReadBytes <= 0 {
		maxReadBytes = 256 * 1024
	}

	return &Conn{
		rwc:     netConn,
		br:      brw.Reader,
		maxRead: maxReadBytes,
	}, nil
}

func headerContainsToken(h http.Header, name, token string) bool {
	for _, v := range h.Values(name) {
		for _, part := range strings.Split(v, ",") {
			if strings.EqualFold(strings.TrimSpace(part), token) {
				return true
			}
		}
	}
	return false
}

// SetReadDeadline sets the deadline for future ReadMessage calls.
func (c *Conn) SetReadDeadline(t time.Time) error {
	return c.rwc.SetReadDeadline(t)
}

// ReadMessage reads the next complete data message (text or binary), handling
// control frames (Ping/Pong/Close) and fragmented frames transparently.
func (c *Conn) ReadMessage() (opcode byte, payload []byte, err error) {
	var msgOp byte
	var assembled []byte

	for {
		fin, op, data, err := c.readFrame()
		if err != nil {
			return 0, nil, err
		}

		switch op {
		case OpPing:
			_ = c.WriteControl(OpPong, data)
			continue
		case OpPong:
			if c.OnPong != nil {
				c.OnPong()
			}
			continue
		case OpClose:
			_ = c.WriteControl(OpClose, nil)
			_ = c.Close()
			return 0, nil, io.EOF
		case OpText, OpBinary:
			if msgOp != 0 {
				return 0, nil, errors.New("ws: unexpected data frame inside fragmented message")
			}
			msgOp = op
			assembled = append(assembled, data...)
		case OpContinuation:
			if msgOp == 0 {
				return 0, nil, errors.New("ws: unexpected continuation frame")
			}
			if int64(len(assembled)+len(data)) > c.maxRead {
				return 0, nil, ErrMessageTooBig
			}
			assembled = append(assembled, data...)
		default:
			return 0, nil, fmt.Errorf("ws: unsupported opcode %d", op)
		}

		if fin {
			return msgOp, assembled, nil
		}
	}
}

func (c *Conn) readFrame() (fin bool, opcode byte, payload []byte, err error) {
	var hdr [2]byte
	if _, err = io.ReadFull(c.br, hdr[:]); err != nil {
		return false, 0, nil, err
	}

	fin = (hdr[0] & 0x80) != 0
	opcode = hdr[0] & 0x0F
	masked := (hdr[1] & 0x80) != 0
	length := uint64(hdr[1] & 0x7F)

	if !masked {
		return false, 0, nil, ErrUnmaskedClient
	}

	switch length {
	case 126:
		var ext [2]byte
		if _, err = io.ReadFull(c.br, ext[:]); err != nil {
			return false, 0, nil, err
		}
		length = uint64(binary.BigEndian.Uint16(ext[:]))
	case 127:
		var ext [8]byte
		if _, err = io.ReadFull(c.br, ext[:]); err != nil {
			return false, 0, nil, err
		}
		length = binary.BigEndian.Uint64(ext[:])
	}

	if length > uint64(c.maxRead) {
		return false, 0, nil, ErrMessageTooBig
	}

	var maskKey [4]byte
	if _, err = io.ReadFull(c.br, maskKey[:]); err != nil {
		return false, 0, nil, err
	}

	payload = make([]byte, length)
	if length > 0 {
		if _, err = io.ReadFull(c.br, payload); err != nil {
			return false, 0, nil, err
		}
		for i := range payload {
			payload[i] ^= maskKey[i%4]
		}
	}

	return fin, opcode, payload, nil
}

// WriteText sends a UTF-8 text message as a single unmasked server frame.
func (c *Conn) WriteText(data []byte) error {
	return c.writeFrame(OpText, data)
}

// WriteControl sends a control frame (Ping, Pong, Close).
func (c *Conn) WriteControl(opcode byte, data []byte) error {
	if len(data) > 125 {
		data = data[:125]
	}
	return c.writeFrame(opcode, data)
}

func (c *Conn) writeFrame(opcode byte, data []byte) error {
	c.closeMu.Lock()
	closed := c.closed
	c.closeMu.Unlock()
	if closed {
		return ErrClosed
	}

	c.writeMu.Lock()
	defer c.writeMu.Unlock()

	n := len(data)
	var header [10]byte
	header[0] = 0x80 | (opcode & 0x0F)
	hLen := 2

	switch {
	case n <= 125:
		header[1] = byte(n)
	case n <= 65535:
		header[1] = 126
		binary.BigEndian.PutUint16(header[2:4], uint16(n))
		hLen = 4
	default:
		header[1] = 127
		binary.BigEndian.PutUint64(header[2:10], uint64(n))
		hLen = 10
	}

	_ = c.rwc.SetWriteDeadline(time.Now().Add(10 * time.Second))
	if _, err := c.rwc.Write(header[:hLen]); err != nil {
		return err
	}
	if n > 0 {
		if _, err := c.rwc.Write(data); err != nil {
			return err
		}
	}
	return nil
}

// Close closes the underlying TCP connection.
func (c *Conn) Close() error {
	c.closeMu.Lock()
	if c.closed {
		c.closeMu.Unlock()
		return nil
	}
	c.closed = true
	c.closeMu.Unlock()
	return c.rwc.Close()
}
