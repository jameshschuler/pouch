-- +goose Up
-- +goose StatementBegin
create function pouch.touch_list()
returns trigger
language plpgsql
as $$
begin
  update pouch.lists set updated_at = now() where id = coalesce(new.list_id, old.list_id);
  return null;
end
$$;
-- +goose StatementEnd

create trigger items_touch_list after insert or update or delete on pouch.items
  for each row execute function pouch.touch_list();

update pouch.lists l set updated_at = i.latest
from (select list_id, max(updated_at) as latest from pouch.items group by list_id) i
where i.list_id = l.id and i.latest > l.updated_at;

-- +goose Down
drop trigger items_touch_list on pouch.items;
drop function pouch.touch_list();
