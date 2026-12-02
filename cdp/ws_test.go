package cdp

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha1"
	"encoding/base64"
	"encoding/binary"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// serverFrame writes one unmasked server frame.
func serverFrame(w io.Writer, fin bool, op byte, payload []byte) {
	b0 := op
	if fin {
		b0 |= 0x80
	}
	var hdr []byte
	switch n := len(payload); {
	case n < 126:
		hdr = []byte{b0, byte(n)}
	case n <= 0xffff:
		hdr = []byte{b0, 126, 0, 0}
		binary.BigEndian.PutUint16(hdr[2:], uint16(n))
	default:
		hdr = make([]byte, 10)
		hdr[0], hdr[1] = b0, 127
		binary.BigEndian.PutUint64(hdr[2:], uint64(n))
	}
	w.Write(hdr)
	w.Write(payload)
}

// readClientFrame reads one client frame and reports whether it was masked.
func readClientFrame(r *bufio.Reader) (op byte, payload []byte, masked bool, err error) {
	var h [2]byte
	if _, err = io.ReadFull(r, h[:]); err != nil {
		return
	}
	op = h[0] & 0x0f
	masked = h[1]&0x80 != 0
	n := uint64(h[1] & 0x7f)
	switch n {
	case 126:
		var b [2]byte
		io.ReadFull(r, b[:])
		n = uint64(binary.BigEndian.Uint16(b[:]))
	case 127:
		var b [8]byte
		io.ReadFull(r, b[:])
		n = binary.BigEndian.Uint64(b[:])
	}
	var key [4]byte
	if masked {
		io.ReadFull(r, key[:])
	}
	payload = make([]byte, n)
	if _, err = io.ReadFull(r, payload); err != nil {
		return
	}
	if masked {
		for i := range payload {
			payload[i] ^= key[i%4]
		}
	}
	return
}

func TestWebSocket(t *testing.T) {
	big := bytes.Repeat([]byte("a"), 70000)
	got := make(chan string, 4)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key := r.Header.Get("Sec-WebSocket-Key")
		h := sha1.Sum([]byte(key + "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"))
		conn, rw, err := w.(http.Hijacker).Hijack()
		if err != nil {
			t.Error(err)
			return
		}
		defer conn.Close()
		rw.WriteString("HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Accept: " +
			base64.StdEncoding.EncodeToString(h[:]) + "\r\n\r\n")
		rw.Flush()
		op, p, masked, err := readClientFrame(rw.Reader)
		if err != nil || op != 1 || !masked {
			t.Errorf("client frame op %d masked %v err %v", op, masked, err)
		}
		got <- string(p)
		serverFrame(conn, true, 1, big)
		serverFrame(conn, false, 1, []byte("hel"))
		serverFrame(conn, true, 9, []byte("pi")) // a ping between fragments
		serverFrame(conn, true, 0, []byte("lo"))
		op, p, _, _ = readClientFrame(rw.Reader)
		if op != 10 || string(p) != "pi" {
			t.Errorf("pong op %d payload %q", op, p)
		}
		serverFrame(conn, true, 8, nil)
	}))
	defer srv.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	ws, err := Dial(ctx, "ws"+strings.TrimPrefix(srv.URL, "http")+"/devtools/browser/x")
	if err != nil {
		t.Fatal(err)
	}
	defer ws.Close()
	if err := ws.WriteText([]byte(`{"id":1}`)); err != nil {
		t.Fatal(err)
	}
	if s := <-got; s != `{"id":1}` {
		t.Fatalf("server got %q", s)
	}
	m, err := ws.ReadMessage()
	if err != nil || !bytes.Equal(m, big) {
		t.Fatalf("big message: %d bytes, %v", len(m), err)
	}
	m, err = ws.ReadMessage()
	if err != nil || string(m) != "hello" {
		t.Fatalf("fragmented message %q, %v", m, err)
	}
	if _, err := ws.ReadMessage(); err != io.EOF {
		t.Fatalf("after close: %v, want io.EOF", err)
	}
}

func TestDialRefusesNonUpgrade(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "no", http.StatusBadRequest)
	}))
	defer srv.Close()
	if _, err := Dial(context.Background(), "ws"+strings.TrimPrefix(srv.URL, "http")+"/"); err == nil {
		t.Fatal("dial succeeded against a plain HTTP answer")
	}
	if _, err := Dial(context.Background(), "http://x/"); err == nil {
		t.Fatal("dial accepted a non-ws URL")
	}
}

func TestActivePort(t *testing.T) {
	port, path, err := parseActivePort([]byte("53211\n/devtools/browser/abc-123\n"))
	if err != nil || port != "53211" || path != "/devtools/browser/abc-123" {
		t.Fatalf("%q %q %v", port, path, err)
	}
	if _, _, err := parseActivePort([]byte("53211\n")); err == nil {
		t.Fatal("a file with one line parsed")
	}
}
