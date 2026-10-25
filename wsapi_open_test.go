package discordgo

import (
	"bytes"
	"compress/zlib"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

func TestOpenReturnsOnInvalidSessionInsteadOfReady(t *testing.T) {
	invalidSession := []byte(`{"op":9,"d":false}`)

	var compressed bytes.Buffer
	writer := zlib.NewWriter(&compressed)
	_, _ = writer.Write(invalidSession)
	_ = writer.Close()

	cases := []struct {
		name        string
		messageType int
		payload     []byte
	}{
		{name: "text", messageType: websocket.TextMessage, payload: invalidSession},
		{name: "compressed", messageType: websocket.BinaryMessage, payload: compressed.Bytes()},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			upgrader := websocket.Upgrader{}
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				conn, err := upgrader.Upgrade(w, r, nil)
				if err != nil {
					return
				}
				defer conn.Close()

				_ = conn.WriteMessage(websocket.TextMessage, []byte(`{"op":10,"d":{"heartbeat_interval":41250}}`))
				_, _, _ = conn.ReadMessage()
				_ = conn.WriteMessage(testCase.messageType, testCase.payload)
				_, _, _ = conn.ReadMessage()
			}))
			defer server.Close()

			session, err := New("Bot test")
			if err != nil {
				t.Fatal(err)
			}

			session.gateway = "ws" + strings.TrimPrefix(server.URL, "http") + "/"
			session.sessionID = "stale"
			session.resumeGatewayURL = session.gateway

			done := make(chan error, 1)
			go func() { done <- session.Open() }()

			select {
			case err = <-done:
			case <-time.After(5 * time.Second):
				t.Fatal("Open deadlocked on Op 9")
			}

			if err == nil {
				t.Fatal("Open returned nil, want an error for Op 9")
			}

			if session.sessionID != "" || session.wsConn != nil {
				t.Fatalf("session not reset: sessionID %q, wsConn %v", session.sessionID, session.wsConn)
			}
		})
	}
}
