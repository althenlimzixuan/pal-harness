// Package cdp drives a headless Chrome or Edge over the DevTools protocol, for
// the commands that need more than a page load (full-page screenshots at any
// width and colour scheme). It carries its own small WebSocket client
// (RFC 6455: text frames out, masked; text, continuation, ping and close in),
// so the module needs no WebSocket library.
package cdp

import (
	"bufio"
	"context"
	"crypto/rand"
	"crypto/sha1"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
)

const wsGUID = "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"

// maxMessage caps one message: a full-page PNG in base64 at a tall page.
const maxMessage = 256 << 20

// WS is one WebSocket connection.
type WS struct {
	conn net.Conn
	r    *bufio.Reader
	wmu  sync.Mutex
}

// Dial opens a WebSocket to a ws:// URL.
func Dial(ctx context.Context, raw string) (*WS, error) {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "ws" || u.Host == "" {
		return nil, fmt.Errorf("not a ws:// URL: %s", raw)
	}
	var d net.Dialer
	conn, err := d.DialContext(ctx, "tcp", u.Host)
	if err != nil {
		return nil, err
	}
	if dl, ok := ctx.Deadline(); ok {
		conn.SetDeadline(dl)
	}
	var k [16]byte
	rand.Read(k[:])
	key := base64.StdEncoding.EncodeToString(k[:])
	req := "GET " + u.RequestURI() + " HTTP/1.1\r\nHost: " + u.Host +
		"\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Key: " + key +
		"\r\nSec-WebSocket-Version: 13\r\n\r\n"
	if _, err := io.WriteString(conn, req); err != nil {
		conn.Close()
		return nil, err
	}
	r := bufio.NewReaderSize(conn, 64<<10)
	resp, err := http.ReadResponse(r, &http.Request{Method: "GET"})
	if err != nil {
		conn.Close()
		return nil, err
	}
	h := sha1.Sum([]byte(key + wsGUID))
	if resp.StatusCode != http.StatusSwitchingProtocols ||
		resp.Header.Get("Sec-WebSocket-Accept") != base64.StdEncoding.EncodeToString(h[:]) {
		conn.Close()
		return nil, fmt.Errorf("websocket upgrade refused: %s", resp.Status)
	}
	return &WS{conn: conn, r: r}, nil
}

// SetDeadline bounds the reads and writes that follow.
func (w *WS) SetDeadline(ctx context.Context) {
	if dl, ok := ctx.Deadline(); ok {
		w.conn.SetDeadline(dl)
	}
}

// Close closes the connection.
func (w *WS) Close() error { return w.conn.Close() }

// WriteText sends one masked text frame.
func (w *WS) WriteText(p []byte) error { return w.write(0x1, p) }

func (w *WS) write(op byte, p []byte) error {
	w.wmu.Lock()
	defer w.wmu.Unlock()
	hdr := []byte{0x80 | op}
	switch n := len(p); {
	case n < 126:
		hdr = append(hdr, 0x80|byte(n))
	case n <= 0xffff:
		hdr = append(hdr, 0x80|126, byte(n>>8), byte(n))
	default:
		hdr = append(hdr, 0x80|127)
		hdr = binary.BigEndian.AppendUint64(hdr, uint64(n))
	}
	var mask [4]byte
	rand.Read(mask[:])
	hdr = append(hdr, mask[:]...)
	buf := make([]byte, len(hdr)+len(p))
	copy(buf, hdr)
	for i, c := range p {
		buf[len(hdr)+i] = c ^ mask[i%4]
	}
	_, err := w.conn.Write(buf)
	return err
}

// ReadMessage returns the next whole text or binary message. It answers pings
// and returns io.EOF on a close frame.
func (w *WS) ReadMessage() ([]byte, error) {
	var msg []byte
	for {
		fin, op, p, err := w.frame()
		if err != nil {
			return nil, err
		}
		switch op {
		case 0x8:
			return nil, io.EOF
		case 0x9:
			if err := w.write(0xA, p); err != nil {
				return nil, err
			}
			continue
		case 0xA:
			continue
		case 0x0, 0x1, 0x2:
			msg = append(msg, p...)
			if len(msg) > maxMessage {
				return nil, errors.New("websocket message too large")
			}
			if fin {
				return msg, nil
			}
		default:
			return nil, fmt.Errorf("websocket: unknown opcode %d", op)
		}
	}
}

func (w *WS) frame() (fin bool, op byte, p []byte, err error) {
	var h [2]byte
	if _, err = io.ReadFull(w.r, h[:]); err != nil {
		return
	}
	fin, op = h[0]&0x80 != 0, h[0]&0x0f
	n := uint64(h[1] & 0x7f)
	switch n {
	case 126:
		var b [2]byte
		if _, err = io.ReadFull(w.r, b[:]); err != nil {
			return
		}
		n = uint64(binary.BigEndian.Uint16(b[:]))
	case 127:
		var b [8]byte
		if _, err = io.ReadFull(w.r, b[:]); err != nil {
			return
		}
		n = binary.BigEndian.Uint64(b[:])
	}
	if n > maxMessage {
		err = errors.New("websocket frame too large")
		return
	}
	var mask [4]byte
	masked := h[1]&0x80 != 0
	if masked {
		if _, err = io.ReadFull(w.r, mask[:]); err != nil {
			return
		}
	}
	p = make([]byte, n)
	if _, err = io.ReadFull(w.r, p); err != nil {
		return
	}
	if masked {
		for i := range p {
			p[i] ^= mask[i%4]
		}
	}
	return
}

// parseActivePort reads Chrome's DevToolsActivePort file: the port, then the
// browser's WebSocket path.
func parseActivePort(b []byte) (port, path string, err error) {
	lines := strings.Split(strings.TrimSpace(string(b)), "\n")
	if len(lines) < 2 {
		return "", "", errors.New("DevToolsActivePort is not complete")
	}
	return strings.TrimSpace(lines[0]), strings.TrimSpace(lines[1]), nil
}
