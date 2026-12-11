// Package remote connects to the Lifna shell broker over a WebSocket.
//
// Interactive mode mirrors the browser shell: text frames carry keystrokes and
// terminal output, JSON text frames carry control messages. Piped mode (no
// TTY) uses binary frames with a channel byte (1 stdout, 2 stderr) so output
// stays byte-exact.
package remote

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"golang.org/x/term"
)

type control struct {
	Type string `json:"type"`
	Code *int   `json:"code"`
	Text string `json:"text"`
}

func dial(wsURL, token, userAgent string) (*websocket.Conn, error) {
	u, err := url.Parse(wsURL)
	if err != nil {
		return nil, fmt.Errorf("invalid broker URL %q: %w", wsURL, err)
	}
	q := u.Query()
	q.Set("token", token)
	u.RawQuery = q.Encode()

	dialer := *websocket.DefaultDialer
	dialer.Proxy = http.ProxyFromEnvironment
	dialer.HandshakeTimeout = 20 * time.Second
	conn, resp, err := dialer.Dial(u.String(), http.Header{"User-Agent": {userAgent}})
	if err != nil {
		if resp != nil {
			return nil, fmt.Errorf("could not connect to the Lifna shell service (HTTP %d)", resp.StatusCode)
		}
		return nil, fmt.Errorf("could not connect to the Lifna shell service: %w", err)
	}
	return conn, nil
}

func parseControl(data []byte) (control, bool) {
	if len(data) == 0 || data[0] != '{' {
		return control{}, false
	}
	var c control
	if json.Unmarshal(data, &c) != nil || (c.Type != "status" && c.Type != "exit") {
		return control{}, false
	}
	return c, true
}

func closeError(err error) error {
	var ce *websocket.CloseError
	if errors.As(err, &ce) {
		switch ce.Code {
		case 4401:
			return errors.New("the shell service rejected the session token; check that the Lifna app and shell broker share LIFNA_SHELL_TOKEN_SECRET")
		case 4409:
			return errors.New("this session token was already used; try again")
		case websocket.CloseNormalClosure, websocket.CloseGoingAway:
			if ce.Text == "idle_timeout" {
				return errors.New("session closed after being idle")
			}
			if ce.Text == "container_died" {
				return errors.New("the environment's container stopped")
			}
			return nil
		}
	}
	return err
}

// Interactive runs a PTY session attached to the local terminal and returns the
// remote exit code when the broker reports one.
func Interactive(wsURL, token, userAgent string) (int, error) {
	conn, err := dial(wsURL, token, userAgent)
	if err != nil {
		return 1, err
	}
	defer conn.Close()

	var writeMu sync.Mutex
	send := func(typ int, data []byte) error {
		writeMu.Lock()
		defer writeMu.Unlock()
		return conn.WriteMessage(typ, data)
	}

	stdinFd := int(os.Stdin.Fd())
	if term.IsTerminal(stdinFd) {
		state, err := term.MakeRaw(stdinFd)
		if err != nil {
			return 1, err
		}
		defer term.Restore(stdinFd, state)
	}

	sendSize := func() {
		if w, h, err := term.GetSize(int(os.Stdout.Fd())); err == nil && w > 0 && h > 0 {
			msg, _ := json.Marshal(map[string]any{"type": "resize", "cols": w, "rows": h})
			_ = send(websocket.TextMessage, msg)
		}
	}
	sendSize()
	stopResize := watchResize(sendSize)
	defer stopResize()

	go func() {
		buf := make([]byte, 32*1024)
		for {
			n, err := os.Stdin.Read(buf)
			if n > 0 {
				if send(websocket.TextMessage, buf[:n]) != nil {
					return
				}
			}
			if err != nil {
				return
			}
		}
	}()

	exitCode, exited := 0, false
	for {
		typ, data, err := conn.ReadMessage()
		if err != nil {
			if exited {
				return exitCode, nil
			}
			return 1, closeError(err)
		}
		if typ == websocket.TextMessage {
			if c, ok := parseControl(data); ok {
				if c.Type == "exit" {
					exited = true
					if c.Code != nil {
						exitCode = *c.Code
					}
				}
				continue
			}
		}
		_, _ = os.Stdout.Write(data)
	}
}

// Piped runs a command without a TTY: stdin is streamed up, stdout and stderr
// are written back separately, and the remote exit code is returned.
func Piped(wsURL, token, userAgent string, stdin io.Reader, stdout, stderr io.Writer) (int, error) {
	conn, err := dial(wsURL, token, userAgent)
	if err != nil {
		return 1, err
	}
	defer conn.Close()

	var writeMu sync.Mutex
	send := func(typ int, data []byte) error {
		writeMu.Lock()
		defer writeMu.Unlock()
		return conn.WriteMessage(typ, data)
	}

	// Ctrl-C ends the remote command rather than leaving it running.
	interrupts := make(chan os.Signal, 1)
	signal.Notify(interrupts, os.Interrupt)
	defer signal.Stop(interrupts)
	go func() {
		if _, ok := <-interrupts; ok {
			writeMu.Lock()
			_ = conn.WriteControl(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.CloseNormalClosure, "user_quit"), time.Now().Add(time.Second))
			writeMu.Unlock()
		}
	}()

	if stdin != nil {
		go func() {
			buf := make([]byte, 64*1024)
			for {
				n, err := stdin.Read(buf)
				if n > 0 {
					if send(websocket.BinaryMessage, buf[:n]) != nil {
						return
					}
				}
				if err != nil {
					_ = send(websocket.TextMessage, []byte(`{"type":"eof"}`))
					return
				}
			}
		}()
	} else {
		_ = send(websocket.TextMessage, []byte(`{"type":"eof"}`))
	}

	exitCode := -1
	for {
		typ, data, err := conn.ReadMessage()
		if err != nil {
			if exitCode < 0 {
				if cerr := closeError(err); cerr != nil {
					return 1, cerr
				}
				return 1, errors.New("connection closed before the command finished")
			}
			return exitCode, nil
		}
		switch typ {
		case websocket.BinaryMessage:
			if len(data) == 0 {
				continue
			}
			if data[0] == 2 {
				_, _ = stderr.Write(data[1:])
			} else {
				_, _ = stdout.Write(data[1:])
			}
		case websocket.TextMessage:
			if c, ok := parseControl(data); ok && c.Type == "exit" {
				if c.Code != nil {
					exitCode = *c.Code
				} else {
					exitCode = 1
				}
			} else if !ok {
				fmt.Fprintln(stderr, strings.TrimSpace(string(data)))
			}
		}
	}
}
