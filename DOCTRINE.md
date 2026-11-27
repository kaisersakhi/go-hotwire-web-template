# Doctrine

The rules and conventions for this template and every project built from it.
Go has no framework to impose conventions, so this file does. When code and
doctrine disagree, fix one of them in the same change.

---

## 1. Philosophy

0. **Idiomatic, maintainable, readable Go, always.** This rule outranks every
   other one. Code is read far more often than it is written, so write Go the
   way the Go community writes it, and optimize for the next person reading it.
   Rails habits never justify un-Go-like code. In practice:
   - Clear is better than clever. A few plain lines beat a smart abstraction.
   - Small functions and small interfaces, with names that say what they do.
   - Handle every error where it happens; return early and keep the happy path
     unindented.
   - Accept interfaces, return structs. Make the zero value useful where you can.
   - No reflection, generics or goroutines unless the problem genuinely needs them.
   - A little copying is better than a little dependency or a premature
     abstraction.
   - Doc comments on every exported identifier, written as full sentences.
   - Follow [Effective Go](https://go.dev/doc/effective_go),
     [Go Code Review Comments](https://go.dev/wiki/CodeReviewComments) and the
     [Go Proverbs](https://go-proverbs.github.io). When this doctrine and
     idiomatic Go conflict, idiomatic Go wins and the doctrine gets fixed.
1. **Convention over configuration, written down.** Every recurring decision
   (where a file goes, how a handler is shaped, how errors map to statuses) is
   decided once, here.
2. **Explicit over magic.** No globals, no reflection-driven wiring, no DI
   container. Dependencies are passed through constructors and wired in
   `cmd/app/main.go`.
3. **Package by feature, not by type.** There are no top-level `services/`,
   `policies/`, `models/` packages. Each feature package holds its own service,
   policy, queries and types.
4. **Server-rendered HTML first.** The server renders HTML; Hotwire (Turbo +
   Stimulus) adds interactivity. No SPA, no JSON API unless a project needs one.
5. **Boring, well-known libraries.** Stdlib first. A dependency must earn its
   place and be widely used.
6. **The compiler is the first reviewer.** Prefer type-checked templates, typed
   config and typed IDs over strings and `any`.

---

## 2. Stack

| Concern            | Choice                                              |
|--------------------|-----------------------------------------------------|
| HTTP               | `net/http` + `go-chi/chi/v5`                        |
| Views              | `a-h/templ`                                         |
| Frontend           | Turbo + Stimulus through an import map (pinned versions), no bundler |
| CSS                | Plain CSS with custom properties; Tailwind optional per project |
| Static assets      | `embed.FS`, served under `/assets/`                 |
| Database access    | `uptrace/bun` (SQLite and Postgres dialects)        |
| SQLite driver      | `modernc.org/sqlite` (pure Go, no cgo)              |
| Postgres driver    | `jackc/pgx/v5/stdlib` (through `database/sql`)      |
| Migrations         | `pressly/goose`, embedded, one folder per dialect   |
| Sessions           | `alexedwards/scs/v2` (store matches the database)   |
| CSRF               | `http.CrossOriginProtection` (stdlib)               |
| Passwords          | `golang.org/x/crypto/argon2` (argon2id)             |
| Background jobs    | `riverqueue/river` (driver matches the database)    |
| Config             | env vars → typed struct (`caarlos0/env`)            |
| Logging            | `log/slog`                                          |
| Email              | `wneessen/go-mail` with templ templates (not yet in the template) |
| Browser tests      | `mxschmitt/playwright-go` (Chromium), behind the `e2e` build tag |
| Dev tools          | `templ`, `air` and `playwright` pinned as `go tool`s in go.mod; `Makefile` for tasks |

Adding a library outside this table requires a line in §13 (Decisions log)
saying why.

---

## 3. Layout

```
cmd/app/main.go                 # entrypoint: `serve` or `migrate`; wires every dependency
internal/
  config/                       # typed config from environment
  database/                     # Open(), the SQLite/Postgres switch, migrations runner
    migrations/sqlite/          # goose .sql files for SQLite
    migrations/postgres/        # goose .sql files for Postgres
  apperr/                       # shared domain errors (ErrNotFound, ValidationErrors, ...)
  auth/                         # users, password hashing, current user in context
  <feature>/                    # e.g. posts/ (one package per feature)
    <feature>.go                # domain types, validation, job args
    service.go                  # business logic
    policy.go                   # authorization rules
    queries.go                  # Bun queries for this feature
  jobs/                         # River workers (one file per job) and Register()
  testdb/                       # fresh, migrated database for tests
  web/
    e2e/                        # Playwright browser tests, one file per feature
    routes.go                   # every route in one file (like routes.rb)
    middleware/                 # cross-cutting concerns
    handlers/                   # base.go (error mapping, render, redirect) + one file per feature
    session/                    # sign-in/out and flash on top of scs
    paths/                      # URL helpers (paths.Post(id))
    turbo/                      # Turbo Stream / Frame helpers
    views/
      layouts/                  # base layout
      components/               # shared templ components (fields, ButtonTo)
      <feature>view/            # templ pages + presenters, e.g. postsview/
assets/                         # CSS and Stimulus controllers (embedded)
```

View packages are named `<feature>view` so they never clash with the feature
package they present (`postsview` imports `posts`).

**Dependency direction is one-way:**
`cmd → web → <feature> → database`. A feature package never imports `web`.
Feature packages may import `auth` (for the `User` type) but avoid importing
each other; if two features need each other, extract the shared piece.

---

## 4. Layer rules

Each Rails concept has one home. Do not blur them.

### Handlers (controllers): `internal/web/handlers`

- Do only this: **parse input → call one service method → render or redirect.**
- No SQL, no business rules, no authorization logic beyond calling the service.
- Signature: return `error`; a single adapter turns errors into responses (§7).
  ```go
  func (h *Posts) Create(w http.ResponseWriter, r *http.Request) error
  ```
- A handler struct holds its dependencies: `type Posts struct{ svc *posts.Service }`.
- Read the current user with `auth.CurrentUser(r.Context())`.

### Services (business logic): `internal/<feature>/service.go`

- One `Service` struct per feature, built with `NewService(deps...)`.
- Every method takes `ctx context.Context` first and the acting user second
  when authorization applies: `Publish(ctx, actor, id)`.
- **Services enforce policies.** Never rely on the handler or view to check.
- Services own transactions (`db.RunInTx`). A job enqueued as part of a
  change is enqueued inside the same transaction.
- Return domain types and domain errors, never HTTP concepts.

### Policies (authorization): `internal/<feature>/policy.go`

- Plain, pure functions: `func CanEdit(u auth.User, p Post) bool`.
- No database access, no context, no side effects. If a rule needs data, the
  service loads it and passes it in.
- Called by services (enforcement) and by presenters (show/hide UI).
- Named `Can<Verb>`. Every policy has a table-driven test.

### Queries: `internal/<feature>/queries.go`

- All database access for a feature lives here, as unexported functions or
  methods taking `bun.IDB` (so they work inside or outside a transaction).
  ```go
  func listPublished(ctx context.Context, db bun.IDB, limit int) ([]Post, error)
  ```
- Only portable SQL (§5). Dialect-specific code goes behind a clearly named
  function with a `switch db.Dialect().Name()`.
- Named by intent (`listPublished`, `findBySlug`), not by SQL (`selectWhere`).

### Domain types (models): `internal/<feature>/<feature>.go`

- Structs with `bun` tags. Methods hold behavior that needs no I/O
  (`p.IsPublished()`, `p.Validate()`).
- Validation returns `ValidationErrors` (a `map[string]string`, field → message).
- No callbacks, no hidden queries. Saving is the service's job.

### Presenters: `internal/web/views/<feature>view/`

- View-model structs built by the handler from domain types + current user:
  ```go
  type PostView struct {
      posts.Post
      CanEdit bool
  }
  func (v PostView) PublishedAgo() string
  ```
- All formatting (dates, money, pluralization, CSS class choices) lives here,
  not in templates and not in domain types.
- Templates receive presenters, never raw service results with logic to apply.

### Views: `internal/web/views` (templ)

- Templates only render. No calls to services or the database.
- Shared UI goes in `components/`. Page templates wrap a layout from `layouts/`.
- Every form includes the shared `components.ErrorSummary` and `components.Input` / `components.TextArea`.

### Jobs: `internal/jobs`

- Job arguments (`<Name>Args` with `Kind()`) live in the feature package that
  enqueues them, so services can enqueue without importing `jobs`.
- Workers live in `internal/jobs`, one file per job, registered in `Register`.
- Workers call services; they do not contain business logic themselves.
- Jobs must be idempotent: safe to run twice.
- By default `app serve` works jobs in the web process (`MODE=all`). To split
  them out, run one process with `MODE=web`, which only enqueues, and another
  with `MODE=worker`, which only works jobs. Split only on Postgres; on SQLite both processes would contend for
  the single write lock.

### Middleware (concerns): `internal/web/middleware`

- Cross-cutting only: logging, recovery, sessions, current user, CSRF,
  `RequireUser`, `RequireAdmin`.
- Applied to route groups in `routes.go`, never inside handlers.

---

## 5. Database

### One codebase, two databases

- SQLite is the default. Postgres is selected by setting
  `DATABASE_URL=postgres://...`. `database.Open` picks the driver, Bun dialect,
  migration folder, session store and River driver from the URL scheme.
- **The dialect switch lives in exactly one place:** `internal/database` and the
  wiring in `main.go`. Feature code never checks which database it runs on,
  except through an explicitly named dialect-specific query (§4 Queries).

### Portable SQL rules

Write queries that run unchanged on both databases:

- Use Bun's query builder and `?` placeholders. Never hand-write `$1`.
- Allowed column types: integer, text, boolean, real, timestamps (stored by
  Bun as `time.Time`). No `jsonb`, arrays, enums or `uuid` columns in shared code.
- Primary keys: `int64` auto-increment (`bun:",pk,autoincrement"`).
- No `ILIKE` (use `LOWER(x) LIKE LOWER(?)`), no `DISTINCT ON`, no
  Postgres-only functions.
- Timestamps are always UTC.

### Migrations

- Two folders: `migrations/sqlite` and `migrations/postgres`. Every migration
  exists in both, with the same number and name.
- Migrations are SQL, never Go. Never edit a migration that has run anywhere
  except your machine; add a new one.
- When a project commits to one database, delete the other folder and the
  unused branch in `database.Open`.

### SQLite in production

SQLite is a valid production choice. `database.Open` always sets
WAL mode, `busy_timeout`, `foreign_keys=ON`, and a single writer connection.
Back up with Litestream. Move to Postgres when you need more than one app
server or Postgres-only features.

---

## 6. Hotwire

- **Successful form submit → `303 See Other` redirect.** Always.
- **Validation failure → re-render the form with `422 Unprocessable Entity`.**
  Turbo ignores a `200` response to a form submission.
- **Turbo Frames:** render the full page; Turbo extracts the matching
  `<turbo-frame id>`. Frame IDs come from a helper (`turbo.DOMID("post", p.ID)`),
  never hand-built strings.
- **Turbo Streams:** use `turbo.Stream(w, r, ...)`, which sets
  `Content-Type: text/vnd.turbo-stream.html`. Respond with streams only when
  `turbo.WantsStream(r)` is true; always keep a redirect fallback.
- **Stimulus:** one controller per file in `assets/controllers/`, named
  `<name>_controller.js`. Controllers sprinkle behavior; they don't fetch data
  or render lists.
- No other JavaScript framework.

---

## 7. Errors

- Errors are values. Wrap with context: `fmt.Errorf("publish post %d: %w", id, err)`.
- Domain errors are sentinel or typed errors in the feature package or a shared
  `internal/apperr` package: `ErrNotFound`, `ErrForbidden`, `ErrConflict`,
  and `ValidationErrors`.
- The handler adapter maps them in **one place**:

  | Error              | Response                                 |
  |--------------------|------------------------------------------|
  | `ValidationErrors` | handler re-renders the form, `422`       |
  | `ErrNotFound`      | `404` page                               |
  | `ErrForbidden`     | `403` page                               |
  | `ErrUnauthorized`  | redirect to sign-in                      |
  | anything else      | log with `slog`, `500` page              |

- Never `panic` for control flow. The recovery middleware is a last resort.
- Never show internal error text to users.

---

## 8. Authentication and authorization

- Authentication is hand-rolled in `internal/auth`, like Rails 8's generator:
  sign up, sign in, sign out, and (once email is added) password reset by
  emailed token.
- Passwords are hashed with argon2id. Reset tokens are random, stored hashed,
  and expire.
- Sessions are server-side (scs). Renew the session token on sign-in and
  sign-out.
- The current user is loaded by middleware and stored in the request context
  under an unexported typed key. Read it only through `auth.CurrentUser(ctx)`.
- Authorization is policies (§4), enforced in services. A route protected only
  by `RequireUser` is not authorized; it is only authenticated.

---

## 9. Configuration

- All configuration comes from environment variables, parsed once at startup
  into `config.Config`. Missing required values fail startup immediately.
- `.env` is for local development only and never committed; `.env.example`
  is committed and lists every variable.
- Nothing reads `os.Getenv` outside `internal/config`.

---

## 10. Routing

- Every route is declared in `internal/web/routes.go`, grouped by access level
  (public, signed-in, admin).
- RESTful names and paths, Rails style:

  | Method | Path               | Handler   |
  |--------|--------------------|-----------|
  | GET    | `/posts`           | `Index`   |
  | GET    | `/posts/new`       | `New`     |
  | POST   | `/posts`           | `Create`  |
  | GET    | `/posts/{id}`      | `Show`    |
  | GET    | `/posts/{id}/edit` | `Edit`    |
  | PATCH  | `/posts/{id}`      | `Update`  |
  | DELETE | `/posts/{id}`      | `Delete`  |

  Other state changes on a resource are `PATCH` to a named action, such as
  `PATCH /posts/{id}/publish`.
- HTML forms can only send GET and POST, so a form for PUT, PATCH or DELETE
  POSTs and includes `@components.MethodField(http.MethodDelete)` (or uses
  `components.ButtonTo`, which takes the method). `middleware.MethodOverride`
  reads the hidden `_method` field and rewrites the method before routing.
  This works with and without JavaScript, because Turbo submits the field as
  is. Only POST is overridden; GET is never turned into anything else.
- Path helpers live in `internal/web/paths` (`paths.Post(id)`), so URLs are
  never hand-built in templates.

---

## 11. Testing

- Stdlib `testing` only, table-driven where it fits. No assertion framework
  beyond small local helpers.
- **Policies:** pure unit tests, every rule.
- **Services:** tested against a real database (SQLite in-memory by default;
  Postgres in CI when a project uses it). Each test gets a fresh database or a
  rolled-back transaction.
- **Handlers:** `httptest` against the full router, asserting status, redirect
  location and key HTML fragments.
- **Every UI behavior is checked in a real browser with Playwright.** If a
  person can see it or do it (a page, a form and its errors, a link, a
  button, a Turbo Frame swap, a Turbo Stream update, a Stimulus controller,
  a confirm dialog), an end-to-end test in `internal/web/e2e` clicks through
  it. A UI change without one is not done. Handler tests prove the server
  answers correctly; browser tests prove the page actually works, which
  `httptest` cannot (it runs no JavaScript).
  - One file per feature (`posts_test.go`), each starting with
    `//go:build e2e`. `newPage(t)` gives every test the full router on a
    fresh database and its own browser context, so tests never share state.
  - Find elements the way a person does: by role, label and visible text
    (`button(page, "Publish")`, `field(page, "Title")`). Use CSS selectors
    only for things with no accessible name, and then only DOM IDs from
    `turbo.DOMID`.
  - Assert with Playwright's `expect`, which retries until the page matches.
    Never `time.Sleep` and never read the DOM and compare by hand. This is the
    one assertion library allowed: without retries, tests race Turbo.
  - Test what the user sees, not how it is built: the flash says "Post
    created.", the row says "Published" and the URL did not change.
  - Set up state through the UI with small helpers (`signUp`, `createPost`);
    reach for the database directly only when the UI cannot get there.
  - `make test` stays fast and browser-free. `make e2e` runs the browser
    tests (`HEADED=1` to watch them); run it before every UI commit, and CI
    runs both (`make e2e-install` first; on Linux CI use
    `go tool playwright install --with-deps chromium`).
- No mocks of the database. Define interfaces only where a test needs to
  replace something external (email, payment, HTTP APIs).

---

## 12. Naming and style

- `gofmt`, `go vet` and `staticcheck` pass on every commit.
- Package names are short, lowercase, singular-ish nouns matching the folder:
  `posts`, `auth`, `jobs`. No `utils`, `helpers`, `common`, `models`.
- Constructors are `NewX`. Avoid stutter: `posts.Service`, not
  `posts.PostService`.
- Interfaces are defined where they are used, kept small, and named for
  behavior (`Mailer`, `Clock`).
- Generated code (`*_templ.go`) is committed, so a plain `go build` works.

---

## 13. Adding a feature (checklist)

1. Migrations in both `migrations/sqlite` and `migrations/postgres`.
2. `internal/<feature>/`: types + validation, `queries.go`, `policy.go`,
   `service.go`, with tests for policy and service.
3. `internal/web/views/<feature>/`: presenters and templ pages.
4. `internal/web/handlers/<feature>.go`: thin handlers.
5. Routes in `routes.go`, path helpers in `paths`.
6. Wire the service and handler in `cmd/app/main.go`.
7. Handler tests.
8. Playwright tests in `internal/web/e2e/<feature>_test.go` for every page,
   form and interaction the feature adds (§11). `make e2e` passes.

---

## 14. Decisions log

Record any deviation from this doctrine or addition to the stack here, newest
first: date, decision, reason.

- _2026-11-27_: Every UI behavior is covered by a Playwright test. Using
  `mxschmitt/playwright-go` (the Go port, maintained by a Playwright core
  developer) rather than Node's `@playwright/test`, so tests stay in Go with
  stdlib `testing`, reuse `testdb` and run the router in-process, and the
  template needs no `package.json`. Trade-off: no Playwright Test runner
  features (UI mode, HTML report, sharding); traces are still available
  through the browser context's tracing API. The tests sit behind the `e2e`
  build tag so `go test ./...` needs no browser.
- _2026-11-17_: Jobs run in the web process by default; `MODE=web` and
  `MODE=worker` move them to a separate process from the same binary,
  so splitting is a deploy change, not a code change.

- _2026-11-14_: Password reset and email (`internal/mail`) are not in the
  template yet. Add them together: reset needs a mailer.
- _2026-11-14_: Plain CSS instead of Tailwind in the template, so it runs with
  no extra binary. Projects may add the Tailwind standalone CLI.
- _2026-11-14_: Turbo and Stimulus load from jsDelivr through an import map
  with pinned versions. A project that must not depend on a CDN vendors the
  two files into `assets/js/vendor/` and points the import map there.
- _2026-11-14_: Postgres is reached through pgx's `database/sql` driver, so
  Bun, goose, scs and River all share one `*sql.DB` on either database.
  River on Postgres therefore polls instead of using LISTEN/NOTIFY.
- _2026-11-14_: Bun instead of sqlc, so one codebase runs on SQLite and
  Postgres. Trade-off: fewer compile-time SQL checks.
