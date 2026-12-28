package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"testing"
	"time"

	"server/internal/dto"
	"server/internal/repository"
	"server/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestMessageHistoryPostgres(t *testing.T) {
	dsn := os.Getenv("SYNAPSE_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("requires disposable PostgreSQL database")
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	pool, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	pool.SetMaxOpenConns(1)
	exec := func(sql string, args ...any) {
		t.Helper()
		if err := db.Exec(sql, args...).Error; err != nil {
			t.Fatal(err)
		}
	}
	exec("SET search_path TO pg_temp")
	exec("CREATE TEMP TABLE users (id uuid PRIMARY KEY)")
	exec("CREATE TEMP TABLE messages (id uuid PRIMARY KEY, channel_id uuid, user_id uuid, created_at timestamptz, deleted_at timestamptz)")
	channel, user := uuid.New(), uuid.New()
	exec("INSERT INTO users VALUES (?)", user)
	stamp := time.Unix(1700000000, 123456000)
	// IDs 2, 3 and 4 tie across the page boundary. Insert out of order.
	for _, n := range []byte{4, 1, 5, 2, 3} {
		created := stamp
		if n == 1 {
			created = stamp.Add(-time.Second)
		}
		if n == 5 {
			created = stamp.Add(time.Second)
		}
		exec("INSERT INTO messages VALUES (?,?,?,?,NULL)", uuid.UUID{15: n}, channel, user, created)
	}
	membership := socketMembership{channelID: channel, userID: user}
	handler := NewMessageHandler(service.NewMessageService(db, repository.NewMessageRepository(), membership, nil))
	router := gin.New()
	router.GET("/:channelId/messages", func(c *gin.Context) { c.Set("userID", user) }, handler.HandleGetChannelMessages)
	page := func(before string, want ...byte) *dto.PaginatedMessages {
		t.Helper()
		rec := httptest.NewRecorder()
		path := "/" + channel.String() + "/messages?limit=3&before=" + url.QueryEscape(before)
		router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		var body struct{ Data *dto.PaginatedMessages }
		if rec.Code != 200 || json.Unmarshal(rec.Body.Bytes(), &body) != nil || body.Data == nil {
			t.Fatal(rec.Body.String())
		}
		if len(body.Data.Messages) != len(want) {
			t.Fatal(rec.Body.String())
		}
		for i, m := range body.Data.Messages {
			if m.ID != (uuid.UUID{15: want[i]}) || m.User == nil || m.User.ID != user {
				t.Fatal(rec.Body.String())
			}
		}
		return body.Data
	}
	first := page("", 3, 4, 5)
	if !first.HasMore || first.NextCursor == nil {
		t.Fatal("missing next cursor")
	}
	last := page(*first.NextCursor, 1, 2)
	if last.HasMore || last.NextCursor != nil {
		t.Fatal("unexpected next cursor")
	}
	page(stamp.UTC().Format(time.RFC3339Nano), 1)
	page(stamp.Add(-time.Second).UTC().Format(time.RFC3339Nano))
}
