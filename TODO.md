# TODO

A short index of what is done and what is not in `github.com/vukyn/kuery`. It is
deliberately **thin**: nothing here explains a package's design, because that
already lives in `CLAUDE.md` § *Architecture* (the table of packages and the traps
each one carries), in the packages' own doc comments, and in `memory/` (one
hard-learned fact per file). This file exists so that "what is left" can be read in
a minute.

There is no `docs/decisions.md` in this repository, so a finished entry keeps its
full record inside its `## Done` paragraph.

⚠️ **This file goes stale and almost nothing else in the repository is hand-kept.**
The code is tested and the package docs sit beside the code they describe. A
hand-kept list is the one thing that can quietly become a lie.
**When you finish something, tick it here in the same commit.**

⚠️ **Refer to an entry by its CODE, never by its position in the file.** Every item
below carries one — `HTP-004`, `DAT-002` — and § *The codes* says what the areas
mean and why a code is never reused.

⚠️ **`## Not done` is open work only.** Finishing something moves it, in the same
commit, to `## Done`.

## The codes

Every entry carries a **tracking code** — `AREA-NNN` — and the sections below are
addressed by it.

**A code is permanent.** Assigned once; unchanged when the item is finished, moved
or refused; **never reused** — so a code in a commit message, a PR or a consumer's
note keeps meaning what it meant.

**Anything new gets one, at the moment it is written down.** A feature and a bug
are numbered the same way and out of the same sequence: the area says what the
subject is and the checkbox says whether it is open. Take the next free number
**by reading the index below**, not by counting entries — a retired number is still
spent.

⚠️ **A bug fixed in the same sitting it was found still gets a code**, entered
straight in as `done` with its measurements.

⚠️ **The area is about the SUBJECT, not the package the fix lands in.** A Fiber v3
twin of an HTTP helper is still `HTP`; a consumer migration onto a kuery package
takes the area of that package.

| area | short for | what it covers |
|---|---|---|
| `HTP` | **h**t**tp** | `http/{base,errors,fiber,fiberv3,health,ratelimit}`, `recover`/`recoverv3`, `middleware/gin` — the response envelope, error constructors and codes, request-path middleware that is not about identity |
| `AUT` | **aut**h | `auth`/`authv3`, `apikey`/`apikeyv3`, `rbac`/`rbacv3`, `jwt`, `claims`, `cryp` — who the caller is and what they may do, plus the crypto it rests on |
| `DAT` | **dat**a | `bun/{db,hooks,migrate,pgtest,query,tx}`, `cache`, `presence` — databases, migrations, transactions, test databases, in-process stores |
| `RUN` | **run**time | `ctx`/`ctxv3`, `graceful`, `log`, `simplelog`, `monitor`, `scheduler`, `network` — process lifecycle, logging, the Fiber-locals ↔ `context.Context` bridge, scheduled jobs |
| `SDK` | client **SDK**s | `medioa`, `memz`, `cronjoborg`, `storage/r2` — clients for other services and external APIs |
| `DOC` | **doc**uments | `excel`, `pdf`, `file` — generating and handling files. Not this repository's documentation |
| `UTL` | **ut**i**l**ities | `conv`, `query`, `t`, `text`, `validator` — framework-free helpers |

**status** is `open` (§ *Not done*), `done` (§ *Done*, which holds the record) or
`refused` (§ *Decided against*).

| code | status | what it is |
|---|---|---|
| `HTP-001` | done | One response envelope and one `Err` funnel; stable `error_code` and `details` ride on non-5xx only |
| `HTP-002` | done | `http/health` reports the module versions the binary was built with, no I/O |
| `HTP-003` | done | `http/ratelimit` fixed-window limiter that charges auth failures only and bounds its keyspace |
| `HTP-004` | done | Coded validation helpers `Validation`, `AsInvalidRequest`, `WithDefaultCode` moved into `http/errors` instead of a third per-service copy |
| `HTP-005` | open | 401 and kuery's auth/rbac 403 answer a bare `{"error":...}` while every other error uses the envelope — kept deliberately, unmeasured consumer impact |
| `HTP-006` | open | kiokku and bistro still carry their own `internal/validation` copies of `HTP-004` |
| `AUT-001` | done | `jwt` + `claims`: HS256 and RS256 access/refresh tokens, ULID `jti` |
| `AUT-002` | done | `auth`/`authv3` token middleware, including one that accepts tokens for several apps |
| `AUT-003` | done | `apikey`/`apikeyv3` inbound API-key auth over SHA-256 digests, fails closed |
| `AUT-004` | done | `rbac`/`rbacv3` route gates on the caller's permissions (`resource:action`) |
| `DAT-001` | done | `bun/db` driver factory (SQLite or Postgres) and `bun/migrate` pure-Go migration runner |
| `DAT-002` | done | `bun/tx` carries one transaction across several repositories through the context |
| `DAT-003` | done | `bun/pgtest` real Postgres per test from a migrated template database |
| `DAT-004` | done | `cache` (expire-after-access) and `presence` in-process stores |
| `RUN-001` | done | `ctx`/`ctxv3` Fiber-locals bridge and request-scoped DI accessors, cloning the strings it lets escape |
| `RUN-002` | done | `log`, `simplelog` and `graceful` shutdown |
| `RUN-003` | done | `scheduler`, a DB-agnostic gocron wrapper for named jobs |
| `SDK-001` | done | Clients for medioa, memz, cron-job.org and Cloudflare R2 (presigned PUT, Stat) |
| `DOC-001` | done | `excel` and `pdf` report builders (maroto v2, Be Vietnam Pro) |
| `UTL-001` | done | `conv`, `query`, `t`, `text` (Vietnamese diacritic folding), `validator` |

## Done

The honest record is the git history; the grouping below is only so the shape is
readable. One paragraph per capability — and, since there is no decisions doc, the
record of anything closed here.

- `HTP-001` **Response envelope and error funnel.** `http/fiber` (Fiber v2) and
  `http/fiberv3` write `base.Response` from `OK` and `Err`. `Err` maps an
  `errors.Error`'s status; a 5xx and any non-`Error` value are logged server-side
  and answered with a generic body. The optional `Coded` and `Detailed` interfaces
  add `error_code` and `data` on non-5xx responses only, so a code never names the
  subsystem that failed. ⚠️ `Coded` and `Detailed` are separate from `Error` on
  purpose — `TestErrorInterfaceStaysTwoMethods` fails if someone merges them.
  → `http/errors/errors.go`, `http/fiber/response.go`, `http/fiberv3/response.go`.
- `HTP-002` **Deployment verification.** `http/health` reads
  `debug.ReadBuildInfo()` and reports the module versions the running binary was
  built with, plus fly machine/image when set. ⚠️ It does no I/O by design: a
  DB-pinging health check would wake a suspended Postgres on every probe.
  → `http/health/`, `CLAUDE.md` § *Architecture*.
- `HTP-003` **Rate limiting.** `http/ratelimit` is a fixed-window in-memory limiter
  whose default predicate charges 401/403 only, bounded by `MaxKeys`, deleting an
  entry refunded to zero. ⚠️ It clones the key — Fiber strings alias fasthttp's
  buffer. → `http/ratelimit/`.
- `HTP-004` **Coded validation failures live in `http/errors`.** Added 2026-12-11.
  `Validation(code, message)` builds a failure that satisfies `error` and `Coded`
  (not `Error` — it has no status until it becomes one); `AsInvalidRequest(err)`
  turns any error into a 400, keeping the code of the first `Coded` it reaches
  through `errors.As` when that code is non-empty, and returns nil for nil;
  `WithDefaultCode(err, code)` fills an empty code on one of this package's errors
  and never overwrites one, leaving foreign errors and nil untouched.
  **Why here.** kiokku and bistro had each grown an identical
  `internal/validation` package (`New`, `AsHTTP`), and a third service was about to
  need the same thing to attach stable codes to every 4xx. The platform shared-code
  rule forbids a third copy, so the helper moved into kuery.
  **One deliberate difference from the copies:** their `AsHTTP` type-asserted the
  top-level error, so a wrapped validation failure lost its code; this version
  walks the wrap chain. Every input the copies coded is still coded the same way.
  ⚠️ Passing a `Validation` error straight to `Err` answers a 500 — it is not an
  `Error`. It must go through `AsInvalidRequest` first.
  → `http/errors/errors.go`; `TestAsInvalidRequestKeepsTheValidationCode`,
  `TestAsInvalidRequestFindsACodeInsideAWrap`, `TestWithDefaultCodeNeverOverwrites`,
  and in both Fiber packages `TestAValidationCodeReachesTheResponse`,
  `TestADefaultCodeOnA5xxStaysAbsent`.
- `AUT-001` **Tokens.** `jwt` generates and validates HS256 and RS256 tokens over
  `claims`, with a ULID `jti` from `cryp` (crypto/rand entropy). → `jwt/`,
  `claims/`, `cryp/`.
- `AUT-002` **Token middleware.** `auth`/`authv3` validate the bearer token, load
  claims into Fiber locals, and can accept tokens issued for several apps.
  → `auth/`, `authv3/`.
- `AUT-003` **Machine callers.** `apikey`/`apikeyv3` compare SHA-256 digests in
  constant time across every configured key; an empty key list rejects every
  request. `ParseKeys` never echoes the value it refuses. → `apikey/`, `apikeyv3/`.
- `AUT-004` **Permissions.** `rbac`/`rbacv3` gate a route on one permission or
  any of several (`Perm(resource, action)` builds the code), reading the
  permissions the service's auth middleware put into Fiber locals.
  → `rbac/`, `rbacv3/`.
- `DAT-001` **Databases and migrations.** `bun/db` opens SQLite or Postgres from one
  factory (empty `SSLMode` means `require`, failing closed); `bun/migrate` runs
  pure-Go, one-file-per-migration histories; `bun/hooks` logs queries without
  inlined values. → `bun/db/`, `bun/migrate/`, `bun/hooks/`,
  `memory/postgres-sslmode-default-is-require.md`.
- `DAT-002` **Cross-repository transactions.** `bun/tx` carries the tx in the
  context; a nested `RunInTx` joins the outer one. ⚠️ A repository writing through
  its `*bun.DB` instead of `Conn` escapes the tx silently. → `bun/tx/`.
- `DAT-003` **Real Postgres in tests.** `bun/pgtest` starts one container per test
  binary, migrates a template once and clones it per test. ⚠️ An unreachable Docker
  fails the test; only `-short` skips. → `bun/pgtest/`.
- `DAT-004` **In-process stores.** `cache` (otter, TTL reset on read) and
  `presence` (group → member → last-seen with TTL expiry). → `cache/`, `presence/`,
  `memory/kuery-cache-expire-after-access.md`.
- `RUN-001` **Request context bridge.** `ctx`/`ctxv3` move user/token/client values
  between Fiber locals and `context.Context` and expose the request-scoped DI
  container. ⚠️ The user-agent and client-IP getters clone their strings;
  `ctx/context_test.go` fails if either clone is removed. → `ctx/`, `ctxv3/`.
- `RUN-002` **Logging and shutdown.** `log` (zerolog, chainable, plus the
  `SimpleLogger` interface other packages accept), `simplelog`, and `graceful`
  signal-driven shutdown. → `log/`, `simplelog/`, `graceful/`.
- `RUN-003` **Scheduled jobs.** `scheduler` wraps gocron for named jobs without
  tying them to a database. → `scheduler/`.
- `SDK-001` **Service and API clients.** `medioa`, `memz`, `cronjoborg` (jobs CRUD
  and history), and `storage/r2` (presigned PUT and object Stat for browser
  uploads). → `medioa/`, `memz/`, `cronjoborg/`, `storage/r2/`.
- `DOC-001` **Reports.** `excel` and `pdf` (maroto v2 with Be Vietnam Pro), plus
  `file` helpers. → `excel/`, `pdf/`, `memory/kuery-excel-pdf-report-libs.md`.
- `UTL-001` **Framework-free helpers.** `conv` (including `FormatBytes`), `query`
  generic slice helpers, `t` numeric constraints, `text` Vietnamese diacritic
  folding and untrusted-text handling, `validator`. → `conv/`, `query/`, `t/`,
  `text/`, `validator/`.

## Not done

- [ ] `HTP-005` ⚠️ **A 401, and kuery's own auth/rbac 403s, answer a bare
      `{"error":"Unauthorized"}` / `{"error":"Forbidden"}` while every other error
      answers the `base.Response` envelope.** Raised 2026-12-11 out of `HTP-004`,
      while preparing stable error codes for every 4xx.

      **What is wrong.** `http/fiber` and `http/fiberv3` `Unauthorized(c)` /
      `Forbidden(c)` write `fiber.Map{"error": ...}`. `Err` routes any status-401
      error to `Unauthorized(c)`, so a 401 built with `WithCode` loses its code;
      a 403 that goes through `Err` gets the envelope, but `auth`, `authv3`, `rbac`
      and `rbacv3` call `Forbidden(c)` directly and get the bare shape. A client
      therefore needs two parsers, and cannot branch on an `error_code` for either
      status.

      **The evidence.** Direct bare-shape call sites inside kuery, counted with
      `grep -rn -E 'Unauthorized\(c|Forbidden\(c'` excluding tests and the two
      definitions: **11** (`auth` 4, `authv3` 3, `rbac` 2, `rbacv3` 2), plus the
      401 branch of `Err` in both Fiber packages. Consumer services calling the
      bare helpers themselves, by the same grep over `*/internal` on 2026-12-11:
      gardener, isme, medioa2, rainy. How many client parsers depend on the bare
      `error` key: **unmeasured**.

      ⚠️ **Kept deliberately for now.** Changing the shape touches every consumer's
      server and every client that reads `error`; it is a coordinated sweep, not a
      kuery-only fix, and must not ride along with an unrelated change.

      **Why it is a sweep and not a step.** The new shape has to ship behind a
      kuery tag, then every consumer and its UI move together.

      → `http/fiber/response.go`, `http/fiberv3/response.go`, `auth/auth.go`,
      `authv3/auth.go`, `rbac/rbac.go`, `rbacv3/rbac.go`.

- [ ] `HTP-006` **kiokku and bistro still carry their own `internal/validation`
      copies of the helpers `HTP-004` moved here.** Raised 2026-12-11 out of
      `HTP-004`.

      **What is left.** In each service: bump kuery to the tag that ships
      `HTP-004`, replace `validation.New` with `pkgErr.Validation` and
      `validation.AsHTTP` with `pkgErr.AsInvalidRequest`, switch tests that assert
      `*validation.Error` to the `pkgErr.Coded` interface, then delete
      `internal/validation/`.

      **The evidence.** Non-test call sites counted with grep on 2026-12-11:

      | service | `AsHTTP` | `New` | files importing it | tests asserting `*validation.Error` |
      | --- | ---: | ---: | ---: | ---: |
      | kiokku | **54** | **24** | **27** | **2** |
      | bistro | **39** | **32** | **20** | **2** |

      ⚠️ **Not a pure rename.** `AsInvalidRequest` also finds a code inside a wrap
      chain, where `AsHTTP` did not. A wrapped failure that used to arrive as a
      plain 400 will now carry its code — strictly more information, but check any
      client test that pinned the old absence.

      → `kiokku/internal/validation/validation.go`,
      `bistro/internal/validation/validation.go`, `http/errors/errors.go`.

## Decided against — do not re-raise

Nothing has been argued down yet.
