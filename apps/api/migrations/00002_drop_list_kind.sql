-- +goose Up
alter table pouch.lists drop column kind;
drop type pouch.list_kind;

-- +goose Down
-- The old kinds are gone, so every list comes back as a gift list.
create type pouch.list_kind as enum ('gift', 'collection');
alter table pouch.lists add column kind pouch.list_kind not null default 'gift';
alter table pouch.lists alter column kind drop default;
