# Living Vocabulary

Production: [livingvocabulary.com](https://livingvocabulary.com)

## Stack

- **API** (`backend/`): Go + gorilla/mux, slog, pgx/v5
- **Frontend** (`frontend/`): Go SSR server (html/template + plain CSS), port 3000
- **MCP Server** (`mcp/`): Go Streamable HTTP (`github.com/modelcontextprotocol/go-sdk`), OAuth 2.1 proxy + `/mcp` endpoint, port 8081
- **Phrase Digest worker** (`backend/cmd/send-phrase-digest/`): one-shot Go binary, runs as a Cloud Run Job triggered by Cloud Scheduler, sends digest emails to users who are due
- **DB**: PostgreSQL 18
- **Infra**: Docker Compose locally; Cloud Run serves the production frontend,
  API, MCP, and Phrase Digest path; private-IP Cloud SQL is the writable
  database; DNS and public ingress are managed through Cloudflare.

## Key files

```
backend/cmd/api/main.go                 — route registration, env wiring, migrations on startup
backend/cmd/send-phrase-digest/main.go  — cron worker entry point; builds DB + mailer, calls phrasedigest.SendDue
backend/internal/db/db.go               — Store interface + all PostgresStore SQL implementations
backend/internal/phrases/handler.go     — phrase CRUD handlers
backend/internal/settings/handler.go    — GET/POST /api/v1/settings/email (digest preferences)
backend/internal/waitlist/handler.go    — POST /waitlist (ChatGPT-access waiting list capture)
backend/internal/phrasedigest/service.go — SendDue logic: isDue check, email + mark-sent
backend/internal/email/digest.go        — SendPhraseDigest on ResendSender and LogSender; HTML template
backend/internal/embeddings/service.go  — OpenAI text-embedding-3-small wrapper; PhraseText() builds the string to embed
backend/internal/oauth/handler.go       — OAuth 2.1 handlers (register, authorize, token)
backend/internal/auth/handler.go        — magic link + JWT verify handlers
backend/internal/middleware/auth.go     — JWT middleware (injects user_id into context)
backend/migrations/                     — goose SQL files (embedded into binary via embed.go)
mcp/main.go                             — MCP server wiring and per-request Bearer extraction
mcp/oauth.go                            — OAuth discovery + proxy routes
mcp/tools.go                            — MCP tool definitions (list_phrases, sample_phrases, explore_phrase, render_phrase_choices, add_phrase)
mcp/ui.go                               — embedded MCP Apps resource registration + UI tool metadata
mcp/ui/phrase-choices.html              — inline phrase-choice component; calls add_phrase through tools/call
mcp/api.go                              — typed API client used by tools
plugins/vocabulary-buddy/               — canonical public Vocabulary Buddy package: plugin.json, mcp.json, skill, branding, and component README
frontend/main.go                        — route registration, render helpers, security headers
frontend/handlers.go                    — all page handlers + apiProxy
frontend/templates/                     — html/template files (base.html, base-auth.html, navbar.html, ...)
```

## Task-specific documentation

**Cloud Run:** Before changing GCP Cloud Run Terraform, deployment workflows,
the release-to-deploy flow, or troubleshooting a deployment, read
[`docs/cloud-run.md`](docs/cloud-run.md).

**Domain migration:** Temporary `getphrasely.com` compatibility, cutover,
verification, rollback, and cleanup are documented only in
[`docs/domain-migration.md`](docs/domain-migration.md).

## Documentation hook

Documentation is part of done. For every code, configuration, infrastructure, or workflow change:

1. Read the documentation that describes the affected behavior before editing.
2. Update the relevant documentation in the same change. Keep `AGENTS.md` accurate for repository-wide contracts, `README.md` accurate for the product overview and documentation index, `docs/` accurate for architecture and operations, and component READMEs accurate for local usage.
3. Describe the resulting system as current state. Record contracts, request or data flow, operational steps, and intentional trade-offs; remove stale statements instead of appending change-history narration. Add a diagram only when it makes the flow materially clearer.
4. Before handing off, inspect the complete diff and verify every changed behavior, interface, environment variable, command, and deployment step is reflected in documentation. If the change does not alter any documented fact, say so explicitly in the handoff.

## Subagents

Delegate independent domain work to the matching project agent and give it a bounded task:

- `infra_engineer` — Terraform, deployment and release workflows, deployment containers, infrastructure scripts, and operational infrastructure docs
- `go_engineer` — Go application code in `backend/`, `frontend/`, and `mcp/`, including migrations, embedded assets, and colocated tests
- `docs_engineer` — documentation accuracy, routing, consistency, and final documentation review

Implementation agents update documentation directly affected by their work. Use `docs_engineer` for documentation-only changes or after implementation agents finish to review cross-document consistency. For a cross-domain change, let agents work in parallel only when their write sets do not overlap. The primary agent owns integration, resolves contradictions, runs the final combined verification, and reports one coherent result.

## Engineering philosophy

**Don't over-engineer for scale or theoretical edge cases.** The app has a small user base — skip near-zero-probability race conditions, complex transaction schemes, and defensive code for attack vectors that require precise timing or adversarial clients. Fix things users actually hit.

## Conventions

- `db.Store` interface in `backend/internal/db/db.go` — one central interface; add all new DB methods here
- Concrete implementation: `db.PostgresStore` — holds `*pgxpool.Pool`; SQL lives in the same file
- Handler pattern: `NewHandler(store db.Store) *Handler` with `RegisterRoutes(r *mux.Router)` — register in `backend/cmd/api/main.go`
- Dependency injection via constructors; no globals
- `docker compose up --build` to run everything; no local Go needed
- **Structured logging**: all three services use `slog.NewJSONHandler` writing JSON to stdout; set `LOG_LEVEL=debug` for request-level detail, defaults to `INFO`

## Deployment architecture

- **Public origins** — `livingvocabulary.com` is the canonical frontend,
  `mcp.livingvocabulary.com` is the Vocabulary Buddy MCP/OAuth origin, and
  `assets.livingvocabulary.com` serves editorial audio.
- **Naming boundary** — Living Vocabulary and Vocabulary Buddy are the public
  names. Existing `phrasely` Go modules, database/bucket names, Terraform
  provider-side resource names and IDs, response headers, JavaScript globals,
  remain stable internal contracts. Terraform addresses may be
  renamed only with explicit `moved` blocks that preserve state and avoid
  resource replacement. Plugin, skill, and MCP Apps identifiers use
  `vocabulary-buddy`; the canonical package is prepared for public submission
  but is not published until it passes portal review and is explicitly released.
- **Frontend** (Go SSR, port 3000) — internal-only Cloud Run service exposed
  publicly through Cloudflare Tunnel and the regional internal load balancer;
  no nginx
- **API** (Go, port 8080) — internal-only Cloud Run service reached through
  the private load-balancer host route and protected by Cloud Run IAM
- **MCP** (Go, port 8081) — internal-only Cloud Run service exposed publicly
  through Cloudflare Tunnel and the regional internal load balancer
- **PostgreSQL** — private-IP Cloud SQL PostgreSQL 18 is authoritative; the API
  reaches it through Direct VPC egress and pins `api-database-url` version `3`
  in ignored production tfvars.
- **Operator database access** — the Cloudflare tunnel Terraform root advertises
  only the Cloud SQL private `/32` and configures the default WARP profile in
  include mode for that address. WARP provides reachability only, so PostgreSQL
  credentials and TLS remain required. Operators run PostgreSQL client tools
  only in disposable `postgres:18` containers; never invoke a host-installed
  `psql`, `pg_dump`, `pg_restore`, or related client.
- **Phrase Digest worker** — Cloud Scheduler invokes the Cloud Run Job at
  `30 8 * * *` in `Australia/Adelaide` (8:30 AM). The worker
  needs `DATABASE_URL`, `BASE_URL`, `RESEND_API_KEY`, and `EMAIL_FROM`.
- Terraform sets `LOG_LEVEL=DEBUG` on all four Cloud Run workloads for
  request-level and execution diagnostics.
- Frontend proxies browser API calls: `/fd/*` → strips `/fd`, prepends `/api/v1`, forwards to private API with JWT from cookie
- Frontend and MCP call the private API hostname from `API_HOST`, preserve the
  user's JWT/OAuth token in `Authorization`, and send the Google workload token
  in `X-Serverless-Authorization`
- All frontend HTML uses relative paths — no hardcoded API URL; CORS not needed (same-origin)

## How to extend

**New API endpoint:**
1. Add method to `Store` interface in `backend/internal/db/db.go`
2. Implement on `PostgresStore` in the same file (SQL inline)
3. Add handler method in the relevant `internal/<domain>/handler.go`
4. Register route in `RegisterRoutes`
5. Add test in `internal/<domain>/handler_test.go` using `mockStore`

**New DB migration:**
Add `backend/migrations/000NN_description.sql` — goose runs automatically on startup, SQL files are embedded into the binary via `migrations/embed.go`. No separate migration step needed.

**New MCP tool:**
1. Define `Input` and `Output` structs in `mcp/tools.go`
2. Write a handler func returning `mcp.ToolHandlerFor[Input, Output]`
3. Call `mcp.AddTool(server, &mcp.Tool{Name: ..., Description: ...}, handler)` in `registerTools`
4. Add any required API client method in `mcp/api.go`

**New frontend page:**
1. Add handler in `frontend/handlers.go`
2. Register route in `frontend/main.go`
3. Use `app.render(w, "page.html", data)` for public pages or `app.renderAuth(...)` for authenticated ones
4. Add `frontend/templates/page.html` — templates are parsed with `base.html` + `navbar.html`
5. Protect with `app.requireAuth(handler)` if login is required

## Tests

- **Run**: `task test` or `cd backend && go test ./... -v`
- **CRAP analysis**: `task crap` reports function-level change risk across the backend, frontend, and MCP modules; investigate scores above 30
- **No real DB needed**: handlers use a `mockStore` struct that satisfies `db.Store`; set only the fields the test exercises
- `testUserID` is injected into request context to simulate an authenticated user
- Tests live alongside handlers: `internal/<domain>/handler_test.go`

## Environment variables

| Variable | Service | Default | Notes |
|---|---|---|---|
| `DATABASE_URL` | backend | — | Required |
| `JWT_SECRET` | backend | — | Required |
| `PORT` | all | 8080/3000/8081 | Per service |
| `BASE_URL` | backend, phrase-digest | `http://localhost:3000` | HTTP(S) frontend origin for magic links and digest links; must be explicitly set to a loopback origin to enable local token-link logging |
| `API_HOST` | frontend, mcp | `http://localhost:8080` | Private API address (overridden in prod) |
| `API_IDENTITY_AUDIENCE` | frontend, mcp | — | Optional locally; in Cloud Run, set from the API Terraform `service_url` output so each caller sends a Google ID token in `X-Serverless-Authorization` |
| `AUDIO_PUBLIC_BASE_URL` | frontend | `https://assets.livingvocabulary.com` | Public origin for editorial landing-page audio |
| `OPENAI_API_KEY` | backend | — | Optional; embeddings and backend `/api/v1/phrases/curate` endpoint disabled if unset |
| `ELEVENLABS_API_KEY` | backend | — | Optional; server-side credential for Shuffle phrase audio |
| `ELEVENLABS_VOICE_ID` | backend | — | Optional; single voice used for phrase audio |
| `ELEVENLABS_MODEL_ID` | backend | — | Optional; synthesis model included in the audio cache identity |
| `R2_ENDPOINT` | backend | — | Optional; Cloudflare account S3-compatible endpoint |
| `R2_BUCKET` | backend | — | Optional; private phrase-audio bucket |
| `R2_ACCESS_KEY_ID` | backend | — | Optional; private R2 access credential |
| `R2_SECRET_ACCESS_KEY` | backend | — | Optional; private R2 secret credential |
| `RESEND_API_KEY` | backend, phrase-digest | — | Optional; when unset, the API logs magic links only for a loopback `BASE_URL` and disables delivery otherwise; the phrase-digest worker logs emails |
| `EMAIL_FROM` | backend, phrase-digest | — | Required when `RESEND_API_KEY` is set |
| `MCP_BASE_URL` | mcp | `http://localhost:8081` | Public MCP URL for OAuth discovery |
| `FRONTEND_BASE_URL` | mcp | `http://localhost:3000` | Public frontend URL for OAuth discovery |
| `LOG_LEVEL` | all | `INFO` | Application default is `INFO`; Cloud Run Terraform sets `DEBUG`. Valid values: `DEBUG`, `INFO`, `WARN`, `ERROR` |
| `MAGIC_LINK_TTL` | backend | `15m` | Go duration format |
| `JWT_TTL` | backend | `720h` | Go duration format (magic-link sessions) |
| `REVIEWER_LOGIN_ENABLED` | frontend | disabled | `true` enables the dedicated reviewer form |
| `REVIEWER_USER_ID` | backend | — | Existing dedicated demo user UUID |
| `REVIEWER_PASSWORD_HASH` | backend | — | bcrypt password verifier held in Secret Manager in production |
| `OAUTH_ACCESS_TOKEN_TTL` | backend | `1h` | Go duration format (OAuth Bearer tokens) |
| `RELATED_MAX_DISTANCE` | backend | `0.45` | Maximum cosine distance returned by related-phrase lookup |

## API endpoints

| Method | Path | Auth | Description |
|---|---|---|---|
| GET | `/health` | public | Health check |
| POST | `/auth/request` | public | Send magic link to email |
| GET | `/auth/verify?token=` | public | Verify token → JWT |
| GET | `/api/v1/phrases` | JWT | List user's phrases (optional `?headword=` filter) |
| GET | `/api/v1/phrases/summary` | JWT | Lightweight phrase/headword list used by MCP |
| GET | `/api/v1/phrases/random` | JWT | Random phrases (optional `?count=`, maximum 10) |
| GET | `/api/v1/phrases/search?q=` | JWT | Semantic phrase search (requires embeddings) |
| GET | `/api/v1/phrases/{id}` | JWT | Get phrase by ID |
| GET | `/api/v1/phrases/{id}/related` | JWT | Semantically related phrases (optional `?limit=`, maximum 20) |
| POST | `/api/v1/phrases` | JWT | Create a phrase |
| PATCH | `/api/v1/phrases/{id}` | JWT | Update a phrase (partial) |
| DELETE | `/api/v1/phrases/{id}` | JWT | Delete a phrase |
| POST | `/api/v1/phrases/curate` | JWT | Curate a raw phrase via OpenAI |
| GET | `/api/v1/settings/email` | JWT | Get digest preferences (frequency) |
| POST | `/api/v1/settings/email` | JWT | Save digest preferences |
| POST | `/waitlist` | public | Join the ChatGPT-access waiting list (email + source); idempotent per email; `source` must be `hero`/`integration`/`closing` or it's recorded as `unknown` |

## MCP tools

- `list_phrases` — return complete deduplicated canonical vocabulary with distinct meanings by default; use `format: "full"` for saved examples; optionally filter either format by headword text
- `sample_phrases` — randomly select saved phrases for review, quizzes, or practice
- `explore_phrase` — return learning instructions for understanding an expression and generating memorable contexts; never persists data
- `render_phrase_choices` — display an original-or-personal context, a distinct personal context, and a personal learning connection as three save-ready cards in an optional inline MCP Apps UI; never persists data
- `add_phrase` — save one finished phrase entry assembled by the assistant

There is no MCP `curate` tool. The backend `/api/v1/phrases/curate` endpoint remains available to the web frontend, but MCP exploration uses `explore_phrase`, optional choice presentation uses `render_phrase_choices`, and saves go through `add_phrase` either conversationally or from the UI Save button.

## OAuth 2.1 (complete)

MCP server is the public OAuth face; backend handles the real work over the private network.

- **Discovery**: `/.well-known/oauth-authorization-server` and `/.well-known/oauth-protected-resource` on MCP
- **Dynamic client registration**: `POST /register` (MCP) → proxies to `POST /internal/oauth/register` (backend)
- **Authorization**: `POST /internal/oauth/authorize` (backend, JWT-protected) — called by frontend after user approves consent; issues a 60s PKCE auth code
- **Token exchange**: `POST /token` (MCP) → `POST /internal/oauth/token` (backend); supports `authorization_code` and `refresh_token` grants
- **Public client authentication**: discovery advertises `token_endpoint_auth_methods_supported: ["none"]`; ChatGPT sends `client_id` + PKCE proof without a client secret
- **PKCE**: S256 only (`plain` deliberately omitted); `code_challenge` stored at authorize time, verified at token time before consuming the code
- **Refresh token rotation**: old token atomically revoked, new one issued on every `refresh_token` grant
- **Revocation**: `POST /revoke` (MCP) → `POST /internal/oauth/revoke` (backend)
- **Access token TTL**: 1 hour (JWT); refresh tokens are DB-persisted so they can be revoked
- **`/mcp`**: initialization, `tools/list`, stateless `explore_phrase` and `render_phrase_choices` calls, and the phrase-choice UI resource are public; collection-backed tools advertise OAuth and challenge missing or rejected tokens via `mcp/www_authenticate`; request Bearer tokens are forwarded only to the caller's tool invocation

## Auth (magic link — complete)

- JWT expiry: 30 days (configurable via `JWT_TTL`); token expiry: 15 min (configurable via `MAGIC_LINK_TTL`); tokens are single-use
- With an explicitly configured loopback `BASE_URL`: magic links are logged to stdout when Resend is not configured. If `BASE_URL` is omitted or non-loopback, missing Resend configuration disables delivery without logging the link. In production, configure Resend.
- `user_id` extracted from JWT by middleware and injected into request context; all phrase endpoints scope queries to it
- The optional reviewer form at `/reviewer-login` signs in one demo user with a 30-minute browser session and resumes the same OAuth consent flow. See [reviewer provisioning and verification](docs/plugin-publication.md#provision-and-verify-reviewer-access).

## Data model

- `headwords JSONB` — ordered array of `{text, canonical, meaning, source_url?}` objects. Text is the actual sentence form; canonical groups grammatical variants, not senses. Meaning is contextual; each optional dictionary link belongs to its object.
- `phrase` contains the natural sentence; inline glosses are rendered from headwords. Preserve legitimate parentheses.
- Create requires nonblank phrase and at least one complete headword. PATCH replaces the entire provided array; omitted/null fields stay unchanged. Empty arrays are invalid.
- `headwords` is a non-null JSONB column. Migration 00009 finalized the structured schema after the reviewed conversion.
- `view_count` — tracked in `localStorage` on the frontend only; no DB column needed

## Git workflow

- Every change goes in a PR — never push directly to `main`
- **`push` means push the prepared branch to the remote (`origin`)**, not merely
  create a local branch or commit. An explicit user request to push counts as
  approval to perform that remote push for the requested changes. After pushing,
  create a PR if the branch does not already have one. If the user has not
  requested a push, ask them to review and approve before pushing.
- Branch naming: `pr/<number>-<short-description>`
- Commit messages must follow [Conventional Commits](https://www.conventionalcommits.org/) (`feat:`, `fix:`, `chore:`, etc.) with scope when relevant, e.g. `feat(frontend): add shuffle button`
- **Copilot review**: do not wait for or monitor Copilot review unless the user explicitly asks. When asked, reason through each finding before deciding whether to fix — only act if the finding is valid and reasonable within the scope of the change; we're not building perfection

## Release process (release-please)

release-please runs on every push to `main` and tracks `frontend/`, `backend/`, and `mcp/` as separate packages. It reads commit messages to determine the version bump and generate changelogs.

The Vocabulary Buddy plugin is versioned separately in
`plugins/vocabulary-buddy/plugin.json`; release-please does not bump it. Package
metadata, skills, and assets require a full ZIP rebuilt with
`task build-plugin-submission` and uploaded to the existing portal plugin for
review and publication. Hosted MCP changes use the normal MCP deployment flow
and then a portal rescan or the daily scan.

- `fix:` → patch bump; `feat:` → minor bump; `feat!:` or `BREAKING CHANGE:` footer → major bump
- **When the user asks to push or create a PR without naming a release type, choose the recommended patch, minor, or major classification and tell them which one you chose.** Do not ask them to repeat the choice. If they specify a type, use it.
- Merging the release-please PR tags the release as `frontend-vX.Y.Z` / `backend-vX.Y.Z` / `mcp-vX.Y.Z` and updates `CHANGELOG.md`

## Design notes

- **Shuffle page** — on load, all of the user's phrases are fetched in one SQL query and embedded as JSON into the HTML; subsequent phrase selection is client-side `Math.random()`, avoiding a per-shuffle random DB query (`ORDER BY RANDOM()`). Each displayed phrase still makes the existing live related-phrase request so "You may also like" stays in sync; siblings are computed client-side from the embedded collection.
- **Search in Phrases page** — headword substring match runs first, client-side against the in-memory phrases array. Semantic search (`GET /api/v1/phrases/search?q=`) only fires if the local match returns nothing. This means semantically related phrases with different headwords are invisible when a headword match exists — by design, to avoid unnecessary API calls and keep the common case instant.
- **Siblings vs. related phrases** — siblings are phrases that share at least one canonical headword, computed client-side by normalized canonical-headword overlap against the in-memory phrases array. "You may also like" is a live API call to `GET /api/v1/phrases/{id}/related` which uses cosine similarity on stored embeddings. Because siblings share a headword they are semantically very close, so they would almost always appear in both sections. To avoid showing the same phrase twice, `fetchRelated` client-side filters out any result that shares a canonical headword with the current phrase before rendering. The distance threshold for related results is `RELATED_MAX_DISTANCE` (default `0.45`, cosine distance); phrases beyond this threshold are excluded entirely rather than shown as noise.
- **Waitlist has no rate limiting** — `POST /waitlist` is unauthenticated by design (visitors have no account yet) and deliberately ships without any rate limiter, IP-based or otherwise. This was a scope call, not an oversight: the ChatGPT integration this waitlist exists for is expected to launch soon, which shortens how long the endpoint needs to stay publicly exposed, and it may turn out a limiter isn't needed at all. Revisit only if abuse is actually observed.
- **Shared navbar and footer** — `navbar` (`frontend/templates/navbar.html`) is one template for every page, switched by an `Authenticated` flag: Bubble/Shuffle/Phrases/Add, Settings, Sign out, and the mobile tab bar render only when true; Sign In renders otherwise. The always-authenticated pages (Bubble, Phrases, Add, Shuffle, Settings) never set `Authenticated` themselves — `render`/`renderAuth` backfill it via `withAuthenticated` in `main.go`, keyed to which base template is used, so those handlers don't have to repeat it. `footer` is a separate shared template (copyright + GitHub link only) included on the five content pages (home, story, guide, privacy, terms) and never the four app pages. On mobile, `body:has(#tab-bar) footer { display: none; }` in `navbar.css` hides it whenever the tab bar renders, since a signed-in visitor reaches Story/Privacy/Terms/Guide from the account-menu and would otherwise see both stacked at the bottom.

## Headword decisions

Headwords remain required. Every entry needs nonblank text, canonical and contextual meaning. Canonical forms are authored linguistically; the app never stems words. Source URLs are optional per entry and must be absolute HTTP(S) URLs.
