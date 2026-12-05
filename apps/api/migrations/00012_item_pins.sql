-- +goose Up
alter table pouch.items add column pinned_at timestamptz;

-- +goose Down
alter table pouch.items drop column pinned_at;
