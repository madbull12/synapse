# Synapse handoff

**Next task — Fix #2, workspace member removal and access revocation.** Work through [the review](CODE_REVIEW.md) one issue at a time. Follow [AGENTS.md](AGENTS.md) for project conventions and commands.

## Resume on another computer

After pulling the branch, check that `server/internal/handlers/message_test.go` exists and run `go test ./internal/handlers -run TestChannelSocket -v` from `server/`. Expect six passing cases. If the test is absent, check whether the Fix #1 changes were included in the branch before building on them.

Suggested prompt for a fresh chat:

> Read AGENTS.md, CODE_REVIEW.md and PROGRESS.md. Verify the current code, then implement Fix #2 only. Explain the design decisions, run the relevant tests and update the handoff.

## Fix #1 completed locally

The original baseline was `d032f10`. The following changes were in the working tree when this handoff was written. Include all five files along with the three Markdown files when transferring the work through Git.

| File | Decision |
| --- | --- |
| [app.go](server/internal/app/app.go) | Keep the authenticated route group and delegate the upgrade to the message handler. |
| [handlers/message.go](server/internal/handlers/message.go) | Read the authenticated identity, parse the channel UUID and check access before upgrading. Use canonical UUID strings for room registration. |
| [service/message.go](server/internal/service/message.go) | Share `RequireChannelAccess` across message history, sends and new connections so their rules stay consistent. |
| [repository/channel.go](server/internal/repository/channel.go) | Join channel membership to the channel, active workspace and active membership for the same user. A leftover channel row alone cannot authorize a removed user. |
| [handlers/message_test.go](server/internal/handlers/message_test.go) | Exercise real local WebSocket handshakes with an injected identity and stubbed repository. |

### Verification recorded after Fix #1

`go test ./...` passed. The six cases covered missing identity (401), malformed channel ID (400), nonmember (403), different channel (403), lookup failure (500) and successful registration (101). Other packages had no tests. JWT processing, real PostgreSQL joins and live revocation were outside these tests. The frontend checks in the review predate this backend change.

## Fix #2 implementation notes

Start with [the removal service](server/internal/service/workspace-member.go), [membership repository](server/internal/repository/workspace-member.go) and [hub](server/internal/websocket/hub.go). The admission check runs when a socket opens. Removing a member later does not cause the hub to recheck existing subscriptions.

1. Preserve the existing actor and target role checks. In one database transaction, remove the target user's channel memberships for this workspace and soft-delete their workspace membership. Roll back both changes on failure.
2. After commit, revoke all affected connections for that user. Keep other users and other workspaces connected. Account for a connection that passed authorization just before removal and registers just after it.
3. Test denied removal, rollback, multiple tabs, concurrent registration, unrelated workspaces and rejoining. Confirm that rejoining does not restore stale private channel membership.
4. Verify new reads, sends and subscriptions are denied after removal. Use a disposable PostgreSQL test database for the joins and transaction if available. Record any remaining verification gaps here.
