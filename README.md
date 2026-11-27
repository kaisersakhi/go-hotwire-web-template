# Go web template

A starting point for server-rendered Go web apps with Rails-style
conventions: chi, templ, Hotwire (Turbo + Stimulus), Bun on SQLite or
Postgres, River background jobs, and hand-rolled authentication.

**Read [DOCTRINE.md](DOCTRINE.md) first.** It is the rulebook for where code
goes and how it is written.

## Quick start

Requires Go 1.26.2+ (the version in go.mod). Nothing else is needed to run
the app: SQLite is built in, and `templ`, `air` and `playwright` run through
`go tool`. The browser tests download Chromium once, and Postgres is optional
through Docker.

```bash
cp .env.example .env
make run          # generate templates, migrate, serve on http://localhost:3000
make dev          # same, with live reload
make test         # unit, service and handler tests
make e2e-install  # once per machine: download Chromium for the browser tests
make e2e          # Playwright browser tests (HEADED=1 to watch)
make help         # every task
```

<!-- template:new:start -->
## Starting a new project from this template

Click **Use this template** on GitHub, or clone it and start a fresh history:

```bash
git clone --depth 1 <this repository's URL> blog
cd blog
rm -rf .git && git init
```

Then name the project:

```bash
make new MODULE=github.com/you/blog              # NAME=blog, TITLE="Blog" are derived
make new MODULE=github.com/you/blog TITLE="Acme Blog"
```

This renames the Go module and every import, the brand in the layout ("App"),
and the Postgres user and database (`app_development`), plus `.env` if it
exists. It then regenerates templates, checks the build, and removes itself
along with this section and the `new` Makefile target.

<!-- template:new:end -->
## First steps

- Keep `internal/posts` as a reference until your first feature exists, then
  delete it with its views, handlers, routes, migrations, job and browser
  tests (`internal/web/e2e/posts_test.go`).
- Follow the "Adding a feature" checklist in DOCTRINE.md.

## Switching to Postgres

```bash
docker compose up -d
```

Set `DATABASE_URL=postgres://app:app@localhost:5432/app_development?sslmode=disable`
in `.env`, then `make run`. The same code runs on both. Once a project commits
to one database, delete the other migrations folder and the unused branches
in `internal/database`.

## What's included

- Sign up, sign in, sign out (argon2id passwords, server-side sessions)
- A `posts` feature showing every layer: service, policy, queries, presenter,
  templ views, a Turbo Frame (inline edit) and a Turbo Stream (publish)
- A River job enqueued in the same transaction as the change that caused it
- CSRF protection via `http.CrossOriginProtection`
- Tests: policies, services against a real database, and the full router
- Playwright browser tests for every UI flow: sign up/in/out, forms and
  their errors, the Turbo Frame and Stream, the Stimulus flash, confirm dialogs

Not yet included: email and password reset (see the decisions log in
DOCTRINE.md).
