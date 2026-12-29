package repository

import (
	"context"
	"server/internal/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type ChannelRepository interface {
	CreateChannel(ctx context.Context, db *gorm.DB, channel *models.Channel) error
	AddChannelMember(ctx context.Context, db *gorm.DB, member *models.ChannelMember) error
	EnsureGeneralMembership(ctx context.Context, tx *gorm.DB, workspaceID, userID uuid.UUID) error
	IsUserInChannel(ctx context.Context, channelId uuid.UUID, userId uuid.UUID) (bool, error)
	GetWorkspaceChannels(ctx context.Context, workspaceId uuid.UUID) ([]*models.Channel, error)
}

type channelRepository struct {
	db *gorm.DB
}

func NewChannelRepository(db *gorm.DB) ChannelRepository {
	return &channelRepository{db: db}
}

func (r *channelRepository) CreateChannel(ctx context.Context, db *gorm.DB, channel *models.Channel) error {
	return db.WithContext(ctx).Create(channel).Error
}

func (r *channelRepository) AddChannelMember(ctx context.Context, db *gorm.DB, member *models.ChannelMember) error {
	return db.WithContext(ctx).Create(member).Error
}

func (r *channelRepository) EnsureGeneralMembership(ctx context.Context, tx *gorm.DB, workspaceID, userID uuid.UUID) error {
	var general models.Channel
	if err := tx.WithContext(ctx).Select("id").
		Where("workspace_id = ? AND name = ? AND type = ?", workspaceID, "general", models.ChannelTypePublic).
		Take(&general).Error; err != nil {
		return err
	}

	// An existing workspace member may already be enrolled. Preserve their join date.
	return tx.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "channel_id"}, {Name: "user_id"}},
		DoNothing: true,
	}).Create(&models.ChannelMember{ChannelID: general.ID, UserID: userID}).Error
}

func (r *channelRepository) IsUserInChannel(ctx context.Context, channelId uuid.UUID, userId uuid.UUID) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Table("channel_members").
		Joins("JOIN channels c ON c.id = channel_members.channel_id").
		Joins("JOIN workspaces w ON w.id = c.workspace_id AND w.deleted_at IS NULL").
		Joins("JOIN workspace_members wm ON wm.workspace_id = w.id AND wm.user_id = channel_members.user_id AND wm.deleted_at IS NULL").
		Where("channel_members.channel_id = ? AND channel_members.user_id = ?", channelId, userId).
		Count(&count).Error

	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *channelRepository) GetWorkspaceChannels(ctx context.Context, workspaceId uuid.UUID) ([]*models.Channel, error) {
	var channels []*models.Channel
	err := r.db.WithContext(ctx).Preload("Members").Where("workspace_id = ?", workspaceId).Find(&channels).Error
	if err != nil {
		return nil, err
	}
	return channels, nil
}
