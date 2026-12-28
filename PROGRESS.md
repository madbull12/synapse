# Synapse handoff

**Current lesson — Fix #5, chat history pagination.** The implementation is in `7cb0fe8`. Review it together in [mentorship mode](AGENTS.md). Leave files unchanged unless explicitly asked. The user paused the Fix #2 walkthrough to focus on chat.

## Resume on another computer

After pulling the branch, start a fresh chat with this prompt.

> Continue our Fix #5 mentorship session from PROGRESS.md. Start with the tied timestamps exercise. Ask one question at a time and let me answer before explaining the code.

## Unanswered checkpoint

We've covered why `Find()` executes the query, why `Limit()` must come first, and why the service reverses the newest rows for chronological display. Start with this example using numeric IDs as stand-ins for UUIDs.

| ID | Time |
| --- | --- |
| 105 | 10:03 |
| 104 | 10:02 |
| 103 | 10:02 |
| 102 | 10:02 |
| 101 | 10:01 |

The first query returns 105, 104 and 103. **If the next query uses only `created_at < 10:02`, what happens to message 102?** Wait for the answer. Then ask the learner to predict the next page using the pair `(10:02, 103)`.

## Fix #5 walkthrough

1. Trace the [repository query](server/internal/repository/message.go#L31). Compare `ORDER BY created_at DESC, id DESC` with `(created_at, id) < (?, ?)`. The UUID breaks ties consistently without implying send order.
2. Follow the [service](server/internal/service/message.go#L79) through fetching one extra row, trimming it, reversing the page and building the cursor from the oldest returned message.
3. Trace [cursor formatting and parsing](server/internal/dto/message.go) through the [HTTP handler](server/internal/handlers/message.go#L77). Send the complete `next_cursor` string back as `before`. A timestamp alone remains accepted but cannot distinguish ties. The last page has `has_more: false` and `next_cursor: null`.
4. Review the [cursor tests](server/internal/dto/message_test.go) and [history test](server/internal/handlers/message_history_test.go). Predict each page before reading the assertions.

### Verification recorded for Fix #5

The Go suite and `go vet ./...` passed during implementation. The history test used a real PostgreSQL 16 container with temporary tables and simulated membership. It covered tied timestamps across pages, user preloading, the final page, timestamp-only requests and empty results. To repeat it, set `SYNAPSE_TEST_DATABASE_URL` to a disposable PostgreSQL DSN and run `go test -count=1 ./...` from `server/`. The database tests skip without that variable.

When the user is ready, the next chat topic is [Fix #6](CODE_REVIEW.md), matching frontend message types and the query cache to the API. Wait for the user to choose before starting it.

## Paused Fix #2 checkpoint

Resume here only if the user returns to [RemoveMember](server/internal/repository/workspace-member.go#L56) and its [service caller](server/internal/service/workspace-member.go).

We've covered the `RemoveMember` signature, actor and target IDs, higher-order functions, the authorization callback, the risk of stale permission checks and why the repository returns workspace channel IDs. All three questions below are still open. Ask one at a time.

```go
func calculate(a, b int, operation func(int, int) int) int {
    return operation(a, b)
}

func add(a, b int) int      { return a + b }
func multiply(a, b int) int { return a * b }
```

1. What do `fmt.Println(calculate(5, 3, add))` and `fmt.Println(calculate(5, 3, multiply))` print?
2. Why would `fmt.Println(calculate(5, 3, add(5, 3)))` fail to compile?
3. Why does the service pass `authorizeRemoval` to the repository instead of calling it before `RemoveMember`?

After reviewing the answers, resume at [lines 57–58](server/internal/repository/workspace-member.go#L57). Start with why `var channels []uuid.UUID` is declared outside the transaction closure. Then cover variable scope, how GORM commits or rolls back, and why queries inside the transaction use `tx` instead of `r.db`. Cover row locking next.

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

## Open access-control follow-ups

Fix #3. Filter private channels and their member lists in GetWorkspaceChannels using the authenticated user. Test two active workspace members with different private channel memberships. Leave the public channel policy for Fix #4.
