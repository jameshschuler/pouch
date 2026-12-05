-- name: GetDisplayName :one
select display_name from pouch.profiles where user_id = @user_id;

-- name: SetDisplayName :one
insert into pouch.profiles (user_id, display_name)
values (@user_id, @display_name)
on conflict (user_id) do update set display_name = excluded.display_name, updated_at = now()
returning display_name;

-- name: MoveProfile :exec
with moved as (
  delete from pouch.profiles p where p.user_id = @from_user returning p.display_name
)
insert into pouch.profiles (user_id, display_name)
select @to_user, moved.display_name from moved
on conflict (user_id) do nothing;

-- name: ListNamesForList :many
select p.user_id, p.display_name from pouch.profiles p
where p.user_id in (
  select m.user_id from pouch.list_members m where m.list_id = @list_id
  union
  select i.added_by from pouch.items i where i.list_id = @list_id and i.hidden_at is null
);
