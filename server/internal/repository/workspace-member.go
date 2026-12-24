package repository

import (
	"context"
	"errors"
	"server/internal/apperr"
	"server/internal/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type WorkspaceMemberRepository interface {
	GetMemberRole(ctx context.Context, workspaceId uuid.UUID, userId uuid.UUID) (string, error)
	IsUserInWorkspace(ctx context.Context, workspaceId uuid.UUID, userId uuid.UUID) (bool, error)
	RemoveMember(ctx context.Context, workspaceID, actorID, userID uuid.UUID, authorize func(actorRole, targetRole string) error) ([]uuid.UUID, error)
}

type workspaceMemberRepository struct {
	db *gorm.DB
}

func NewWorkspaceMemberRepository(db *gorm.DB) WorkspaceMemberRepository {
	return &workspaceMemberRepository{db: db}
}

func (r *workspaceMemberRepository) GetMemberRole(ctx context.Context, workspaceId uuid.UUID, userId uuid.UUID) (string, error) {
	var member models.WorkspaceMember
	err := r.db.WithContext(ctx).
		Where("workspace_id = ? AND user_id = ?", workspaceId, userId).
		First(&member).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", apperr.NotFound("MEMBER_NOT_FOUND", "Workspace member not found")
		}
		return "", err
	}
	return member.Role, nil
}

func (r *workspaceMemberRepository) IsUserInWorkspace(ctx context.Context, workspaceId uuid.UUID, userId uuid.UUID) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&models.WorkspaceMember{}).
		Where("workspace_id = ? AND user_id = ?", workspaceId, userId).
		Count(&count).Error

	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *workspaceMemberRepository) RemoveMember(ctx context.Context, workspaceID, actorID, userID uuid.UUID, authorize func(string, string) error) ([]uuid.UUID, error) {
	var channels []uuid.UUID
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Lock both roles in a stable order so a concurrent removal cannot invalidate the decision.
		var members []models.WorkspaceMember
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("workspace_id = ? AND user_id IN ?", workspaceID, []uuid.UUID{actorID, userID}).
			Order("user_id").Find(&members).Error; err != nil {
			return err
		}
		roles := make(map[uuid.UUID]string)
		for _, m := range members {
			roles[m.UserID] = m.Role
		}
		if len(roles) != 2 {
			return apperr.NotFound("MEMBER_NOT_FOUND", "Workspace member not found")
		}
		if err := authorize(roles[actorID], roles[userID]); err != nil {
			return err
		}

		// Include every room in the workspace, even if a channel membership was already deleted.
		if err := tx.Model(&models.Channel{}).Where("workspace_id = ?", workspaceID).Pluck("id", &channels).Error; err != nil {
			return err
		}
		if len(channels) > 0 {
			if err := tx.Where("user_id = ? AND channel_id IN ?", userID, channels).Delete(&models.ChannelMember{}).Error; err != nil {
				return err
			}
		}
		result := tx.Where("workspace_id = ? AND user_id = ?", workspaceID, userID).Delete(&models.WorkspaceMember{})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return apperr.NotFound("MEMBER_NOT_FOUND", "Workspace member not found")
		}
		return nil
	})
	if err != nil {
		var appErr *apperr.AppError
		if errors.As(err, &appErr) {
			return nil, appErr
		}
		return nil, apperr.Internal(err)
	}
	return channels, nil
}
