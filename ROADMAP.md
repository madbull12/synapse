# Synapse engineering roadmap

Build a workspace chat product that stays correct as users, message volume and server count grow. Use the [system design roadmap](https://roadmap.sh/system-design) as a learning guide. Each milestone pairs a product change with an experiment that can show whether the design works.

[PROGRESS.md](PROGRESS.md) records the next session and verification history. [CODE_REVIEW.md](CODE_REVIEW.md) tracks specific defects and acceptance criteria.

## Starting point

Next.js sends messages over HTTP. The Go API checks membership, persists messages in PostgreSQL and broadcasts through an in-memory WebSocket hub. TanStack Query reconciles HTTP and socket deliveries by message ID. Each Go process knows only its own connections.

Keep the Go application as a modular monolith while one deployment meets the workload. Introduce workers, replicas or separate services when measurements or failure isolation justify operating them. The technologies below are candidates.

## First four milestones

### M1 · Channel access and membership — next

**Start with Fix #3.** Two people can belong to the same workspace while only one belongs to a private channel. Today both can discover its name and member list.

- Scope the channel list to the authenticated user. Preserve public discovery. Test private metadata with two members and a removed user.
- Finish Fix #4. Enroll creators, keep automatic invitation enrollment limited to `#general`, and support explicit joins and leaves elsewhere. Define who can invite or remove private members.
- Test each transition across discovery, history, sends and socket admission. Verify removal also closes existing connections and prevents a pending handshake from rejoining.

**Exit check** — Run the access matrix against disposable PostgreSQL and live sockets. Confirm a private channel leaves no metadata in an unauthorized response, even with stale membership rows.

### M2 · Messaging completeness

- Load older pages with the existing composite cursor. Preserve scroll position when prepending and deduplicate across pages, sends and socket events.
- Add edit and delete permissions, unread counts backed by per-user read cursors, and direct conversations with explicit participants.
- Separate delivery deduplication from request idempotency. Give a retried send a stable client request ID so a lost HTTP response cannot create a second database row.

**Exit check** — With two clients, race a live send against a history refetch, disconnect one client, send more than one page and reconnect. Compare message IDs and order with PostgreSQL. Repeat a send after simulating a lost response. Verify edits, deletions and unread counts after reload.

### M3 · Database performance and observability

- Add versioned migrations, repeatable seed data and CI checks for Go, TypeScript and lint. Start structured logs and request IDs early. Trace persistence and delivery separately.
- Seed one million messages in a disposable database with both quiet and busy channels. Use `EXPLAIN (ANALYZE, BUFFERS)` on recent and deep history pages. Compare plans before and after a candidate composite index. Measure insert cost too.
- Exercise the API with k6 or an equivalent harness. Record latency percentiles, errors, connection pool waits, CPU, memory and slow consumers. Compare one change per run.

**Exit check** — Publish a reproducible single-instance baseline with hardware, dataset, workload, duration and query plans. Use it to decide whether pooling, indexing, replicas or partitioning merit more work.

### M4 · Distributed real-time delivery

Run two Go instances behind a load balancer. Pin Alice to A and Bob to B. Reproduce the missing live event before introducing a cross-instance transport.

- Evaluate Redis Pub/Sub for live fan-out. Keep durable history in PostgreSQL and reconcile gaps after reconnect. Test duplicate events and slow consumers.
- Propagate membership revocations across instances. Define how a node that misses a revocation stops serving stale subscriptions. A history refresh alone cannot revoke a live connection.
- Use expiring presence records and short-lived typing events. Compare rate limits per user and per workspace under burst traffic.

**Exit check** — Verify cross-instance delivery and revocation. Kill an instance, interrupt the broker and restore both. Measure recovery time, missing IDs and duplicates. Confirm removed users receive no subsequent messages.

## Benchmark hypotheses

These are proposed experiments, with no measured results yet. Start small and increase load independently before combining targets.

| Experiment | Target | Record alongside the result |
| --- | --- | --- |
| Concurrent sockets | 10,000 | Active fraction, memory, disconnects and reconnect bursts |
| Sustained sends | 1,000 messages/s | Channel sizes, fan-out, duration and error rate |
| Send latency | p95 below 150 ms | Client POST start to HTTP acknowledgement |
| Live delivery | p95 below 250 ms | Send start to a second client's receipt on the same test clock |
| History scale | 10 million stored messages | Page size, channel distribution, cache state and query plan |

## Later experiments

| Product need | Design to evaluate | Evidence to collect |
| --- | --- | --- |
| Reliable mentions and notifications | Commit a message and outbox row together. Compare worker polling with RabbitMQ, NATS JetStream or Kafka. Use idempotent consumers, bounded retries and dead-letter handling. | Crash after commit and before publishing. Replay duplicate events and verify one notification per recipient. |
| Attachments | Presigned uploads to S3-compatible storage, background thumbnails and CDN delivery | Test expired links, revoked access, abandoned uploads and cleanup costs. |
| Workspace search | Start with PostgreSQL full-text search and GIN. Compare OpenSearch if ranking or latency falls short. | Measure search freshness after edits, deletes and membership changes. Check snippets for private data leaks. |
| Reliability and operations | Instrument with OpenTelemetry, metrics, logs and traces. Define service objectives, alerts, backup recovery and graceful shutdown. Evaluate orchestration and infrastructure as code as deployments grow. | Run a restore drill and trace a failed send across dependencies. Record recovery time and data loss. |
| AI summaries and retrieval | Evaluate background embedding jobs, pgvector, permission-aware retrieval, streaming and token budgets. | Check citations, cost and latency. Revoke a membership and verify retrieved passages and cached summaries respect the change. |

## Decision records

For each substantial change, capture the constraint, alternatives, choice, failure modes and rollback plan. Keep benchmark commands and results with the decision. Revisit service extraction only when a component needs independent scaling, deployment or isolation.
