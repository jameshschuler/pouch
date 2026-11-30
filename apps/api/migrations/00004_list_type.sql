-- +goose Up
create type pouch.list_type as enum ('books', 'anything');

-- Every list so far was made for books.
alter table pouch.lists add column type pouch.list_type not null default 'books';
alter table pouch.lists alter column type drop default;

-- +goose Down
alter table pouch.lists drop column type;
drop type pouch.list_type;
