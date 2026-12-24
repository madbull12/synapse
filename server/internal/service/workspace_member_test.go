package service

import (
	"context"
	"os"
	"testing"

	"server/internal/apperr"
	"server/internal/models"
	"server/internal/repository"

	"github.com/google/uuid"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type recordedRevocation struct {
	user     uuid.UUID
	channels []uuid.UUID
	calls    int
}

func (r *recordedRevocation) RevokeChannels(user uuid.UUID, channels []uuid.UUID) {
	r.user, r.channels = user, channels
	r.calls++
}

func TestRemovalRoles(t *testing.T) {
	for _, tc := range []struct {
		actor, target string
		allowed       bool
	}{
		{"member", "member", false}, {"admin", "owner", false}, {"admin", "admin", false},
		{"admin", "member", true}, {"owner", "admin", true}, {"unknown", "member", false},
	} {
		if (authorizeRemoval(tc.actor, tc.target) == nil) != tc.allowed {
			t.Errorf("actor %s target %s", tc.actor, tc.target)
		}
	}
}

func TestRemoveMemberPostgres(t *testing.T) {
	dsn := os.Getenv("SYNAPSE_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set SYNAPSE_TEST_DATABASE_URL to a disposable PostgreSQL database")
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
	// Keep all fixtures on a single session with only temporary tables.
	pool.SetMaxOpenConns(1)
	exec := func(query string, args ...any) {
		t.Helper()
		if err := db.Exec(query, args...).Error; err != nil {
			t.Fatal(err)
		}
	}
	exec("SET search_path TO pg_temp")
	exec("CREATE TEMP TABLE workspaces(id uuid PRIMARY KEY, name text, slug text, logo_url text, owner_id uuid, created_at timestamptz, updated_at timestamptz, deleted_at timestamptz)")
	exec("CREATE TEMP TABLE channels(id uuid PRIMARY KEY, workspace_id uuid)")
	exec("CREATE TEMP TABLE workspace_members(id uuid PRIMARY KEY DEFAULT gen_random_uuid(), workspace_id uuid, user_id uuid, role text, joined_at timestamptz, deleted_at timestamptz)")
	exec("CREATE TEMP TABLE channel_members(channel_id uuid, user_id uuid)")
	w, other, actor, target, a, b, c := uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()
	exec("INSERT INTO workspaces(id) VALUES (?),(?)", w, other)
	exec("INSERT INTO channels VALUES (?,?),(?,?),(?,?)", a, w, b, w, c, other)
	exec("INSERT INTO workspace_members(workspace_id,user_id,role) VALUES (?,?,'owner'),(?,?,'member'),(?,?,'member')", w, actor, w, target, other, target)
	exec("INSERT INTO channel_members VALUES (?,?),(?,?),(?,?),(?,?)", a, target, b, target, c, target, a, actor)
	ctx := context.Background()
	repo := repository.NewWorkspaceMemberRepository(db)
	channels := repository.NewChannelRepository(db)
	sockets := &recordedRevocation{}
	svc := NewWorkspaceMemberService(repo, sockets)
	check := func(id, user uuid.UUID, want bool) {
		t.Helper()
		ok, err := channels.IsUserInChannel(ctx, id, user)
		if err != nil || ok != want {
			t.Fatalf("channel %s access %v, expected %v, err %v", id, ok, want, err)
		}
	}
	mustCode := func(err error, code string) {
		t.Helper()
		if e, ok := err.(*apperr.AppError); !ok || e.Code != code {
			t.Fatalf("want %s, got %v", code, err)
		}
	}
	mustCode(svc.RemoveMemberFromWorkspace(ctx, target, w, actor), "UNAUTHORIZED")
	mustCode(svc.RemoveMemberFromWorkspace(ctx, actor, w, actor), "SELF_REMOVAL_NOT_ALLOWED")
	// Fail the second write after the channel memberships have been deleted.
	exec("ALTER TABLE workspace_members ADD CONSTRAINT force_rollback CHECK (deleted_at IS NULL)")
	mustCode(svc.RemoveMemberFromWorkspace(ctx, actor, w, target), "INTERNAL_ERROR")
	check(a, target, true)
	check(b, target, true)
	if sockets.calls != 0 {
		t.Fatal("revoked before commit")
	}
	exec("ALTER TABLE workspace_members DROP CONSTRAINT force_rollback")
	if err := svc.RemoveMemberFromWorkspace(ctx, actor, w, target); err != nil {
		t.Fatal(err)
	}
	if sockets.calls != 1 || sockets.user != target || len(sockets.channels) != 2 {
		t.Fatalf("wrong revocation: %+v", sockets)
	}
	for _, id := range sockets.channels {
		if id != a && id != b {
			t.Fatal("unexpected room")
		}
	}
	check(a, actor, true)
	check(c, target, true)
	if ok, err := repo.IsUserInWorkspace(ctx, w, target); err != nil || ok {
		t.Fatalf("workspace membership: %v %v", ok, err)
	}
	workspaces := repository.NewWorkspaceRepository(db)
	_, err = workspaces.GetByIdAndUser(ctx, db, w, target)
	mustCode(err, "NOT_FOUND")
	messages := NewMessageService(db, nil, channels, nil)
	mustCode(messages.RequireChannelAccess(ctx, a, target), "UNAUTHORIZED_CHANNEL_ACCESS")
	_, err = messages.SendMessage(ctx, a, target, "test")
	mustCode(err, "UNAUTHORIZED_CHANNEL_ACCESS")
	_, err = messages.GetChannelMessages(ctx, a, target, nil, 10)
	mustCode(err, "UNAUTHORIZED_CHANNEL_ACCESS")
	if err := workspaces.AddMember(ctx, db, &models.WorkspaceMember{WorkspaceID: w, UserID: target}); err != nil {
		t.Fatal(err)
	}
	if ok, err := repo.IsUserInWorkspace(ctx, w, target); err != nil || !ok {
		t.Fatalf("rejoin: %v %v", ok, err)
	}
	check(a, target, false)
	check(b, target, false)
	check(c, target, true)
}
