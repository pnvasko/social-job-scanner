# AGENTS.md

Guidance for AI agents working in this repository. Keep changes minimal and
match the surrounding code; this file records the conventions and the traps that
are not obvious from reading a single file.

## What this is

A social-job scanner: it ingests Telegram channel messages, filters them down to
real job vacancies, and estimates how well each matches a candidate profile.

Pipeline, roughly:

1. **Ingest** Telegram messages into SQLite.
2. **Prefilter** (`services/socials/internal/etl`, `prefilter.go`) — a cheap
   keyword classifier that labels each post `noise | candidate | uncertain |
   vacancy | target | duplicate`. Only `target`/`uncertain`/`vacancy` are worth
   the LLM; the rest are recorded and dropped.
3. **Estimate** — a local llama.cpp model (`analyzer`, `EstimateMessage`) scores
   the forwarded messages; high-priority ones get a second, richer pass through
   the OpenAI-backed `EstimateJob`.
4. **Review** — the Vue UI (`ui/`) lists prescreened messages and channels for a
   human to approve/reject.

## Layout

| Path | What |
|---|---|
| `services/` | Go module `socialScanner` (go 1.26). All backend code. |
| `services/socials/cmd` | CLI entrypoints (urfave/cli v2): `serve`, `version`, `estimate-messages`, `estimate-chats`. |
| `services/socials/internal/analyzer` | LLM analyzer: spawns local `llama-server`, plus OpenAI handlers. |
| `services/socials/internal/etl` | Prefilter + bulk estimation pipeline. |
| `services/socials/internal/config` | `TelegramServiceConfig`, koanf-backed. |
| `services/internal/models` | DB models + embedded SQL migrations (`sql/*.up.sql`). |
| `services/mcp_service` | Separate MCP service binary (web page fetching for chat estimation). |
| `ui/` | Vue 3 + Vite + naive-ui + pinia SPA (pnpm). |
| `iac/` | Local model download and host llama.cpp build scripts. |
| `data/` | SQLite db (`jobs.db`), GGUF models, telegram session — host-only, git-ignored. |

## Build, test, run

Backend (run from `services/`):

```sh
go build ./...
go test ./...          # only 4 test files today; add table-driven tests near the code
gofmt -w <file>        # always gofmt after editing Go
go vet ./socials/...
```

Run the API: `go run ./socials/cmd serve` (or the built binary + `serve`).
Estimation is a subcommand: `... estimate-messages`.

UI (run from `ui/`, package manager is **pnpm**, pinned via `packageManager`):

```sh
pnpm install --frozen-lockfile
pnpm run build         # outputs dist/
pnpm run dev           # Vite dev server on :8080
pnpm run format        # prettier
```

Run the API, MCP service, managed Chrome process, and Vite UI together with
`./run-local.sh`. It sources the repo-root `.env`, starts MCP on port 9099, the
API on port 9092, and Vite on port 8080. Vite proxies `/api` to the backend.

## Configuration

- All backend config comes from **environment variables**, loaded via koanf with
  prefix `TD_`. Key mapping: `TD_MCP_SERVER_URL` → koanf key `mcp.server.url`
  (strip prefix, lowercase, `_`→`.`).
- Values live in the repo-root `.env`. `run-local.sh` exports them before
  starting the backend.
- New required config follows the existing pattern: add the key in
  `config_keys.go`, a `getX() (string, error)` that errors when unset (no silent
  defaults), wire it in `NewTelegramServiceConfig`, and add real checks in
  `validateConfig()` (e.g. `os.Stat` for paths) so failures surface at startup,
  not deep in the fx lifecycle.

## Database

- SQLite at `data/jobs.db`. Schema is applied by `models.ApplyMigrations` from
  embedded `services/internal/models/sql/*.up.sql`, in filename order, tracked in
  `schema_migrations` (reruns are no-ops).
- **The live schema can differ from the migration files** on existing dev DBs
  (columns added/dropped by later migrations, or hand-altered). Before writing
  SQL, verify the actual column nullability/enum against the running DB, not just
  the `.up.sql`.
- Several late-added `messages` columns are **nullable and unpopulated until a
  message is normalized/deduplicated** (`text_hash_lo`/`hi`, `simhash`,
  `duplicate_of`). Freshly ingested rows have them `NULL`, so scan through
  `sql.Null*` and treat `NULL` as the zero value — reading straight into
  `int64`/`string` panics with "converting NULL to ... is unsupported".
- `IN (?)` does **not** expand a slice in `database/sql`; build one `?` per value.
- Batch writes that must be atomic go in a single `tx` (see `persistResults`).

## LLM analyzer

- The local path spawns `llama-server` as a subprocess over a unix socket, with a
  GBNF grammar constraining output. The binary and model paths are config
  (`TD_LLAMA_SERVER_PATH`, `TD_LLAMA_MODEL_PATH`).
- Local runs require a host-compatible `llama-server`; build it with
  `iac/llama_cpp.sh` or point `TD_LLAMA_SERVER_PATH` at an existing binary.
- Grammars must bound every repeated element. An unbounded array (`x (","x)*`)
  lets a small model loop until it truncates the JSON. Bound with `{0,n}`.
- The `EstimateJob` handler uses the OpenAI Responses API and a JSON schema; its
  result is stored as JSON in `message_estimates.result` (`models.JobMatch`).

## Frontend

- Router uses `createWebHistory()`. Vite provides the required history fallback
  during local development.
- `VITE_*` values are **inlined at build time** from `ui/.env`. The local API
  base is `/api/v1/`, which Vite proxies to the backend.
- Table columns are built with `h()` render functions; keep the score/status
  colour bands consistent between the tables (`views/prescreen`, `views/channels`)
  and their expand cards (`components/MsgExpand.vue`, `components/ChannelExpand.vue`).

## Local runtime

- Keep the backend bound to `127.0.0.1:9092` for local use.
- Keep MCP bound to `127.0.0.1:9099`; `run-local.sh` aligns
  `TD_MCP_SERVER_URL` with it.
- Vite binds to `127.0.0.1:8080` and proxies `/api` to the backend.
- `TD_LLAMA_SERVER_PATH` must point to a host-compatible executable. The removed
  Alpine build is not usable on a glibc host.

## Style

- Go: idiomatic, error-wrapped (`fmt.Errorf("...: %w", err)`), gofmt-clean. Match
  the comment density of the file you are editing.
- Prefer fixing the root cause over defensive patches, but guard genuinely
  reachable nil/empty states (e.g. shutdown paths when a subprocess never
  started).
- Don't commit or push unless asked. This working tree is not a git repo by
  default in agent sessions — check before assuming git operations work.
