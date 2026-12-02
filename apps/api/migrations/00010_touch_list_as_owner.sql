-- +goose Up
-- Deleting a Supabase user clears "added by" on their items as Supabase's auth role, which can't
-- reach the pouch schema. Running as its owner lets the trigger update the list anyway.
alter function pouch.touch_list() security definer set search_path = '';

-- +goose Down
alter function pouch.touch_list() security invoker reset search_path;
