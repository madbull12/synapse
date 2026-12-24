package repository

import (
	"context"
	"errors"
	"server/internal/apperr"
	"server/internal/models"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type WorkspaceRepository interface {
	Create(ctx context.Context, db *gorm.DB, workspace *models.Workspace) error
	GetByUserId(ctx context.Context, userId uuid.UUID) ([]*models.Workspace, error)
	GetByIdAndUser(ctx context.Context,db *gorm.DB, workspaceId uuid.UUID, userId uuid.UUID) (*models.Workspace, error)
	AddMember(ctx context.Context, db *gorm.DB, member *models.WorkspaceMember) error
	CreateInvitation(ctx context.Context, db *gorm.DB, invite *models.WorkspaceInvitation) error
	FindInvitationByID(ctx context.Context, db *gorm.DB, id uuid.UUID) (*models.WorkspaceInvitation, error)
	UpdateInvitationStatus(ctx context.Context, db *gorm.DB, id uuid.UUID, status models.InvitationStatus) error
	FindInvitationByToken(ctx context.Context, tx *gorm.DB, token string) (*models.WorkspaceInvitation, error)
	GetWorkspaceName(ctx context.Context, workspaceID uuid.UUID) (string, error)
	UpdateWorkspace(ctx context.Context, db *gorm.DB, workspace *models.Workspace) error
}

type workspaceRepository struct {
	db *gorm.DB
}

func NewWorkspaceRepository(db *gorm.DB) WorkspaceRepository {
	return &workspaceRepository{db: db}
}

func (r *workspaceRepository) Create(ctx context.Context, db *gorm.DB, workspace *models.Workspace) error {
	return db.WithContext(ctx).Create(workspace).Error
}

func (r *workspaceRepository) CreateInvitation(ctx context.Context, db *gorm.DB, invite *models.WorkspaceInvitation) error {
	return db.WithContext(ctx).Create(invite).Error
}

func (r *workspaceRepository) FindInvitationByID(ctx context.Context, db *gorm.DB, id uuid.UUID) (*models.WorkspaceInvitation, error) {
	var invite models.WorkspaceInvitation
	err := db.WithContext(ctx).Preload("Workspace").First(&invite, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &invite, nil
}

func (r *workspaceRepository) UpdateInvitationStatus(ctx context.Context, db *gorm.DB, id uuid.UUID, status models.InvitationStatus) error {
	return db.WithContext(ctx).Model(&models.WorkspaceInvitation{}).Where("id = ?", id).Update("status", status).Error
}

func (r *workspaceRepository) AddMember(ctx context.Context, db *gorm.DB, member *models.WorkspaceMember) error {
    if member.Role == "" {
        member.Role = "member"
    }
    if member.JoinedAt.IsZero() {
        member.JoinedAt = time.Now()
    }

    var existing models.WorkspaceMember

    err := db.WithContext(ctx).
        Unscoped().
        Where("workspace_id = ? AND user_id = ?", member.WorkspaceID, member.UserID).
        First(&existing).Error

    if err != nil {
        if errors.Is(err, gorm.ErrRecordNotFound) {
            return db.WithContext(ctx).Create(member).Error
        }
        return apperr.Internal(err)
    }

    // Force-clear deleted_at and update role/joined_at
    return db.WithContext(ctx).
        Unscoped().
        Model(&existing).
        Updates(map[string]interface{}{
            "deleted_at": nil,
            "role":       member.Role,
            "joined_at":  member.JoinedAt,
        }).Error
}

func (r *workspaceRepository) GetByUserId(ctx context.Context, userId uuid.UUID) ([]*models.Workspace, error) {
	var workspaces []*models.Workspace

	err := r.db.WithContext(ctx).
		Preload("Members.User").
		Preload("Owner").
		Table("workspaces").
		Select("workspaces.*").
		Joins("JOIN workspace_members ON workspace_members.workspace_id = workspaces.id").
		Where("workspace_members.user_id = ? AND workspace_members.deleted_at IS NULL", userId).
		Find(&workspaces).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperr.NotFound("NOT_FOUND","workspace not found")
		}
        return nil, apperr.Internal(err)
    }

	return workspaces, nil
}

func (r *workspaceRepository) GetByIdAndUser(ctx context.Context, db *gorm.DB, workspaceId uuid.UUID, userId uuid.UUID) (*models.Workspace, error) {
    var workspace models.Workspace

    err := db.WithContext(ctx).
        Preload("Members.User").
        Preload("Owner").
        Joins("JOIN workspace_members ON workspace_members.workspace_id = workspaces.id").
        Where("workspaces.id = ? AND workspace_members.user_id = ? AND workspace_members.deleted_at IS NULL", workspaceId, userId).
        First(&workspace).Error

    if err != nil {
        if errors.Is(err, gorm.ErrRecordNotFound) {
        	return nil, apperr.NotFound("NOT_FOUND","workspace not found")

        }
        return nil, apperr.Internal(err)
    }

    return &workspace, nil
}

func (r *workspaceRepository) FindInvitationByToken(ctx context.Context, tx *gorm.DB, token string) (*models.WorkspaceInvitation, error) {
	var invite models.WorkspaceInvitation

	db := r.db
	if tx != nil {
		db = tx
	}

	err := db.WithContext(ctx).Where("token = ?", token).First(&invite).Error
	if err != nil {
		return nil, err
	}

	return &invite, nil
}

func (r *workspaceRepository) GetWorkspaceName(ctx context.Context, workspaceID uuid.UUID) (string, error) {
	var workspace models.Workspace

	err := r.db.WithContext(ctx).
		Select("name").
		Where("id = ?", workspaceID).
		First(&workspace).Error

	if err != nil {
		return "", err
	}

	return workspace.Name, nil
}


func (r *workspaceRepository) UpdateWorkspace(ctx context.Context, db *gorm.DB, workspace *models.Workspace) error {
    result := db.WithContext(ctx).Save(workspace)
    if result.Error != nil {
        return apperr.Internal(result.Error)
    }

    if result.RowsAffected == 0 {
        return apperr.NotFound("NOT_FOUND", "Workspace can't be found")
    }

    return nil
}
