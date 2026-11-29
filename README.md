# Pouch

Bookshelves and book wishlists, shared by link. See [PLAN.md](PLAN.md).

## Layout

- `apps/api`: Go API (Chi).
- `apps/web`: TanStack Start web app (shadcn/ui, Base UI).

## API

```sh
cd apps/api
go run .                 # http://localhost:8080/health
go test ./...
golangci-lint run ./...
```

## Web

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
