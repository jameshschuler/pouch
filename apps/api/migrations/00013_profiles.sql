-- +goose Up
create table pouch.profiles (
  user_id uuid primary key references auth.users (id) on delete cascade,
  display_name text not null check (char_length(display_name) between 1 and 50),
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now()
);

alter table pouch.profiles enable row level security;
revoke all on pouch.profiles from anon, authenticated;

-- +goose Down
drop table pouch.profiles;
