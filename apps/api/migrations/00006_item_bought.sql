-- +goose Up
alter table pouch.items add column bought_at timestamptz;

-- +goose Down
alter table pouch.items drop column bought_at;
