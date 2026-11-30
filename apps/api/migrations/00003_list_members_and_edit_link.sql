-- +goose Up
create table pouch.list_members (
  list_id uuid not null references pouch.lists (id) on delete cascade,
  user_id uuid not null references auth.users (id) on delete cascade,
  created_at timestamptz not null default now(),
  primary key (list_id, user_id)
);

create index list_members_user_id_idx on pouch.list_members (user_id);

alter table pouch.list_members enable row level security;
revoke all on pouch.list_members from anon, authenticated;

insert into pouch.list_members (list_id, user_id, created_at)
select id, owner_id, created_at from pouch.lists;

alter table pouch.lists drop column owner_id;

-- The API makes new edit tokens. Lists made before this get 8 random hex characters instead.
alter table pouch.lists add column edit_token text unique;
update pouch.lists set edit_token = left(replace(gen_random_uuid()::text, '-', ''), 8);
alter table pouch.lists alter column edit_token set not null;

-- +goose Down
alter table pouch.lists drop column edit_token;

-- The old schema can't hold a list without an owner, and these lists already had their users deleted.
delete from pouch.lists l
where not exists (select 1 from pouch.list_members m where m.list_id = l.id);

alter table pouch.lists add column owner_id uuid references auth.users (id) on delete cascade;

-- Lists opened from more than one session go back to whoever joined first.
update pouch.lists l
set owner_id = (
  select m.user_id from pouch.list_members m
  where m.list_id = l.id
  order by m.created_at, m.user_id
  limit 1
);

alter table pouch.lists alter column owner_id set not null;
create index lists_owner_id_idx on pouch.lists (owner_id);
drop table pouch.list_members;
