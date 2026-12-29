# Synapse handoff

**Current lesson — Fix #4, automatic enrollment in #general.** A new invitee joined the workspace but could not read its general channel. Follow [mentorship mode](AGENTS.md). Leave files unchanged unless explicitly asked.

## Resume next session

> Walk me through Fix #4 in mentorship mode. Start with the invitation transaction, ask one question at a time and wait for my answer.

**First question** — If workspace membership succeeds but the public general channel is missing, what should happen to the membership and invitation status?

1. Trace [AcceptInvitationByToken](server/internal/service/workspace.go#L405). Existing members skip the workspace write to preserve their role. Both paths ensure channel membership before marking the invitation accepted.
2. Review [EnsureGeneralMembership](server/internal/repository/channel.go#L36). Explain the workspace, name and public type filters, then the composite conflict target that prevents duplicate memberships.
3. Review [the PostgreSQL test](server/internal/service/invitation_test.go). The Go suite and vet passed with disposable PostgreSQL 16. Tests covered rollback, workspace isolation, enrollment and repair without role changes. To rerun, set `SYNAPSE_TEST_DATABASE_URL` to a disposable database DSN and run `go test -count=1 ./...` from `server/`.
4. The original account still needs verification. No live data was changed. A fresh invitation can repair missing enrollment for an existing member. The original accepted token cannot be reused. This was tested at the service level only. Git does not sync local Docker data, so the Mac may need its own test accounts.

## Paused Fix #6 checkpoint

Chat history and DTO changes are in `7b076b7`. Resume when the user is ready.

> Continue Fix #6 in read-only mentorship mode. Inspect the actual response to GET /channels/{channelId}/messages in the browser Network panel. If unavailable, ask me for a redacted response from a populated channel. Ask one question at a time and wait for my answer.

**First question:** Looking at one returned message, which field tells us who sent it? Compare the response with the [client DTOs](client/src/features/chat/types/api.ts) before mapping history for display. The [Go page DTO](server/internal/dto/message.go) wraps model rows, so inspect the fields on a row as well as the pagination fields.

## Fix #6 progress and gaps

- [ChatPanel](client/src/features/chat/components/chat-panel.tsx) resolves the route’s channel name within the workspace. The existing [history hook](client/src/features/chat/hooks/use-channel-messages.ts) waits for an ID and caches the response under `["messages", channelId]`. The panel reads `data?.data.messages`. The new types describe individual messages and a page with `next_cursor` and `has_more`.
- [Workspace channels](client/src/features/channel/hooks/queries/use-channel.ts) switched from `useSuspenseQuery` to `useQuery` with a workspace ID guard and retries disabled. The user reported that repeated HTTP 200 channel requests stopped after the change. The cause remains unverified. The channel list tolerates missing data, but the panel can show “Channel not found” while channels load or when their request fails. Handle those states separately before declaring a channel missing.
- The panel handles history loading and errors but passes raw DTOs to [ChatMessageItem](client/src/features/chat/components/chat-message-item.tsx). Work out how to supply `sender`, `avatar`, `time` and `isAI`. “Today” is hardcoded and unused mock data remains. The send handler builds an unused object without posting or appending it.
- The [socket hook](client/src/hooks/use-channel-socket.ts) uses the same key but calls array methods on the entire response. Update the nested messages, preserve the wrapper and pagination, and deduplicate by ID. Consider an event arriving before history loads. The panel has yet to subscribe.
- No live history response, rendered history, persisted send or socket update was verified in this documentation pass. TypeScript and lint were not rerun. Keep Fix #8 integration separate until the user chooses to move on.

## Paused Fix #5 checkpoint

Pagination is implemented in `7cb0fe8`. Resume this exercise when requested.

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
