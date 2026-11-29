-- +goose Up
alter table pouch.pouch_migrations enable row level security;
revoke all on pouch.pouch_migrations from anon, authenticated;

create type pouch.list_kind as enum ('gift', 'collection');
create type pouch.item_source as enum ('manual', 'openlibrary');

-- +goose StatementBegin
create function pouch.set_updated_at()
returns trigger
language plpgsql
as $$
begin
  new.updated_at = now();
  return new;
end
$$;
-- +goose StatementEnd

create table pouch.lists (
  id uuid primary key default gen_random_uuid(),
  owner_id uuid not null references auth.users (id) on delete cascade,
  kind pouch.list_kind not null,
  title text not null check (length(trim(title)) > 0),
  description text,
  share_slug text not null unique,
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now()
);

create index lists_owner_id_idx on pouch.lists (owner_id);

create table pouch.items (
  id uuid primary key default gen_random_uuid(),
  list_id uuid not null references pouch.lists (id) on delete cascade,
  source pouch.item_source not null,
  external_id text,
  title text not null check (length(trim(title)) > 0),
  image_url text,
  notes text,
  metadata jsonb not null default '{}',
  hidden_at timestamptz,
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now(),
  constraint items_external_id_matches_source check ((source = 'manual') = (external_id is null))
);

create index items_list_id_idx on pouch.items (list_id);

-- One copy of each Open Library work per list.
create unique index items_list_external_key
  on pouch.items (list_id, source, external_id)
  where external_id is not null;

create trigger lists_set_updated_at before update on pouch.lists
  for each row execute function pouch.set_updated_at();
create trigger items_set_updated_at before update on pouch.items
  for each row execute function pouch.set_updated_at();

alter table pouch.lists enable row level security;
alter table pouch.items enable row level security;
revoke all on pouch.lists, pouch.items from anon, authenticated;

-- +goose Down
drop table pouch.items;
drop table pouch.lists;
drop function pouch.set_updated_at();
drop type pouch.item_source;
drop type pouch.list_kind;
