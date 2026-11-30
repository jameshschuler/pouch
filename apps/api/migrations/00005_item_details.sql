-- +goose Up
alter table pouch.items drop column metadata;
alter table pouch.items add column authors text[] not null default '{}';
alter table pouch.items add column published_year integer;
alter table pouch.items add column url text check (url ~ '^https?://');

-- +goose Down
alter table pouch.items drop column url;
alter table pouch.items drop column published_year;
alter table pouch.items drop column authors;
alter table pouch.items add column metadata jsonb not null default '{}';
