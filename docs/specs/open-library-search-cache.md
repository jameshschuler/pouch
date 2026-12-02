# Open Library search cache

## Why

Book search goes straight from the browser to Open Library. It usually answers in 0.1 to 0.6 seconds, but sometimes takes 2 to 5 seconds or more. Each browser keeps its own results for 5 minutes, so one person's search never helps anyone else, and a slow answer from Open Library is a slow answer for us.

## Goal

- A search someone has already run comes back from our own cache, without waiting on Open Library.
- A search nobody has run costs about what it does today, plus one hop through our API.
- When Open Library is slow or down, searches we've seen before still work.

## Rate limits

Open Library allows 1 request a second per IP, or 3 with an identifying `User-Agent`. Once searches go through our API, every cache miss comes from our one server, so the whole app shares that allowance. At MVP traffic that's not a concern, so this spec doesn't add a rate limiter. Revisit if search errors show up under load.

## API

`GET /api/v1/book-search?q=goodnight moon`, behind the same sign-in check as the rest of the list API, since only list members add books.

- **200:** the results, in the shape the web app uses today: `workId`, `title`, `authors`, `publishedYear`, `coverId`, `isbn`. The web app builds cover URLs from `coverId` as it does now.
- **400:** `q` is missing, shorter than 2 characters, or longer than 200.
- **502:** Open Library failed or timed out and we have nothing cached.

## Cache key

Trim the query, lowercase it, and collapse runs of spaces, so `Goodnight  Moon ` and `goodnight moon` share one entry. Open Library's search ignores case, so this doesn't change results.

## Storage

A table in Postgres:

```sql
create table pouch.book_searches (
  query text primary key,
  results jsonb not null,
  fetched_at timestamptz not null default now()
);
create index book_searches_fetched_at_idx on pouch.book_searches (fetched_at);
```

Row-level security on and all access revoked from `anon` and `authenticated`, like every other table.

Why not keep it in the API's memory: the free Render plan puts the API to sleep after 15 minutes idle, and every deploy restarts it. Both wipe memory, so the cache would be empty for most visits. Postgres keeps it, and a lookup by primary key costs tens of milliseconds.

Search text is stored without who searched for it.

## Freshness

- **Under 7 days old:** answer from the cache and don't call Open Library.
- **7 days or older:** call Open Library. On success, replace the entry. On failure, answer with the old entry.
- **No entry:** call Open Library and store the answer, including an empty one. Don't store errors.
- **Cleanup:** each write also deletes entries older than 30 days, using the `fetched_at` index.

A week is fine because results for a title barely change. One entry is about 5 KB (20 results), so 10,000 cached searches is about 50 MB.

## Calling Open Library

- Same fields and the same 20-result limit as today.
- `User-Agent: Pouch (<contact email>)`, as Open Library asks of apps that call it regularly.
- An 8-second timeout. The web app keeps its own 10-second timeout.

## Parsing moves to Go

Turning Open Library's response into results, including picking a valid ISBN, moves from `apps/web/src/lib/openlibrary.ts` into a new Go package, `internal/openlibrary`. It reuses `internal/isbn` for the checksum. The cache stores these parsed results, not Open Library's raw response, which keeps entries small.

If the result shape changes later, old entries no longer match. The migration that changes the shape must also clear the table.

## Web app

- `bookSearchQuery` calls the API instead of Open Library and adds `coverUrl` from `coverId`.
- Unchanged: the typing delay (250 ms, at most 500 ms), keeping old results on screen while new ones load, the 5-minute browser cache, the 10-second timeout, the retry rule, and "Add it by hand".
- `PLAN.md`: replace the decision that the web app calls Open Library directly.

## Testing

- **Go:** table tests for the cache key and the parser (ported from the web tests). Handler tests with a fake store and a fake Open Library server (`httptest`) covering a cache hit, a miss that gets stored, a stale entry with Open Library down, Open Library down with no entry, a timeout, and bad queries.
- **Migration:** CI runs it up, down and up, and checks the new table is closed to `anon` and `authenticated`.
- **By hand:** time a repeated search before and after with the existing Playwright timing script.

## Not doing now

- Merging identical searches that arrive at the same moment. Rare at our traffic.
- Answering a partial query from a longer cached one ("goodnigh" from "goodnight moon").
- A rate limiter for calls to Open Library.
- Caching covers. Browsers load them from Open Library by cover ID, which Open Library doesn't rate limit.

## Open questions

1. **Contact email for the `User-Agent`.** Open Library asks for one so they can reach us about traffic.
