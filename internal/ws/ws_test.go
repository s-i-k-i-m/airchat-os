package ws

import (
	"bufio"
	"encoding/binary"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestComputeAcceptKeyRFCVector(t *testing.T) {
	// Official RFC 6455 Section 4.2.2 example key & expected accept value.
	got := ComputeAcceptKey("dGhlIHNhbXBsZSBub25jZQ==")
	want := "s3pPLMBiTxaQ9kYGzzhZRbK+xOo="
	if got != want {
		t.Fatalf("ComputeAcceptKey mismatch: got %q, want %q", got, want)
	}
}

func writeMaskedClientFrame(w io.Writer, fin bool, opcode byte, payload []byte) error {
	var b0 byte = opcode & 0x0F
	if fin {
		b0 |= 0x80
	}
	mask := [4]byte{0x37, 0xFA, 0x21, 0x3D}
	n := len(payload)

	var hdr []byte
	switch {
	case n <= 125:
		hdr = []byte{b0, 0x80 | byte(n)}
	case n <= 65535:
		hdr = make([]byte, 4)
		hdr[0] = b0
		hdr[1] = 0x80 | 126
		binary.BigEndian.PutUint16(hdr[2:4], uint16(n))
	default:
		hdr = make([]byte, 10)
		hdr[0] = b0
		hdr[1] = 0x80 | 127
		binary.BigEndian.PutUint64(hdr[2:10], uint64(n))
	}

	if _, err := w.Write(hdr); err != nil {
		return err
	}
	if _, err := w.Write(mask[:]); err != nil {
		return err
	}
	masked := make([]byte, n)
	for i := range payload {
		masked[i] = payload[i] ^ mask[i%4]
	}
	_, err := w.Write(masked)
	return err
}

func readServerFrame(r io.Reader) (opcode byte, payload []byte, err error) {
	var hdr [2]byte
	if _, err = io.ReadFull(r, hdr[:]); err != nil {
		return 0, nil, err
	}
	opcode = hdr[0] & 0x0F
	length := uint64(hdr[1] & 0x7F)
	switch length {
	case 126:
		var ext [2]byte
		if _, err = io.ReadFull(r, ext[:]); err != nil {
			return 0, nil, err
		}
		length = uint64(binary.BigEndian.Uint16(ext[:]))
	case 127:
		var ext [8]byte
		if _, err = io.ReadFull(r, ext[:]); err != nil {
			return 0, nil, err
		}
		length = binary.BigEndian.Uint64(ext[:])
	}
	payload = make([]byte, length)
	if length > 0 {
		if _, err = io.ReadFull(r, payload); err != nil {
			return 0, nil, err
		}
	}
	return opcode, payload, nil
}

func TestWebSocketRoundtripFragmentationAndPing(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := Upgrade(w, r, 64*1024)
		if err != nil {
			t.Errorf("upgrade error: %v", err)
			return
		}
		defer conn.Close()

		for {
			op, msg, err := conn.ReadMessage()
			if err != nil {
				return
			}
			if op == OpText {
				if err := conn.WriteText([]byte("echo:" + string(msg))); err != nil {
					return
				}
			}
		}
	}))
	defer srv.Close()

	addr := strings.TrimPrefix(srv.URL, "http://")
	rawConn, err := net.DialTimeout("tcp", addr, 2*time.Second)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer rawConn.Close()

	req := "GET /ws HTTP/1.1\r\n" +
		"Host: " + addr + "\r\n" +
		"Upgrade: websocket\r\n" +
		"Connection: Upgrade\r\n" +
		"Sec-WebSocket-Key: dGhlIHNhbXBsZSBub25jZQ==\r\n" +
		"Sec-WebSocket-Version: 13\r\n\r\n"
	if _, err := io.WriteString(rawConn, req); err != nil {
		t.Fatalf("write handshake: %v", err)
	}

	br := bufio.NewReader(rawConn)
	resp, err := http.ReadResponse(br, nil)
	if err != nil {
		t.Fatalf("read response: %v", err)
	}
	if resp.StatusCode != http.StatusSwitchingProtocols {
		t.Fatalf("expected 101, got %d", resp.StatusCode)
	}
	if got := resp.Header.Get("Sec-WebSocket-Accept"); got != "s3pPLMBiTxaQ9kYGzzhZRbK+xOo=" {
		t.Fatalf("bad Sec-WebSocket-Accept: %q", got)
	}

	// Send Ping and expect Pong
	if err := writeMaskedClientFrame(rawConn, true, OpPing, []byte("hi")); err != nil {
		t.Fatalf("write ping: %v", err)
	}
	op, payload, err := readServerFrame(br)
	if err != nil {
		t.Fatalf("read pong: %v", err)
	}
	if op != OpPong || string(payload) != "hi" {
		t.Fatalf("expected pong('hi'), got op=%d payload=%q", op, payload)
	}

	// Send fragmented UTF-8 text message (including Persian text)
	if err := writeMaskedClientFrame(rawConn, false, OpText, []byte("سلام ")); err != nil {
		t.Fatalf("write frag 1: %v", err)
	}
	if err := writeMaskedClientFrame(rawConn, true, OpContinuation, []byte("دنیا")); err != nil {
		t.Fatalf("write frag 2: %v", err)
	}
	op, payload, err = readServerFrame(br)
	if err != nil {
		t.Fatalf("read echo: %v", err)
	}
	if op != OpText || string(payload) != "echo:سلام دنیا" {
		t.Fatalf("unexpected echo: op=%d payload=%q", op, payload)
	}

	// Send medium payload (>125 bytes) to verify 16-bit extended length
	big := strings.Repeat("A", 300)
	if err := writeMaskedClientFrame(rawConn, true, OpText, []byte(big)); err != nil {
		t.Fatalf("write big: %v", err)
	}
	op, payload, err = readServerFrame(br)
	if err != nil {
		t.Fatalf("read big echo: %v", err)
	}
	if op != OpText || string(payload) != "echo:"+big {
		t.Fatalf("big payload mismatch len=%d", len(payload))
	}
}

func TestWebSocketConcurrentWrites(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := Upgrade(w, r, 64*1024)
		if err != nil {
			return
		}
		defer conn.Close()

		var wg sync.WaitGroup
		for i := 0; i < 20; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				_ = conn.WriteText([]byte("msg"))
			}()
		}
		wg.Wait()
		_ = conn.WriteControl(OpClose, nil)
	}))
	defer srv.Close()

	addr := strings.TrimPrefix(srv.URL, "http://")
	rawConn, err := net.DialTimeout("tcp", addr, 2*time.Second)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer rawConn.Close()

	req := "GET /ws HTTP/1.1\r\nHost: " + addr + "\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Key: x3JJHMbDL1EzLkh9GBhXDw==\r\nSec-WebSocket-Version: 13\r\n\r\n"
	_, _ = io.WriteString(rawConn, req)
	br := bufio.NewReader(rawConn)
	_, err = http.ReadResponse(br, nil)
	if err != nil {
		t.Fatalf("handshake: %v", err)
	}

	count := 0
	for {
		op, payload, err := readServerFrame(br)
		if err != nil {
			t.Fatalf("read frame: %v", err)
		}
		if op == OpClose {
			break
		}
		if string(payload) != "msg" {
			t.Fatalf("corrupted frame payload: %q", payload)
		}
		count++
	}
	if count != 20 {
		t.Fatalf("expected 20 messages, got %d", count)
	}
}
