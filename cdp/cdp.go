package cdp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// Browser is a headless browser started with a DevTools port.
type Browser struct {
	cmd    *exec.Cmd
	exited chan error
	ws     *WS
	next   int
	queue  []message // events read while waiting for a reply
	stderr strings.Builder
}

type message struct {
	ID        int             `json:"id"`
	Method    string          `json:"method"`
	Params    json.RawMessage `json:"params"`
	Result    json.RawMessage `json:"result"`
	SessionID string          `json:"sessionId"`
	Error     *struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

// Launch starts bin headless with its profile in profile (a fresh folder the
// caller made and removes) and connects to its DevTools port.
func Launch(ctx context.Context, bin, profile string, extra ...string) (*Browser, error) {
	argv := append([]string{
		"--headless=new", "--disable-gpu", "--hide-scrollbars", "--no-first-run",
		"--no-default-browser-check", "--disable-extensions", "--disable-sync",
		"--disable-background-networking", "--mute-audio",
		"--remote-debugging-port=0", "--user-data-dir=" + profile,
	}, extra...)
	argv = append(argv, "about:blank")
	b := &Browser{cmd: exec.Command(bin, argv...), exited: make(chan error, 1)}
	b.cmd.Stdout = io.Discard
	b.cmd.Stderr = &b.stderr
	if err := b.cmd.Start(); err != nil {
		return nil, fmt.Errorf("cannot start %s: %v", bin, err)
	}
	go func() { b.exited <- b.cmd.Wait() }()
	portFile := filepath.Join(profile, "DevToolsActivePort")
	for {
		if data, err := os.ReadFile(portFile); err == nil {
			if port, path, err := parseActivePort(data); err == nil {
				ws, err := Dial(ctx, "ws://127.0.0.1:"+port+path)
				if err != nil {
					b.Close()
					return nil, err
				}
				b.ws = ws
				return b, nil
			}
		}
		select {
		case err := <-b.exited:
			b.exited <- err
			return nil, fmt.Errorf("the browser stopped before it opened its DevTools port (%v)%s", err, tailOf(b.stderr.String()))
		case <-ctx.Done():
			b.Close()
			return nil, errors.New("the browser did not open its DevTools port in time")
		case <-time.After(100 * time.Millisecond):
		}
	}
}

func tailOf(s string) string {
	s = strings.TrimSpace(s)
	if len(s) > 400 {
		s = s[len(s)-400:]
	}
	if s == "" {
		return ""
	}
	return "\n" + s
}

// Close stops the browser and waits for it to exit.
func (b *Browser) Close() {
	if b.ws != nil {
		b.ws.Close()
	}
	if b.cmd.Process != nil {
		b.cmd.Process.Kill()
	}
	select {
	case err := <-b.exited:
		b.exited <- err
	case <-time.After(10 * time.Second):
	}
}

// Call sends method to the browser (session "") or to a page session, and
// decodes the reply's result into out (when not nil).
func (b *Browser) Call(ctx context.Context, session, method string, params, out any) error {
	b.ws.SetDeadline(ctx)
	b.next++
	id := b.next
	req := map[string]any{"id": id, "method": method}
	if params != nil {
		req["params"] = params
	}
	if session != "" {
		req["sessionId"] = session
	}
	raw, err := json.Marshal(req)
	if err != nil {
		return err
	}
	if err := b.ws.WriteText(raw); err != nil {
		return fmt.Errorf("%s: %v", method, err)
	}
	for {
		m, err := b.read()
		if err != nil {
			return fmt.Errorf("%s: %v", method, err)
		}
		if m.ID != id {
			if m.Method != "" {
				b.queue = append(b.queue, m)
			}
			continue
		}
		if m.Error != nil {
			return fmt.Errorf("%s: %s", method, m.Error.Message)
		}
		if out != nil {
			return json.Unmarshal(m.Result, out)
		}
		return nil
	}
}

// Drop forgets the events read so far.
func (b *Browser) Drop() { b.queue = nil }

// Wait returns the params of the next event named method on session.
func (b *Browser) Wait(ctx context.Context, session, method string) (json.RawMessage, error) {
	for i, m := range b.queue {
		if m.Method == method && m.SessionID == session {
			b.queue = append(b.queue[:i:i], b.queue[i+1:]...)
			return m.Params, nil
		}
	}
	b.ws.SetDeadline(ctx)
	for {
		m, err := b.read()
		if err != nil {
			return nil, fmt.Errorf("waiting for %s: %v", method, err)
		}
		if m.Method == method && m.SessionID == session {
			return m.Params, nil
		}
		if m.Method != "" {
			b.queue = append(b.queue, m)
		}
	}
}

func (b *Browser) read() (message, error) {
	raw, err := b.ws.ReadMessage()
	if err != nil {
		return message{}, err
	}
	var m message
	if err := json.Unmarshal(raw, &m); err != nil {
		return message{}, fmt.Errorf("unreadable DevTools message: %v", err)
	}
	return m, nil
}

// NewPage opens a blank page and returns its session.
func (b *Browser) NewPage(ctx context.Context) (string, error) {
	var t struct {
		TargetID string `json:"targetId"`
	}
	if err := b.Call(ctx, "", "Target.createTarget", map[string]any{"url": "about:blank"}, &t); err != nil {
		return "", err
	}
	var s struct {
		SessionID string `json:"sessionId"`
	}
	if err := b.Call(ctx, "", "Target.attachToTarget", map[string]any{"targetId": t.TargetID, "flatten": true}, &s); err != nil {
		return "", err
	}
	return s.SessionID, nil
}
