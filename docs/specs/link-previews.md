# Link previews

## Why

On an Anything list, pasting a shop link fills in a name from the link itself (`nameFromLink`) and nothing else. Givers see a bare name and a host like `kinderplanetcompany.com`, with no picture or price. We dropped fetching the page during the request because big stores answer server fetches with 429 or block them, and the request had to wait on it.

## Goal

- After an item with a link is added, its picture, a cleaner name, and the price show up on its own within a few seconds, without the person waiting on it.
- When a store blocks us, the item stays exactly as it is today. Nothing breaks, and nothing is shown as an error to givers.

## What we can and can't get

Most product pages already carry the details in their HTML for link unfurlers like iMessage and Slack: Open Graph tags (`og:title`, `og:image`) and `schema.org/Product` JSON-LD (name, image, price, currency). A plain HTTP fetch reads both with no browser. Shopify stores also have a public `/products/<handle>.json`, but their pages carry the same JSON-LD, so it isn't used.

A headless browser (Playwright) helps when a page builds those details in JavaScript. It does not get past real bot protection (Cloudflare, Akamai, PerimeterX), which flags headless Chromium on datacenter IPs like Render's. It also needs 300 to 500 MB of memory per browser, which doesn't fit next to the API on Render's free 512 MB plan.

So this spec fetches in two stages and builds only the first now:

1. **Plain fetch (now):** fetch the page and read its Open Graph tags and JSON-LD.
2. **Playwright (later):** a separate worker that retries the jobs stage 1 couldn't fill. Build it only if stage 1's hit rate on real links is too low, since it needs a paid Render background worker (from about $7 a month) with Chromium installed.

## Queue

A job table in Postgres, so there's no new service to run:

```sql
create type pouch.preview_status as enum ('queued', 'done', 'failed');

create table pouch.link_preview_jobs (
  id uuid primary key default gen_random_uuid(),
  item_id uuid not null unique references pouch.items (id) on delete cascade,
  url text not null,
  status pouch.preview_status not null default 'queued',
  attempts int not null default 0,
  run_after timestamptz not null default now(),
  locked_until timestamptz,
  last_error text,
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now()
);
create index link_preview_jobs_due_idx on pouch.link_preview_jobs (run_after) where status = 'queued';
```

Row-level security on and access revoked from `anon` and `authenticated`, like every table.

- **Enqueue:** creating an item with a link inserts its job in the same transaction. Importing does the same, and so does editing an item's link. Removing the link drops the job. Copies keep the source item's picture, price and store, so they aren't fetched again.
- **Stale runs:** a job queued again while its page is being fetched keeps the newer run. Finishing, retrying or failing only touches the job if it still holds the same claim.
- **Claim:** a worker takes the oldest due job with `for update skip locked` and sets `locked_until` to 2 minutes from now. If the worker dies mid-job, the job becomes claimable again once that passes. Several workers can run without taking the same job.
- **Retry:** on a timeout, a 5xx or a 429, try again after 1 minute, then 10 minutes, then 1 hour, honouring `Retry-After` when the store sends it. After 4 attempts, or on a 403 or 404, mark the job `failed`.
- **Cleanup:** delete `done` and `failed` jobs older than 30 days.

## Where the worker runs

In the API process, as a background loop. It wakes when a job is queued and also checks every 30 seconds.

The free plan puts the API to sleep after 15 minutes idle, which pauses the queue. That's fine: the API is awake whenever someone adds an item, which is when jobs appear, and anything left over runs the next time it wakes.

## Fetching safely

The URL comes from a user, so the fetch must not reach inside our network:

- Only `http` and `https`, on ports 80 and 443.
- Resolve the host and refuse private, loopback, link-local and metadata addresses (`10.0.0.0/8`, `127.0.0.0/8`, `169.254.0.0/16`, `::1` and so on), and check again on every redirect.
- At most 5 redirects, a 10-second timeout, and only the first 2 MB of the body.
- `User-Agent: Pouch link preview (<CONTACT_EMAIL>)`, where `CONTACT_EMAIL` is an API setting on Render, so sites that see unusual traffic can reach us instead of blocking us. Without the setting, the email is left out.

## What we save

New columns on `items`: `price_cents bigint`, `currency text`, `site_name text` and `title_from_link boolean`. A preview fills:

- **Picture:** `image_url`, only if it's an `https` URL. We link to the store's image rather than copying it. If the product data's image isn't usable, the Open Graph image is tried next.
- **Price and currency:** from JSON-LD or the Open Graph price tags. Never guessed from page text, and never without a currency.
- **Shop name:** `site_name`, from `og:site_name`. The item's store label uses a known name first (Amazon, Old Navy), then this, then the domain without its ending (`darntough`).
- **Name:** only if the person kept the name we filled in from the link. The web app sends `titleFromLink` when it does, and the API saves it as `title_from_link`. The page's `<title>` is never used as a name: it's full of shop names and categories ("Amazon.com: … : Electronics").

A preview never overwrites notes. Changing an item's link clears the old preview and queues a new one.

Not saved: the product description. Nothing shows it yet.

## Web app

- Item cards on Anything lists show the picture (like book covers) and the price when they have them, to givers as well as members. Prices can go stale, but they help givers pick.
- While any item on the list has a queued job, the list page refetches every 3 seconds, for up to 30 seconds. The list response says whether an item's preview is still pending.
- The share page shows whatever is saved. Givers never see "pending" or "failed".
- The owner sees no error when a preview fails. The item just stays as it is.

## Testing

- **Parser:** table tests over saved HTML from real stores (Shopify, a JSON-LD shop, an Open Graph-only page, a page with none of it).
- **Safety:** table tests for blocked addresses, including a redirect from a public host to a private one.
- **Queue:** database tests (the `internal/db` tests that run in CI) for claiming with two workers at once, an expired lock being claimed again, the retry schedule, and the cascade when an item is deleted.
- **Worker:** a fake store (`httptest`) for success, 429 with `Retry-After`, 404, and a timeout.
- **By hand:** a list of 20 real baby-shop links, recording how many stage 1 fills. That number decides whether stage 2 is worth building.

## Not doing now

- Playwright (stage 2), until stage 1's hit rate says we need it.
- Copying images into our own storage. Store image links can break later.
- Price tracking or alerts when a price drops.
- Previews for books, which already come from Open Library.
