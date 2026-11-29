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

All tables live in the `pouch` schema. Migrations are in `apps/api/migrations` and run once per deploy, before the new version goes live.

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
