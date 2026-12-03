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

The API connects as `pouch_api`, a login that owns the `pouch` schema and nothing else. It can't read or change other schemas in the same database, like `swol` or `cubby`, and outside `pouch` it can only link rows to Supabase users in `auth.users`.

Set it up once in each Supabase project:

1. In the Supabase SQL editor, run [`apps/api/sql/api-role.sql`](apps/api/sql/api-role.sql). It creates the login, creates the `pouch` schema if it's missing, and hands everything in it to `pouch_api`.
2. Give it a password: `alter role pouch_api password '<password>';`. A hex password (`openssl rand -hex 32`) needs no escaping in the connection URL.
3. Point `DATABASE_URL` at it, in `apps/api/.env` and on Render. Use the pooler in session mode (port 5432) with the username `pouch_api.<project-ref>`.

If step 1 fails on `auth.users` with "must be owner", Supabase isn't letting `postgres` share that table, and the script rolls back without changing anything. The way out is a migration that drops the two foreign keys to `auth.users` (`list_members_user_id_fkey` and `items_added_by_fkey`), then running the script without its two `auth` grants. After that, deleting a Supabase user leaves their memberships and the "added by" on their items in place instead of removing them.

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
