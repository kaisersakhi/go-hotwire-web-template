# Go web template

A starting point for server-rendered Go web apps with Rails-style
conventions: chi, templ, Hotwire (Turbo + Stimulus), Bun on SQLite or
Postgres, River background jobs, and hand-rolled authentication.

**Read [DOCTRINE.md](DOCTRINE.md) first.** It is the rulebook for where code
goes and how it is written.

## Quick start

Requires Go 1.26+. Nothing else: SQLite is built in, and `templ` and `air`
run through `go tool`.

```bash
cp .env.example .env
make run        # generate templates, migrate, serve on http://localhost:3000
make dev        # same, with live reload
make test
make help       # every task
```

## Starting a new project from this template

1. Copy the folder and rename the module:
   ```bash
   go mod edit -module github.com/you/project
   grep -rl 'example.com/app' --include='*.go' --include='*.templ' . | xargs sed -i '' 's#example.com/app#github.com/you/project#g'
   make generate
   ```
2. Keep `internal/posts` as a reference until your first feature exists, then
   delete it with its views, handlers, routes, migrations and job.
3. Follow the "Adding a feature" checklist in DOCTRINE.md.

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

Not yet included: email and password reset (see the decisions log in
DOCTRINE.md).
