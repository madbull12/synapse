package dto

import (
	"server/internal/models"
	"strings"
	"time"

	"github.com/google/uuid"
)

type PaginatedMessages struct {
	Messages   []models.Message `json:"messages"`
	NextCursor *string          `json:"next_cursor"`
	HasMore    bool             `json:"has_more"`
}

type SendMessageRequest struct {
	Content string `json:"content" binding:"required"`
}

// ParseMessageCursor also accepts the original timestamp-only before parameter.
func ParseMessageCursor(raw string) (*models.MessageCursor, error) {
	stamp, id, hasID := strings.Cut(raw, ",")
	createdAt, err := time.Parse(time.RFC3339Nano, stamp)
	if err != nil {
		return nil, err
	}
	cursor := &models.MessageCursor{CreatedAt: createdAt}
	if hasID {
		parsed, err := uuid.Parse(id)
		if err != nil {
			return nil, err
		}
		cursor.ID = &parsed
	}
	return cursor, nil
}

func MessageCursorFor(m models.Message) string {
	return m.CreatedAt.UTC().Format(time.RFC3339Nano) + "," + m.ID.String()
}
