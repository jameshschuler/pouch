-- +goose Up
alter table pouch.items
  add column isbn text check (isbn ~ '^([0-9]{9}[0-9X]|97[89][0-9]{10})$');

-- +goose Down
alter table pouch.items drop column isbn;
