package service

import (
	"context"
	"os"
	"testing"

	"server/internal/apputil"
	"server/internal/models"
	"server/internal/repository"

	"github.com/google/uuid"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestInvitationGeneralMembershipPostgres(t *testing.T) {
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

	// Share one PostgreSQL session across all repositories. Acceptance uses a savepoint.
	tx := db.Begin()
	if tx.Error != nil {
		t.Fatal(tx.Error)
	}
	defer tx.Rollback()
	exec := func(query string, args ...any) {
		t.Helper()
		if err := tx.Exec(query, args...).Error; err != nil {
			t.Fatal(err)
		}
	}
	exec("SET LOCAL search_path TO pg_temp")
	exec("CREATE TEMP TABLE users (id uuid PRIMARY KEY, email text)")
	exec("CREATE TEMP TABLE workspaces (id uuid PRIMARY KEY, deleted_at timestamptz)")
	exec("CREATE TEMP TABLE workspace_invitations (id uuid PRIMARY KEY DEFAULT gen_random_uuid(), workspace_id uuid, email text, role text, token text, status text, expires_at timestamptz)")
	exec("CREATE TEMP TABLE workspace_members (id uuid PRIMARY KEY DEFAULT gen_random_uuid(), workspace_id uuid, user_id uuid, role text, joined_at timestamptz, deleted_at timestamptz)")
	exec("CREATE TEMP TABLE channels (id uuid PRIMARY KEY, workspace_id uuid, name text, type text)")
	exec("CREATE TEMP TABLE channel_members (channel_id uuid, user_id uuid, joined_at timestamptz DEFAULT now(), PRIMARY KEY(channel_id,user_id))")

	ctx := context.Background()
	w, other, user, general := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	exec("INSERT INTO users VALUES (?, 'person@example.test')", user)
	exec("INSERT INTO workspaces(id) VALUES (?), (?)", w, other)
	exec("INSERT INTO channels VALUES (?,?,'general','PUBLIC'), (?,?,'other','PUBLIC'), (?,?,'general','PRIVATE')", uuid.New(), other, uuid.New(), w, general, w)
	invite := func(token string) {
		t.Helper()
		exec("INSERT INTO workspace_invitations(workspace_id,email,role,token,status,expires_at) VALUES (?, 'person@example.test','member',?,'PENDING',now()+interval '1 day')", w, apputil.HashToken(token))
	}
	channels := repository.NewChannelRepository(tx)
	members := repository.NewWorkspaceMemberRepository(tx)
	svc := NewWorkspaceService(tx, repository.NewWorkspaceRepository(tx), channels, repository.NewAuthRepository(tx), members)
	check := func(token string, status models.InvitationStatus, count int64) {
		t.Helper()
		var invitation models.WorkspaceInvitation
		if err := tx.Where("token = ?", apputil.HashToken(token)).First(&invitation).Error; err != nil || invitation.Status != status {
			t.Fatalf("status %s, want %s: %v", invitation.Status, status, err)
		}
		var got int64
		if err := tx.Model(&models.ChannelMember{}).Count(&got).Error; err != nil || got != count {
			t.Fatalf("memberships %d, want %d: %v", got, count, err)
		}
	}
	invite("first")
	if err := svc.AcceptInvitationByToken(ctx, "first", user); err == nil {
		t.Fatal("accepted without public general")
	}
	check("first", models.InvitePending, 0)
	if ok, err := members.IsUserInWorkspace(ctx, w, user); err != nil || ok {
		t.Fatalf("workspace join did not roll back: %v", err)
	}

	exec("UPDATE channels SET type='PUBLIC' WHERE id=?", general)
	if err := svc.AcceptInvitationByToken(ctx, "first", user); err != nil {
		t.Fatal(err)
	}
	check("first", models.InviteAccepted, 1)
	if ok, err := channels.IsUserInChannel(ctx, general, user); err != nil || !ok {
		t.Fatalf("missing general access: %v", err)
	}

	exec("UPDATE workspace_members SET role='admin' WHERE user_id=?", user)
	exec("DELETE FROM channel_members WHERE user_id=?", user)
	for _, token := range []string{"repair", "already-enrolled"} {
		invite(token)
		if err := svc.AcceptInvitationByToken(ctx, token, user); err != nil {
			t.Fatal(err)
		}
		check(token, models.InviteAccepted, 1)
		if role, err := members.GetMemberRole(ctx, w, user); err != nil || role != "admin" {
			t.Fatalf("existing role %s: %v", role, err)
		}
	}
}
