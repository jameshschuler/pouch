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
