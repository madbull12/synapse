# Synapse code review

Fixes #1, #2 and #5 are implemented. Fixes #4 and #6 are in progress. Fix #3 remains open. See [PROGRESS.md](PROGRESS.md) for the current lesson and verification details. The initial review of `d032f10` covered selected source paths and local checks. Follow-up tests used disposable PostgreSQL databases. Full browser-to-database and load tests remain outstanding.

The existing Go service and repository layers and feature-based Next.js client are worth keeping. The highest priority is enforcing workspace and channel boundaries consistently across HTTP, WebSocket subscriptions and membership changes.

## Access control

| Fix | Status | Finding and completion criteria |
| --- | --- | --- |
| 1. WebSocket admission | Implemented | The original route upgraded authenticated requests without checking membership. [ChannelSocket](server/internal/handlers/message.go) now calls the same [access check](server/internal/service/message.go) as reads and sends. The Fix #2 PostgreSQL test covers the [membership query](server/internal/repository/channel.go). |
| 2. Workspace removal | Implemented | [RemoveMember](server/internal/repository/workspace-member.go) locks roles and removes workspace and channel memberships in one transaction. After commit, the [hub](server/internal/websocket/hub.go) revokes the affected active and pending connections on this server. |
| 3. Private channel visibility | Open | [GetWorkspaceChannels](server/internal/repository/channel.go) loads all workspace channels and members. Filter private channels before returning metadata or member lists. Test a member and a nonmember of the same private channel. |
| 4. Public channel access | Partial | [Invitation acceptance](server/internal/service/workspace.go#L405) now enrolls recipients in the workspace's public #general channel in the same transaction. [PostgreSQL tests](server/internal/service/invitation_test.go) passed. Public channel creator enrollment and explicit joins for other public channels remain open. |

The chosen policy is automatic enrollment in #general only. Other public channels require an explicit join. The separate [direct-add endpoint](server/internal/handlers/workspace.go#L42) needs an actor permission check before extending enrollment to that path. No historical memberships were backfilled. Review the permissive origin check in [client.go](server/internal/websocket/client.go) separately before deployment.

## Messaging

| Fix | Status | Finding and completion criteria |
| --- | --- | --- |
| 5. History pagination | Implemented in `7cb0fe8` | [GetByChannelID](server/internal/repository/message.go) applies the cursor, ordering and limit before a single `Find`. The [PostgreSQL test](server/internal/handlers/message_history_test.go) confirms consecutive pages include every tied message exactly once. |
| 6. Query cache | In progress locally | [Message and page DTOs](client/src/features/chat/types/api.ts) are defined. ChatPanel resolves the channel name and queries history by ID. Verify the types against a live response. [The socket hook](client/src/hooks/use-channel-socket.ts) treats a paginated response as an array. Update only the nested messages, preserve pagination metadata and deduplicate by message ID. |
| 7. Socket lifecycle | Open | [The socket store](client/src/store/use-socket-store.ts) reconnects after intentional closure and uses a localhost URL. Configure the endpoint and ensure stale callbacks cannot reconnect after logout or a channel switch. |
| 8. Chat integration | Open | [ChatPanel](client/src/features/chat/components/chat-panel.tsx) passes raw history rows to the UI and discards the draft on send. Distinguish channel loading and errors from missing channels, map rows to display fields and connect persisted sends and live updates. Verify two clients see each message once and that history survives reload. |

## Build and maintenance

- **Fix #9.** Resolve the missing `workspaceMembers` prop in [workspace-header.tsx](client/src/features/workspace/components/workspace-header.tsx). Recheck TypeScript before building.
- **Fix #10.** Address ESLint findings, including untyped socket events. The initial run over `src` reported 13 errors and 29 warnings.
- **Fix #11.** Stop tracking the generated binary and build log under `server/tmp/`. Ignore future generated output while preserving local development files.

Add regression tests alongside each fix. Longer-term priorities include CI for Go, TypeScript and lint checks, explicit API response types and versioned database migrations.
