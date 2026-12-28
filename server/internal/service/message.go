package service

import (
	"context"
	"server/internal/apperr"
	"server/internal/dto"
	"server/internal/models"
	"server/internal/repository"
	"server/internal/websocket"
	"strings"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type MessageService interface {
	RequireChannelAccess(ctx context.Context, channelID, userID uuid.UUID) error
	SendMessage(ctx context.Context, channelID, userID uuid.UUID, content string) (*models.Message, error)
	GetChannelMessages(ctx context.Context, channelID, userID uuid.UUID, before *models.MessageCursor, limit int) (*dto.PaginatedMessages, error)
}

type messageService struct {
	db          *gorm.DB
	messageRepo repository.MessageRepository
	channelRepo repository.ChannelRepository
	wsHub       *websocket.Hub
}

func NewMessageService(db *gorm.DB, messageRepo repository.MessageRepository, channelRepo repository.ChannelRepository, wsHub *websocket.Hub) MessageService {
	return &messageService{
		db:          db,
		messageRepo: messageRepo,
		channelRepo: channelRepo,
		wsHub:       wsHub,
	}
}

func (s *messageService) RequireChannelAccess(ctx context.Context, channelID, userID uuid.UUID) error {
	isMember, err := s.channelRepo.IsUserInChannel(ctx, channelID, userID)
	if err != nil {
		return apperr.Internal(err)
	}
	if !isMember {
		return apperr.Forbidden("UNAUTHORIZED_CHANNEL_ACCESS", "You are not a member of this channel")
	}
	return nil
}

func (s *messageService) SendMessage(ctx context.Context, channelID, userID uuid.UUID, content string) (*models.Message, error) {
	if strings.TrimSpace(content) == "" {
		return nil, apperr.BadRequest("EMPTY_MESSAGE", "Message content cannot be empty")
	}

	if err := s.RequireChannelAccess(ctx, channelID, userID); err != nil {
		return nil, err
	}

	message := &models.Message{
		ID:        uuid.New(),
		ChannelID: &channelID,
		UserID:    userID,
		Content:   content,
	}

	if err := s.messageRepo.Create(ctx, s.db, message); err != nil {
		return nil, err
	}

	s.wsHub.Broadcast <- websocket.MessagePayload{
		ChannelID: channelID.String(),
		Event:     "new_message",
		Data:      message,
	}

	return message, nil
}

func (s *messageService) GetChannelMessages(ctx context.Context, channelID, userID uuid.UUID, before *models.MessageCursor, limit int) (*dto.PaginatedMessages, error) {
	if err := s.RequireChannelAccess(ctx, channelID, userID); err != nil {
		return nil, err
	}

	if limit <= 0 {
		limit = 50
	}
	if limit > 100 {
		limit = 100
	}
	fetchLimit := limit + 1
	messages, err := s.messageRepo.GetByChannelID(ctx, s.db, channelID, before, fetchLimit)
	if err != nil {
		return nil, err
	}

	hasMore := false
	if len(messages) > limit {
		hasMore = true
		messages = messages[:limit]
	}

	reverseMessages(messages)

	var nextCursor *string
	if hasMore {
		// After reversal the first message is the oldest one returned.
		cursor := dto.MessageCursorFor(messages[0])
		nextCursor = &cursor
	}

	return &dto.PaginatedMessages{
		Messages:   messages,
		NextCursor: nextCursor,
		HasMore:    hasMore,
	}, nil
}

func reverseMessages(messages []models.Message) {
	for i, j := 0, len(messages)-1; i < j; i, j = i+1, j-1 {
		messages[i], messages[j] = messages[j], messages[i]
	}
}
