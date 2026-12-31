package repository

import (
	"context"
	"server/internal/apperr"
	"server/internal/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type MessageRepository interface {
	Create(ctx context.Context, db *gorm.DB, message *models.Message) error
	GetByChannelID(ctx context.Context, db *gorm.DB, channelID uuid.UUID, before *models.MessageCursor, limit int) ([]models.Message, error)
}

type messageRepository struct{}

func NewMessageRepository() MessageRepository {
	return &messageRepository{}
}

func (r *messageRepository) Create(
    ctx context.Context,
    db *gorm.DB,
    message *models.Message,
) error {
    var user models.User

    if err := db.WithContext(ctx).
        Select("id", "name", "email", "created_at").
        First(&user, "id = ?", message.UserID).Error; err != nil {
        return apperr.Internal(err)
    }

    if err := db.WithContext(ctx).
        Create(message).Error; err != nil {
        return apperr.Internal(err)
    }

    message.User = &user

    return nil
}

func (r *messageRepository) GetByChannelID(ctx context.Context, db *gorm.DB, channelID uuid.UUID, before *models.MessageCursor, limit int) ([]models.Message, error) {
	var messages []models.Message
	query := db.WithContext(ctx).Where("channel_id = ?", channelID).
		Preload("User").
		Order("created_at DESC, id DESC").
		Limit(limit)

	if before != nil {
		if before.ID == nil {
			query = query.Where("created_at < ?", before.CreatedAt)
		} else {
			query = query.Where("(created_at, id) < (?, ?)", before.CreatedAt, *before.ID)
		}
	}

	if err := query.Find(&messages).Error; err != nil {
		return nil, apperr.Internal(err)
	}

	return messages, nil

}
