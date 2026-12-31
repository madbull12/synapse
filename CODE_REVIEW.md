# Synapse code review

The next access-control issue is **Fix #3**. Real-time messaging landed in `621c3d73`. The user reported successful chat delivery. Automated multi-client and failure testing remain open. See [PROGRESS.md](PROGRESS.md) for verification history and [ROADMAP.md](ROADMAP.md) for the milestone plan. The initial review covered selected paths at `d032f10`.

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
| 6. Query cache | Implemented, race testing open | [HTTP sends](client/src/features/chat/queries/use-send-message.ts) and [socket events](client/src/features/chat/hooks/use-channel-socket.ts) share [appendMessage](client/src/features/chat/queries/message-cache.ts). It guards channel IDs, deduplicates by message ID and preserves the page envelope. Test a delayed history response overwriting a concurrent event and reconcile gaps longer than one page. |
| 7. Socket lifecycle | Implemented, verification open | The [store](client/src/store/use-socket-store.ts) derives the endpoint from API configuration, handles batched frames and guards stale callbacks. Verify reconnect backoff, intentional closure, logout and rapid channel switches. Confirm old channels cannot deliver into the active view. |
| 8. Chat integration | Working in manual use | [ChatPanel](client/src/features/chat/components/chat-panel.tsx) maps history, sends via mutation and subscribes after history loads. [Create](server/internal/repository/message.go) attaches the sender. Test two clients, both HTTP/socket arrival orders, failed drafts and reload persistence. Limit sender fields to those the UI needs. |

## Build and maintenance

- **Fix #9.** Resolve the missing `workspaceMembers` prop in [workspace-header.tsx](client/src/features/workspace/components/workspace-header.tsx). Recheck TypeScript before building.
- **Fix #10.** Latest client lint run reported 8 errors and 25 warnings. The initial run over `src` reported 13 errors and 29 warnings.
- **Fix #11.** Stop tracking the generated binary and build log under `server/tmp/`. Ignore future generated output while preserving local development files.

Add regression tests alongside each fix. Longer-term priorities include CI for Go, TypeScript and lint checks, explicit API response types and versioned database migrations.
