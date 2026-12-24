package websocket

import (
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	ws "github.com/gorilla/websocket"
)

func TestRevokeChannels(t *testing.T) {
	h := NewHub()
	go h.Run()
	defer close(h.Broadcast)
	user, other, a, b, outside := uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()
	connect := func(c *Client) *ws.Conn {
		t.Helper()
		done := make(chan struct{})
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer close(done)
			c.ServeWs(w, r)
		}))
		defer srv.Close()
		conn, _, err := ws.DefaultDialer.Dial("ws"+strings.TrimPrefix(srv.URL, "http"), nil)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { conn.Close() })
		<-done
		return conn
	}
	join := func(u, id uuid.UUID) *ws.Conn { return connect(h.BeginJoin(u.String(), id.String())) }
	tabs := []*ws.Conn{join(user, a), join(user, a), join(user, b)}
	peer, otherWorkspace := join(other, a), join(user, outside)
	// Pause between the successful membership lookup and registration.
	late := h.BeginJoin(user.String(), a.String())
	h.RevokeChannels(user, []uuid.UUID{a, b})
	tabs = append(tabs, connect(late))
	for _, c := range tabs {
		c.SetReadDeadline(time.Now().Add(2 * time.Second))
		_, _, err := c.ReadMessage()
		if e, ok := err.(net.Error); err == nil || (ok && e.Timeout()) {
			t.Fatalf("expected disconnection, got %v", err)
		}
	}
	for id, c := range map[uuid.UUID]*ws.Conn{a: peer, outside: otherWorkspace} {
		h.Broadcast <- MessagePayload{ChannelID: id.String(), Event: "test"}
		c.SetReadDeadline(time.Now().Add(2 * time.Second))
		if _, _, err := c.ReadMessage(); err != nil {
			t.Fatal(err)
		}
	}
}
