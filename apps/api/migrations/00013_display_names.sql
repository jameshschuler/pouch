-- +goose Up
create table pouch.display_names (
  user_id uuid primary key references auth.users (id) on delete cascade,
  display_name text not null check (char_length(display_name) between 1 and 50),
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now()
);

alter table pouch.display_names enable row level security;
revoke all on pouch.display_names from anon, authenticated;

-- +goose Down
drop table pouch.display_names;
