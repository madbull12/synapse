package handlers

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"server/internal/repository"
	"server/internal/service"
	"server/internal/websocket"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	ws "github.com/gorilla/websocket"
)

type socketMembership struct {
	repository.ChannelRepository
	channelID, userID uuid.UUID
	err               error
}

func (m socketMembership) IsUserInChannel(_ context.Context, channelID, userID uuid.UUID) (bool, error) {
	return channelID == m.channelID && userID == m.userID, m.err
}

func TestChannelSocket(t *testing.T) {
	channel, member := uuid.New(), uuid.New()
	for _, tc := range []struct {
		name, path string
		user       uuid.UUID
		lookupErr  error
		status     int
	}{
		{"missing identity", channel.String(), uuid.Nil, nil, http.StatusUnauthorized},
		{"invalid channel", "invalid", member, nil, http.StatusBadRequest},
		{"nonmember", channel.String(), uuid.New(), nil, http.StatusForbidden},
		{"other channel", uuid.NewString(), member, nil, http.StatusForbidden},
		{"lookup failure", channel.String(), member, errors.New("database unavailable"), http.StatusInternalServerError},
		{"member", strings.ToUpper(channel.String()), member, nil, http.StatusSwitchingProtocols},
	} {
		t.Run(tc.name, func(t *testing.T) {
			hub := websocket.NewHub()
			done := make(chan struct{})

			repo := socketMembership{channelID: channel, userID: member, err: tc.lookupErr}
			handler := NewMessageHandler(service.NewMessageService(nil, nil, repo, hub))
			router := gin.New()
			router.GET("/:channelId/ws", func(c *gin.Context) {
				defer close(done)
				if tc.user != uuid.Nil {
					c.Set("userID", tc.user)
				}
				c.Next()
			}, handler.ChannelSocket(hub))
			server := httptest.NewServer(router)
			defer server.Close()
			conn, resp, err := ws.DefaultDialer.Dial("ws"+strings.TrimPrefix(server.URL, "http")+"/"+tc.path+"/ws", nil)
			if conn != nil {
				defer conn.Close()
			}
			if resp == nil {
				t.Fatalf("missing handshake response: %v", err)
			}
			defer resp.Body.Close()
			if resp.StatusCode != tc.status {
				t.Fatalf("got %d, want %d", resp.StatusCode, tc.status)
			}
			select {
			case <-done:
			case <-time.After(2 * time.Second):
				t.Fatal("handler timeout")
			}
			hub.Mu.Lock()
			defer hub.Mu.Unlock()
			if tc.status != http.StatusSwitchingProtocols {
				if conn != nil || len(hub.Rooms) != 0 {
					t.Fatal("unauthorized connection")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			room := hub.Rooms[channel.String()]
			if len(room) != 1 {
				t.Fatal("missing registration")
			}
			for client := range room {
				if client.UserID != member.String() {
					t.Fatal("incorrect identity")
				}
			}
		})
	}
}
