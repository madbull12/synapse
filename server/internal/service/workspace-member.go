package service

import (
	"context"
	"server/internal/apperr"
	"server/internal/repository"

	"github.com/google/uuid"
)

type WorkspaceMemberService interface {
	RemoveMemberFromWorkspace(ctx context.Context, actorID uuid.UUID, workspaceId uuid.UUID, userID uuid.UUID) error
}

type ChannelRevoker interface {
	RevokeChannels(userID uuid.UUID, channelIDs []uuid.UUID)
}

type workspaceMemberService struct {
	repo    repository.WorkspaceMemberRepository
	sockets ChannelRevoker
}

func NewWorkspaceMemberService(repo repository.WorkspaceMemberRepository, sockets ChannelRevoker) WorkspaceMemberService {
	return &workspaceMemberService{repo: repo, sockets: sockets}
}

func (s *workspaceMemberService) RemoveMemberFromWorkspace(ctx context.Context, actorID, workspaceID, userID uuid.UUID) error {
	if actorID == userID {
		return apperr.BadRequest("SELF_REMOVAL_NOT_ALLOWED", "cannot remove yourself using this action; use leave workspace instead")
	}
	channels, err := s.repo.RemoveMember(ctx, workspaceID, actorID, userID, authorizeRemoval)
	if err != nil {
		return err
	}
	// The transaction committed. Finish revocation even if the HTTP caller disconnected.
	s.sockets.RevokeChannels(userID, channels)
	return nil
}

func authorizeRemoval(actor, target string) error {
	if actor == "owner" || (actor == "admin" && target == "member") {
		return nil
	}
	return apperr.Forbidden("UNAUTHORIZED", "You cannot remove this workspace member")
}
