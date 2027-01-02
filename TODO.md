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
| `DOC` | **doc**uments | `archive`, `excel`, `pdf`, `file` — generating and handling files. Not this repository's documentation |
| `UTL` | **ut**i**l**ities | `conv`, `query`, `t`, `text`, `validator` — framework-free helpers |

**status** is `open` (§ *Not done*), `done` (§ *Done*, which holds the record) or
`refused` (§ *Decided against*).

| code | status | what it is |
|---|---|---|
| `HTP-001` | done | One response envelope and one `Err` funnel; stable `error_code` and `details` ride on non-5xx only |
| `HTP-002` | done | `http/health` reports the module versions the binary was built with, no I/O |
| `HTP-003` | done | `http/ratelimit` fixed-window limiter that charges auth failures only and bounds its keyspace |
| `HTP-004` | done | Coded validation helpers `Validation`, `AsInvalidRequest`, `WithDefaultCode` moved into `http/errors` instead of a third per-service copy |
| `HTP-005` | done | 401 and 403 bodies now carry `code` and a stable `error_code` (`UNAUTHORIZED`/`FORBIDDEN` by default); additive, no `message` key on the bare shape |
| `HTP-006` | done | kiokku and bistro dropped their `internal/validation` copies for `HTP-004`'s helpers; no response changed |
| `HTP-007` | open | Consumers bump kuery to the tag that ships `HTP-005` (medioa2, bistro, kiokku done); their UIs may then branch on `error_code` for 401/403 |
| `AUT-001` | done | `jwt` + `claims`: HS256 and RS256 access/refresh tokens, ULID `jti` |
| `AUT-002` | done | `auth`/`authv3` token middleware, including one that accepts tokens for several apps |
| `AUT-003` | done | `apikey`/`apikeyv3` inbound API-key auth over SHA-256 digests, fails closed |
| `AUT-004` | done | `rbac`/`rbacv3` route gates on the caller's permissions (`resource:action`) |
| `DAT-001` | done | `bun/db` driver factory (SQLite or Postgres) and `bun/migrate` pure-Go migration runner |
| `DAT-002` | done | `bun/tx` carries one transaction across several repositories through the context |
| `DAT-003` | done | `bun/pgtest` real Postgres per test from a migrated template database |
| `DAT-004` | done | `cache` (expire-after-access) and `presence` in-process stores |
| `DAT-005` | done | A SQLite path holding `#`, `?` or `%41` opened another file: `bun/db` now escapes it |
| `RUN-001` | done | `ctx`/`ctxv3` Fiber-locals bridge and request-scoped DI accessors, cloning the strings it lets escape |
| `RUN-002` | done | `log`, `simplelog` and `graceful` shutdown |
| `RUN-003` | done | `scheduler`, a DB-agnostic gocron wrapper for named jobs |
| `SDK-001` | done | Clients for medioa, memz, cron-job.org and Cloudflare R2 (presigned PUT, Stat) |
| `DOC-001` | done | `excel` and `pdf` report builders (maroto v2, Be Vietnam Pro) |
| `DOC-002` | done | `archive` lists a stored zip or 7z file and unpacks one file of a zip, by range reads and under limits |
| `DOC-003` | done | `file/wholefile` replaces a small file as a whole, so that it is never half written |
| `DOC-004` | done | `file/wholefile` replaces a file that is being read, on Windows too |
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
- `HTP-005` **401 and 403 bodies carry a stable code.** Raised 2026-12-11 out of
  `HTP-004`; closed 2026-12-11. A 401, and kuery's own auth/rbac 403s, answered a
  bare `{"error":"Unauthorized"}` / `{"error":"Forbidden"}`, and `Err` sent every
  status-401 error to that bare shape, so a 401 built with `WithCode` lost its code
  and no client could branch on an `error_code` for either status.
  **What shipped — additive only.** `Unauthorized(c)` answers
  `{"error":"Unauthorized","code":401,"error_code":"UNAUTHORIZED"}` and
  `Forbidden(c)` answers `{"error":"Forbidden","code":403,"error_code":"FORBIDDEN"}`
  (new `base.AuthResponse`). `Err` with a status-401 error answers the same bare
  401 body, its message still not forwarded, with the error's own code when it has
  one, else `UNAUTHORIZED`. `Err` with a status-403 error keeps the `base.Response`
  envelope (message, details), plus `"error":"Forbidden"` (new
  `base.Response.Error`, omitempty) and its own code, else `FORBIDDEN`. Every
  other status writes byte-identical JSON. The defaults are exported as
  `errors.CodeUnauthorized` / `errors.CodeForbidden`. Both Fiber packages
  identically; `auth`, `authv3`, `rbac`, `rbacv3` call the helpers and get the new
  shape with no change of their own.
  **Why no `message` key on the bare shape.** Clients already read `error` on
  401/403 and show their own wording when `message` is absent — gardener's login
  form shows `data.message` when present and would lose its Vietnamese fallback.
  `base.Response.Message` has no omitempty, which is why the bare shape is its own
  struct rather than the envelope. Keeping `error` makes the change additive: no
  consumer has to move in step with the tag (`HTP-007` is the optional uptake).
  → `http/base/models.go`, `http/errors/errors.go`, `http/fiber/response.go`,
  `http/fiberv3/response.go`; `TestAuthStatusesAnswerTheirExactBody` in both Fiber
  packages compares exact bodies, including the absence of `message` on 401 and
  the bare 403 and of `error` on a 400/404.
- `HTP-006` **kiokku and bistro use `HTP-004`'s helpers; their copies are gone.**
  Raised 2026-12-11 out of `HTP-004`; closed 2026-12-14. Each service bumped kuery
  v1.71.0 → v1.75.0, rewrote `validation.New` → `errors.Validation` and
  `validation.AsHTTP` → `errors.AsInvalidRequest`, switched the tests that
  asserted `*validation.Error` to `errors.Coded`, and deleted
  `internal/validation/`.

  | service | `New` | `AsHTTP` | files | PR |
  | --- | ---: | ---: | ---: | --- |
  | kiokku | **24** | **54** | **27** | kiokku #189 (`FND-016`) |
  | bistro | **32** | **39** | **18** | bistro #158 (`API-001`) |

  Counts match the 2026-12-11 survey exactly. **No response changed:** the
  wrap-chain difference (`AsInvalidRequest` finds a code inside a wrap,
  `AsHTTP` did not) was checked site by site in both services — every argument
  is a `Validate()`/`Parse()` result, a usecase `Validation`, or a Fiber bind
  error, none wrapped. Tests: kiokku 41 packages ok and bistro 38 ok, both with
  the DB lane forced on against a throwaway postgres:16. The same bump brought
  `HTP-005`'s 401/403 bodies; neither UI needed more than comment fixes (both
  branch on the status). Dated plans under each repo's
  `docs/superpowers/plans/` still name `internal/validation` — left as the
  record of their day.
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
- `DAT-005` **SQLite paths are escaped.** `bun/db` put `SQLitePath` into its
  `file:` URI as is, so in a directory named `a#b` or `a?b` the live database was a
  file named `a` beside it, with no error, and `a%41b` failed. Measured with modernc
  through `sqliteshim`: those 3 of 7 directory names failed before the escape, 0
  after. ⚠️ Callers pass the plain path; one that escapes it first now gets a
  double escape. → `bun/db/db.go`, `TestOpenSQLiteEscapesPath`.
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
- `DOC-002` **Archives.** `archive` reads the list at the end of a stored zip or
  7z file through a range-read function, and unpacks one file of a zip. It came
  out of medioa2's preview (`STO-016` there). Limits per call: 5 MB for an
  unpacked file, 10,000 entries, 16 MB read. The 7z list is parsed here rather
  than by `bodgit/sevenzip`, which does not bound what a crafted list unpacks
  to; the results matched that library on every sample archive it could open.
  Bounding how many archives are open at once is left to the service.
- `DOC-003` **Whole files.** `file/wholefile` writes beside a file, syncs and
  renames, so a crash leaves the old content or the new, never half of it; what an
  interrupted write left is cleared at the next start. It came out of
  blood-moon-night (`OPS-003` there). ⚠️ The directory is not synced: after a power
  cut the old content may be back. → `file/wholefile/`.
- `DOC-004` **Replacing a file somebody reads, on Windows.** `os.Rename` and
  `os.Remove` fail there while anybody has the file open, so two writers at once
  failed too. The writes now rename as Unix does, through `os.Root`, and
  `wholefile.Open` opens a file so that it can be replaced or removed meanwhile.
  It came out of blood-moon-night (`OPS-006` there). ⚠️ Only a reader who uses
  `Open` lets go: one that came by `os.Open`, or another program, still makes the
  write fail. → `file/wholefile/open_windows.go`.
- `UTL-001` **Framework-free helpers.** `conv` (including `FormatBytes`), `query`
  generic slice helpers, `t` numeric constraints, `text` Vietnamese diacritic
  folding and untrusted-text handling, `validator`. → `conv/`, `query/`, `t/`,
  `text/`, `validator/`.

## Not done

- [ ] `HTP-007` **Consumers bump kuery to the tag that ships `HTP-005`.** Raised
      2026-12-11 out of `HTP-005`.

      **What is left.** In every service that pins kuery (gardener, isme, medioa2,
      rainy, bistro, kiokku, cookbook, card-fight, tomatime — re-derive with
      `grep -rn 'kuery v1\.' */go.mod */templates`), bump to that tag and build.
      Done so far (2026-12-14): medioa2 (#124), bistro (#158), kiokku (#189).
      Nothing breaks without it: the change is additive and `error` stays. A UI
      may then branch on `error_code` for 401/403 instead of on the HTTP status or
      the `error` word.

      → each consumer's `go.mod`; `http/fiber/response.go`,
      `http/fiberv3/response.go`.

## Decided against — do not re-raise

Nothing has been argued down yet.
