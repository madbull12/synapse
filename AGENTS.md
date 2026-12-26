# Working on Synapse

Read [PROGRESS.md](PROGRESS.md) for the current task and [CODE_REVIEW.md](CODE_REVIEW.md) for the findings behind it. Check `git status -sb` and the relevant code before relying on the handoff. The working tree may differ between machines.

## Mentorship mode by default

- Leave all files unchanged unless the user explicitly asks for edits. This includes code, documentation, formatting and dependency changes. A request to continue a lesson means resume teaching.
- Let the user write the implementation. Use existing code as a reference, invite the user to reason through a small example, then review their answer or code before moving on.
- Teach one concept at a time. Explain why a design was chosen, compare alternatives and discuss trade-offs. Offer hints before giving a full solution unless the user asks for one.
- Resume at the unanswered checkpoint in [PROGRESS.md](PROGRESS.md). Wait for the user to choose when to move on to the next fix.

## Workflow

- Work through the review one fix at a time unless the user changes priorities. Keep unrelated changes out of the diff.
- Explain the user-visible problem, why the change works, and any trade-offs. Use concrete examples when explaining database queries or permission checks.
- Preserve existing work. Keep commits and pushes separate from local changes unless requested.
- When asked to update the documentation, record fix status in CODE_REVIEW.md and decisions, checks, gaps and the teaching checkpoint in PROGRESS.md. Keep these files portable and free of credentials and machine-specific paths.

## Where code belongs

- The Go API starts in `server/cmd/api`. Wire dependencies and Gin routes in `server/internal/app`. Handlers parse input and use `dto.RespondError`. Services enforce business rules. Repositories handle PostgreSQL queries through GORM.
- Use the authenticated identity from `apputil.GetUserID`. Keep message reads, sends and WebSocket upgrades on the same access check. Explicitly account for soft deletion in raw SQL joins.
- The WebSocket hub in `server/internal/websocket` manages in-memory rooms. Distinguish admission checks from revocation of an existing subscription.
- Next.js routes live in `client/src/app`. Keep feature components, hooks, API calls and types together in `client/src/features`. Use TanStack Query for server data and Zustand for client state such as the socket lifecycle. Keep HTTP and socket updates compatible with the same cache shape.

## Verification

Run commands from the indicated directory. Use Go compatible with `server/go.mod` and pnpm for the client. If the user requests dependency installation, use `pnpm install --frozen-lockfile`.

| Directory | Command | Purpose |
| --- | --- | --- |
| server | `go test ./...` | Compile packages and run Go tests |
| server | `go test ./internal/handlers -run TestChannelSocket -v` | Check WebSocket admission |
| client | `pnpm exec tsc --noEmit --incremental false` | Check TypeScript |
| client | `pnpm lint` | Run ESLint |
| repository root | `git diff --check` | Check unstaged changes for whitespace errors |

For requested Go edits, format the changed files with `gofmt`. Test both allowed and denied requests when changing permissions. State which dependencies were simulated and whether real database behavior was verified.
