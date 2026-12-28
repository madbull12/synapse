package dto

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"server/internal/models"
)

func TestMessageCursor(t *testing.T) {
	m := models.Message{ID: uuid.New(), CreatedAt: time.Unix(123, 123456000)}
	cursor, err := ParseMessageCursor(MessageCursorFor(m))
	if err != nil || cursor.ID == nil || *cursor.ID != m.ID || !cursor.CreatedAt.Equal(m.CreatedAt) {
		t.Fatalf("round trip: %v %v", cursor, err)
	}
	stamp := m.CreatedAt.UTC().Format(time.RFC3339Nano)
	legacy, err := ParseMessageCursor(stamp)
	if err != nil || legacy.ID != nil || !legacy.CreatedAt.Equal(m.CreatedAt) {
		t.Fatalf("legacy timestamp: %v %v", legacy, err)
	}
	for _, bad := range []string{"invalid", stamp + ",", stamp + ",invalid"} {
		if _, err := ParseMessageCursor(bad); err == nil {
			t.Errorf("accepted %q", bad)
		}
	}
}
