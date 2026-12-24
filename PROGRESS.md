# Synapse handoff

**Next task — Fix #3, private channel visibility.** Work through [the review](CODE_REVIEW.md) one issue at a time. Follow [AGENTS.md](AGENTS.md) for project conventions and commands.

## Resume on another computer

After pulling the branch, check that `server/internal/handlers/message_test.go` exists and run `go test ./internal/handlers -run TestChannelSocket -v` from `server/`. Expect six passing cases. If the test is absent, check whether the Fix #1 changes were included in the branch before building on them.

Suggested prompt for a fresh chat:

> Read AGENTS.md, CODE_REVIEW.md and PROGRESS.md. Verify the current code, then implement Fix #3 only. Explain the design decisions, run the relevant tests and update the handoff.

## Fix #1 completed locally

The original baseline was `d032f10`. Fix #1 is included in 9b82027.

| File | Decision |
| --- | --- |
| [app.go](server/internal/app/app.go) | Keep the authenticated route group and delegate the upgrade to the message handler. |
| [handlers/message.go](server/internal/handlers/message.go) | Read the authenticated identity, parse the channel UUID and check access before upgrading. Use canonical UUID strings for room registration. |
| [service/message.go](server/internal/service/message.go) | Share `RequireChannelAccess` across message history, sends and new connections so their rules stay consistent. |
| [repository/channel.go](server/internal/repository/channel.go) | Join channel membership to the channel, active workspace and active membership for the same user. A leftover channel row alone cannot authorize a removed user. |
| [handlers/message_test.go](server/internal/handlers/message_test.go) | Exercise real local WebSocket handshakes with an injected identity and stubbed repository. |

### Verification recorded after Fix #1

`go test ./...` passed. The six cases covered missing identity (401), malformed channel ID (400), nonmember (403), different channel (403), lookup failure (500) and successful registration (101). Other packages had no tests. JWT processing, real PostgreSQL joins and live revocation were outside these tests. The frontend checks in the review predate this backend change.

## Fix #2 completed locally

- [Removal policy](server/internal/service/workspace-member.go) rejects self-removal, permits owners to remove others and permits admins to remove ordinary members. The [repository](server/internal/repository/workspace-member.go) locks both active membership rows in user ID order before applying the policy. It deletes channel memberships only in the selected workspace and soft-deletes the workspace membership in one transaction. Workspace lookups exclude soft-deleted memberships.
- After commit, the service sends that user's affected channel IDs to the [hub](server/internal/websocket/hub.go). A handshake is tracked before authorization and cannot register after revocation. Every matching tab is disconnected. A rollback leaves connections intact.
- The hub handles one API process. Multiple replicas would require sharing revocations. Removal cleans up memberships going forward. Historical stale rows from earlier removals have not been backfilled.

### Verification

The Go suite passed with PostgreSQL 16 in a disposable container. To repeat the [database test](server/internal/service/workspace_member_test.go), set SYNAPSE_TEST_DATABASE_URL to a disposable PostgreSQL DSN and run go test -count=1 ./... from server. Without that variable the database test skips. It uses temporary tables and a recording socket substitute to check permissions, rollback, reads, sends, rejoining and workspace isolation. [Socket tests](server/internal/websocket/hub_test.go) use real local connections and simulate a paused handshake. Handler and socket tests passed 20 consecutive runs. Go vet passed. No full browser-to-database session or multi-server test was run.

## Next step

Fix #3. Filter private channels and their member lists in GetWorkspaceChannels using the authenticated user. Test two active workspace members with different private channel memberships. Leave the public channel policy for Fix #4.
