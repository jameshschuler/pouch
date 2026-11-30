-- +goose Up
create type pouch.member_role as enum ('owner', 'editor');
alter table pouch.list_members add column role pouch.member_role not null default 'owner';
alter table pouch.list_members alter column role drop default;

-- The API makes new collaborator tokens. Lists made before this get 16 random hex characters.
alter table pouch.lists add column collaborator_token text unique;
update pouch.lists set collaborator_token = left(replace(gen_random_uuid()::text, '-', ''), 16);
alter table pouch.lists alter column collaborator_token set not null;

alter table pouch.items add column added_by uuid references auth.users (id) on delete set null;

-- +goose Down
alter table pouch.items drop column added_by;
alter table pouch.lists drop column collaborator_token;
alter table pouch.list_members drop column role;
drop type pouch.member_role;
