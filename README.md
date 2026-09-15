# KRU — MVP backend

Collaboration-matching platform for builders (see `../HLD.md` and `../KRU - PRD.md`).
This is the working prototype: a single Go binary backed by **local MySQL** and **local Redis**,
with email/password + free OAuth (Google, GitHub) login, rule-based discovery, swipes/matches,
real-time chat over WebSockets, group chats, teams with a kanban workspace, reporting/blocking
and an in-app notification inbox.

```
Client (web) ──HTTP/JSON + WebSocket──▶ kru-api (Gin)
                                          ├─ MySQL   (source of truth)
                                          ├─ Redis   (deck cache, quotas, OAuth state, chat pub/sub)
                                          └─ in-process event bus ─▶ background workers
                                                                       ├─ notification worker (inbox + email/console)
                                                                       └─ deck worker (cache invalidation)
```

---

## 1. First-run checklist

Do these once, in order, before `make run`.

1. **Install prerequisites** (Go 1.25+, MySQL 8, Redis — you already have MySQL/Redis via Homebrew):
   ```bash
   brew services start mysql
   brew services start redis
   mysqladmin -uroot -p ping        # expect: mysqld is alive
   redis-cli ping                   # expect: PONG
   ```

2. **Create your `.env`:**
   ```bash
   cd KRU
   cp .env.example .env
   ```
   Then edit `.env`:
   - `DB_USER` / `DB_PASSWORD` — your local MySQL root (or a dedicated user, see §2).
   - `JWT_SECRET` — replace with `openssl rand -hex 32`.
   - `APP_PORT` — 8080 by default; change it if something else already listens there
     (and update `APP_BASE_URL`, `OAUTH_SUCCESS_REDIRECT`, `CORS_ALLOWED_ORIGINS` to match).
   - OAuth keys are optional; leave blank to run with email/password only (see §3).

3. **Download dependencies:**
   ```bash
   make tidy
   ```

4. **Create the database and apply the DDL + seed data:**
   ```bash
   make migrate          # creates DB `kru` if missing, applies migrations/001_schema.sql + 002_seed.sql
   make migrate-status   # shows applied versions
   ```
   The migrator records applied files in `schema_migrations`, so re-running is a no-op.
   The raw DDL is in [`migrations/001_schema.sql`](migrations/001_schema.sql) if you prefer to run it by hand.

5. **Run the API:**
   ```bash
   make run              # or: make build && ./bin/kru-api
   ```
   Check it's healthy:
   ```bash
   curl localhost:8080/readyz     # {"mysql":true,"ok":true,"redis":true}
   ```

6. **Open the dev console** at <http://localhost:8080/app/> — register a user, call any endpoint,
   connect the WebSocket, and test OAuth buttons once configured.

7. **(Optional) Watch Redis** in RedisInsight: connect to `127.0.0.1:6379`. Keys you'll see:
   `quota:like:<user_id>:<date>`, `quota:super:<user_id>:<year>-W<week>`,
   `deck:<user_id>:<mode>:<hackathon_id>:<project_id>:<filter_hash>`, `oauth:state:<state>`,
   and the pub/sub channel `kru:chat:events`.

## 2. Optional: dedicated MySQL user

If you don't want the app to use `root`:

```sql
CREATE USER 'kru'@'localhost' IDENTIFIED BY 'kru_dev_password';
GRANT ALL PRIVILEGES ON kru.* TO 'kru'@'localhost';
-- the migrator needs this once to CREATE DATABASE; drop it afterwards if you like
GRANT CREATE ON *.* TO 'kru'@'localhost';
FLUSH PRIVILEGES;
```

Then set `DB_USER=kru`, `DB_PASSWORD=kru_dev_password` in `.env`.

## 3. Free OAuth setup (Google + GitHub)

Both providers are free for development. The app auto-detects which are configured; the login screen
can ask `GET /api/v1/auth/oauth/providers` to know which buttons to show.

**Google** — <https://console.cloud.google.com/apis/credentials>
1. Create a project → *Create credentials* → *OAuth client ID* → *Web application*.
2. Authorized redirect URI: `http://localhost:8080/api/v1/auth/oauth/google/callback`
3. On the *OAuth consent screen*, keep it in *Testing* and add your Google account as a test user.
4. Put the client ID/secret into `GOOGLE_CLIENT_ID` / `GOOGLE_CLIENT_SECRET`.

**GitHub** — <https://github.com/settings/developers> → *New OAuth App*
1. Homepage URL: `http://localhost:8080`
2. Authorization callback URL: `http://localhost:8080/api/v1/auth/oauth/github/callback`
3. Put the client ID and a generated client secret into `GITHUB_CLIENT_ID` / `GITHUB_CLIENT_SECRET`.

Flow: browser → `GET /api/v1/auth/oauth/{google|github}/start` → provider consent →
`/callback` → the API upserts the user (linking by verified email if an account exists) and redirects
to `OAUTH_SUCCESS_REDIRECT` with `access_token`, `refresh_token`, `expires_at`, `is_new_user` in the
URL **fragment**. Leave `OAUTH_SUCCESS_REDIRECT` empty to get the tokens back as JSON instead.
The one-time `state` lives in Redis for 10 minutes.

## 4. Notifications / email

`NOTIFY_CHANNEL=console` (default) prints outbound notifications (password-reset links, match emails)
to the server log — nothing to configure. In development the forgot-password response also returns
`dev_reset_token` so you can complete the flow without email.

Switch to `NOTIFY_CHANNEL=smtp` and fill in `SMTP_*` to send real mail (a Gmail app password,
Mailtrap or a local Mailhog all work).

---

## 5. Project layout

```
cmd/
  api/            main.go — loads config, starts server, graceful shutdown
  migrate/        SQL migration runner (up | status)
internal/
  config/         typed config loaded from env/.env with validation
  server/         dependency wiring: infra clients → repos → usecases → handlers → workers → router
  router/         global middleware, health, static, mounts every module under /api/v1
  middleware/     request-id, logging, recovery, CORS, body limit, JWT auth
  worker/         notification_worker (event bus → inbox + email), deck_worker (cache invalidation)
  module/         one folder per bounded context, each = model.go / repo.go / usecase.go / handler.go
    auth/         register, login, refresh rotation, logout, password reset, OAuth
    profile/      profile CRUD, skills/roles/interests, photo & resume upload, public card
    catalog/      read-only lookup tables (skills, roles, interests)
    hackathon/    hackathon listing, create, join/leave, participants
    project/      project listings with roles-needed and interest tags
    discovery/    hard filters (repo) + rule-based scoring (scoring.go) + cached decks
    match/        swipes, quotas, incoming requests, match creation, commitments
    chat/         conversations, messages, groups, WebSocket hub with Redis pub/sub fan-out
    workspace/    teams, invites, workspace → boards → columns → cards (kanban)
    report/       reports + blocks, auto-flag on threshold
    notification/ in-app inbox
pkg/              reusable helper packages (no business logic)
  logger/         slog-based structured logger (text in dev, JSON in prod)
  database/mysql/ pool setup, WithTx helper, duplicate/no-rows error helpers
  cache/          Redis wrapper: KV, JSON, counters with TTL, pub/sub
  eventbus/       in-process typed pub/sub used to decouple modules and workers
  notification/   Notifier interface + console and SMTP implementations
  auth/jwt        HS256 access tokens
  auth/password   bcrypt + secure random tokens
  auth/oauth      Provider interface, Google and GitHub implementations, registry
  storage/        Storage interface + local-disk implementation (served at /uploads)
  apperror/       typed errors → HTTP status codes
  httpx/          JSON envelope, error mapping, bind + validation helpers
migrations/       001_schema.sql (DDL), 002_seed.sql (skills, roles, interests, sample hackathons)
web/              single-page dev console served at /app/
```

Request path inside a module: `handler` (HTTP/validation) → `usecase` (business rules, Redis,
events) → `repo` (SQL). Modules talk to each other only through usecase interfaces, and side effects
that don't need to be synchronous (notifications, cache invalidation) go through the event bus.

## 6. API overview

All responses use `{"success":true,"data":...}` or `{"success":false,"error":{"code","message","details"}}`.
Protected routes need `Authorization: Bearer <access_token>`.

| Area | Endpoints |
|---|---|
| Health | `GET /healthz`, `GET /readyz` |
| Auth | `POST /auth/register`, `/login`, `/refresh`, `/logout`, `/logout-all`, `/forgot-password`, `/reset-password`, `/change-password`; `GET /auth/me`; `GET /auth/oauth/providers`, `/auth/oauth/:provider/start`, `/auth/oauth/:provider/callback` |
| Catalog | `GET /catalog/skills`, `/catalog/roles`, `/catalog/interests` |
| Profile | `GET/PUT/PATCH /profile/me`, `POST /profile/photo`, `POST /profile/resume`, `GET /profiles/:userID` |
| Hackathons | `GET/POST /hackathons`, `GET /hackathons/mine`, `GET /hackathons/:id`, `POST /hackathons/:id/join`, `DELETE /hackathons/:id/leave`, `GET /hackathons/:id/participants` |
| Projects | `GET/POST /projects`, `GET /projects/mine`, `GET/PATCH/DELETE /projects/:id` |
| Discovery | `GET /discovery/deck?mode=project\|hackathon[&hackathon_id=]`, `POST /discovery/deck/refresh` |
| Swipes & matches | `POST /swipes`, `GET /swipes/quota`, `GET /requests/incoming`, `POST /requests/:swipeID/accept\|reject`, `GET /matches`, `GET/DELETE /matches/:id`, `POST /matches/:id/commitment` |
| Chat | `GET /chat/conversations`, `GET /chat/conversations/:id`, `GET/POST /chat/conversations/:id/messages`, `POST /chat/conversations/:id/read`, `/leave`, `GET /chat/pitch-prompts`, `POST /chat/groups`, `POST /chat/groups/:id/invite`, `/respond`, **`GET /chat/ws?token=<access_token>`** |
| Teams / kanban | `GET/POST /teams`, `GET /teams/:id`, `POST /teams/:id/invite`, `/respond`, `/leave`, `GET /workspaces/:id`, `POST /workspaces/:id/boards`, `POST /boards/:id/columns`, `DELETE /columns/:id`, `POST /columns/:id/cards`, `PATCH/DELETE /cards/:id` |
| Trust & safety | `POST /reports`, `GET /reports/mine`, `GET /blocks`, `POST/DELETE /blocks/:userID` |
| Notifications | `GET /notifications`, `POST /notifications/:id/read`, `POST /notifications/read-all` |

All under `/api/v1`. WebSocket frames: send `{"type":"send","conversation_id":N,"body":"..."}`,
`{"type":"typing",...}`, `{"type":"read","conversation_id":N,"last_message_id":M}`, `{"type":"ping"}`;
receive `{"type":"message"|"typing"|"read"|"notification"|"error"|"pong", ...}`.

## 7. How matching works in the MVP

1. **Hard filters (SQL)** — never show: yourself, blocked/blocking users, people you've already
   swiped on in this mode/context, flagged accounts, incomplete profiles; project mode pairs
   `want_project` with `have_project`; hackathon mode requires both to be participants.
2. **Scoring (Go, `discovery/scoring.go`)** — weighted sum of skill fit (their skills vs roles you
   need, or vice versa), interest overlap, role fit, experience proximity, location/timezone,
   availability, shared context (same hackathon / project interests) and recent activity → 0–100.
3. **Deck cache** — top `DECK_CANDIDATE_LIMIT` candidates cached in Redis per user/mode/context for
   `DECK_CACHE_TTL_MIN`; invalidated by the deck worker on profile/project changes and on every swipe.
4. **Swipe** → Redis quota check (`LIKES_PER_DAY`, `SUPER_LIKES_PER_WEEK`, Pro limits) → swipe row →
   reciprocal-like check → match + direct conversation created in one transaction → `match.created`
   event → notification worker writes inbox rows and (optionally) emails. Repeating an identical swipe
   is idempotent and does not consume quota.

Embedding-based ranking and the graph layer from the HLD are intentionally deferred; the scoring
function is the single seam to replace when that comes.

## 8. Everyday commands

```bash
make run              # start API (reads .env)
make migrate          # apply new migrations/NNN_*.sql files
make build            # binaries in ./bin
make vet && make fmt  # static checks / formatting
```

Add a migration by dropping `migrations/003_<name>.sql` and running `make migrate`.
