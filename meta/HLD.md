## Complete HLD — every flow, one pass

### 1. Auth & onboarding
Client → Firebase Auth (handles credential/OAuth flow directly) → client receives a Firebase ID token → every subsequent call to Core API carries that token → Core API verifies it (public key check, no round-trip to Firebase needed per-request) and resolves it to an internal `user_id`. Core API never sees or stores passwords. On first login, Core API creates the `users` row.

### 2. Profile creation / update
Client → Core API (`profiles` module) → synchronous write to Postgres (so the user's own next screen reflects the change immediately) → publish `profile.updated` event to Pub/Sub → returns success to client without waiting further. Resume/photo uploads go client → Core API → signed GCS URL → file lands in GCS; Core API stores only the URL in Postgres, keeping large binary data out of the database entirely.

### 3. Embedding generation (async, off `profile.updated`)
Embedding worker subscribes to `profile.updated` → pulls bio/skills/interests/goals text → calls the embedding model → writes the resulting vector into the `profiles` table's `pgvector` column. Runs independently of the request path — a user can save their profile and move on before this even starts.

### 4. Graph edge materialization (async, off relevant events)
A separate worker subscribes to events like `project.completed`, `hackathon.joined`, `connection.made` → writes rows into `graph_edges` (worked_together, mentored, mutual_connection). This is what feeds "Graph Retrieval" in the recommendation funnel later.

### 5. Discovery / swipe deck
Already walked through in detail — Redis cache-first, Postgres hard-filter fallback on miss, background pipeline (semantic + graph + behavioral + trending retrieval → AI scoring → business rules → diversity → session re-rank) populating the cache asynchronously via the same worker pool.

### 6. Swipe action & match creation
Client swipes → Core API writes to `swipes` table → checks for a reciprocal swipe from the target user (indexed lookup) → if mutual, creates a `matches` row and a `conversations` row (2-participant) in the same transaction → publishes `match.created` event → notification worker picks this up and pushes a notification to both users. This keeps match creation atomic and consistent even though the notification is async.

### 7. Real-time chat (1:1, post-match)
Client opens a gRPC-Web stream (through Envoy) to Chat service, scoped to a `conversation_id`. Each message: persisted to Postgres synchronously (durability first), then published on a Redis pub/sub channel keyed by `conversation_id` so any Chat service instance with a participant connected receives and forwards it — this is what lets Chat scale horizontally without sticky sessions.

### 8. Group collaboration / team workspace
Once a team fully forms (multiple mutual matches around one project/hackathon), Core API's `workspace` module creates an N-participant `conversations` row plus a `workspace` record (kanban board, task list) linked to it. Group chat reuses the exact same Chat service and message pipeline as 1:1 — only the participant count differs. Kanban/task CRUD (boards, cards, assignments) is ordinary request/response, so it lives in Core API, not Chat — no streaming needed there, just normal reads/writes to Postgres.

### 9. Notifications
A dedicated worker subscribes to the events that matter for notifications (`match.created`, `message.sent` when recipient is offline, `swipe_request.received`) and dispatches via push/email. Deliberately decoupled from every other flow — Core API and Chat never call a notification API directly, they just emit events.

### 10. Quota / entitlements
Inline check inside Core API's request handler on every swipe: read-and-increment a Redis counter keyed `user_id:date`. No async, no event — this needs to be synchronous and fast since it's a hard gate on the action itself.

### 11. Reporting / fraud flags
Client reports a profile → Core API writes a `reports` row (reporter, target, reason) synchronously, and flips a `flagged` bit readable by the hard-filter layer so flagged profiles stop appearing in others' decks immediately, before any human or automated review completes.

---