-- +goose Up
-- A list whose last owner leaves is deleted. Owners leave when their Supabase user is deleted, which
-- runs as Supabase's auth role, so the function runs as its owner to reach the pouch schema.
-- +goose StatementBegin
create function pouch.delete_ownerless_list()
returns trigger
language plpgsql
security definer
set search_path = ''
as $$
begin
  if old.role = 'owner' and not exists (
    select 1 from pouch.list_members m where m.list_id = old.list_id and m.role = 'owner'
  ) then
    delete from pouch.lists where id = old.list_id;
  end if;
  return null;
end
$$;
-- +goose StatementEnd

create trigger list_members_delete_ownerless_list after delete on pouch.list_members
  for each row execute function pouch.delete_ownerless_list();

delete from pouch.lists l
where not exists (select 1 from pouch.list_members m where m.list_id = l.id and m.role = 'owner');

-- +goose Down
drop trigger list_members_delete_ownerless_list on pouch.list_members;
drop function pouch.delete_ownerless_list();
