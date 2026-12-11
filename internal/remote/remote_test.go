package remote

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/websocket"
)

// A stand-in broker for piped mode: echoes stdin to stdout, writes to stderr,
// then reports exit code 3.
func fakeBroker(t *testing.T) *httptest.Server {
	upgrader := websocket.Upgrader{}
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("token") != "tok" {
			http.Error(w, "bad token", http.StatusUnauthorized)
			return
		}
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			t.Error(err)
			return
		}
		defer conn.Close()
		var stdin []byte
		for {
			typ, data, err := conn.ReadMessage()
			if err != nil {
				return
			}
			if typ == websocket.BinaryMessage {
				stdin = append(stdin, data...)
				continue
			}
			if string(data) == `{"type":"eof"}` {
				break
			}
		}
		_ = conn.WriteMessage(websocket.BinaryMessage, append([]byte{1}, stdin...))
		_ = conn.WriteMessage(websocket.BinaryMessage, append([]byte{2}, []byte("warn")...))
		_ = conn.WriteMessage(websocket.TextMessage, []byte(`{"type":"exit","code":3}`))
		_ = conn.WriteMessage(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.CloseNormalClosure, "command_finished"))
	}))
}

func TestPipedStreamsAndReturnsExitCode(t *testing.T) {
	srv := fakeBroker(t)
	defer srv.Close()

	var stdout, stderr bytes.Buffer
	code, err := Piped("ws"+strings.TrimPrefix(srv.URL, "http"), "tok", "test", strings.NewReader("hello\x00bytes"), &stdout, &stderr)
	if err != nil {
		t.Fatal(err)
	}
	if code != 3 {
		t.Errorf("exit code = %d, want 3", code)
	}
	if stdout.String() != "hello\x00bytes" {
		t.Errorf("stdout = %q", stdout.String())
	}
	if stderr.String() != "warn" {
		t.Errorf("stderr = %q", stderr.String())
	}
}

func TestDialReportsHTTPStatus(t *testing.T) {
	srv := fakeBroker(t)
	defer srv.Close()

	_, err := Piped("ws"+strings.TrimPrefix(srv.URL, "http"), "wrong", "test", nil, &bytes.Buffer{}, &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "HTTP 401") {
		t.Fatalf("err = %v", err)
	}
}
