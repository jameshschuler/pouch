-- +goose Up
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
alter table pouch.link_preview_jobs enable row level security;
revoke all on pouch.link_preview_jobs from anon, authenticated;

alter table pouch.items
  add column price_cents bigint check (price_cents >= 0),
  add column currency text check (currency ~ '^[A-Z]{3}$'),
  add column site_name text,
  add column title_from_link boolean not null default false,
  add constraint items_price_has_currency check ((price_cents is null) = (currency is null));

-- +goose Down
alter table pouch.items
  drop constraint items_price_has_currency,
  drop column title_from_link,
  drop column site_name,
  drop column currency,
  drop column price_cents;
drop table pouch.link_preview_jobs;
drop type pouch.preview_status;
