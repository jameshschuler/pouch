# Pouch

Book wishlists, shared by link so people can buy for you. See [PLAN.md](PLAN.md).

## Layout

- `apps/api`: Go API (Chi).
- `apps/web`: TanStack Start web app (shadcn/ui, Base UI).

## Run both

Set up each app's `.env` first (below). Then, from the repo root:

```sh
pnpm install             # also installs apps/web
pnpm dev                 # API on :8080, web on :3000
```

Ctrl-C stops both. If one fails to start (including port 3000 already being in use), the other stops too.

## API

Copy `.env.example` to `.env` and fill it in. Go doesn't read `.env` itself, so the commands that need it load it in a subshell. That keeps the database URL and keys out of your terminal's environment.

```sh
cd apps/api
(set -a && . ./.env && go run ./cmd/migrate up)   # also: down, reset, status
(set -a && . ./.env && go run ./cmd/server)       # http://localhost:8080/health
go test ./...
golangci-lint run ./...
```

All tables live in the `pouch` schema. Migrations are in `apps/api/migrations` and run each time the API starts, before the server.

### Login emails

Logging in with an emailed code needs a one-time Resend and Supabase setup, shared by every app in the Supabase project. The steps are in [docs/specs/email-login.md](docs/specs/email-login.md#one-time-setup-shared-by-every-app-in-the-supabase-project). "Confirm email" must be on.

### Database login

The API connects as `pouch_api`, a login that owns the `pouch` schema and nothing else. It can't read or change other schemas in the same database, like `swol` or `cubby`, including `auth`.

Supabase won't let `postgres` share `auth.users`, so `pouch_api` can't create foreign keys to it. The ones `postgres` created keep working: deleting a Supabase user still removes their memberships and clears "added by" on their items. Anything that adds a new one has to run as `postgres`.

If `pouch_api` is already set up, as it is on the live project, there's nothing to do.

New Supabase project:

1. In the Supabase SQL editor, run [`apps/api/sql/api-role.sql`](apps/api/sql/api-role.sql). It creates the login and the `pouch` schema.
2. Run the migrations as `postgres` (`go run ./cmd/migrate up` from `apps/api`). Several of them add foreign keys to `auth.users`.
3. Run `api-role.sql` again to hand the new tables to `pouch_api`. It's safe to run any number of times.
4. Give it a password: `alter role pouch_api password '<password>';`. A hex password (`openssl rand -hex 32`) needs no escaping in the connection URL.
5. Point `DATABASE_URL` at it, in `apps/api/.env` and on Render. Use the pooler in session mode (port 5432) with the username `pouch_api.<project-ref>`. From then on, the API runs migrations as `pouch_api`.

A later migration that adds a foreign key to `auth.users` runs as `postgres` the same way (steps 2 and 3), before deploying.

## Web

Copy `.env.example` to `.env` and fill it in. Vite reads it automatically.

```sh
cd apps/web
pnpm install
pnpm dev                 # http://localhost:3000
pnpm check               # format and lint (Biome)
pnpm typecheck
pnpm test
```

## Deploy

Both apps run on Render, defined in [render.yaml](render.yaml). Render deploys `main` after CI passes. A service only redeploys when files in its own folder change, so a change to only a root file (like `.nvmrc` or CI) deploys nothing.
