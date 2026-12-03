-- name: CreateList :one
with new_list as (
  insert into pouch.lists (title, type, share_slug, edit_token, collaborator_token)
  values (@title, @type, @share_slug, @edit_token, @collaborator_token)
  returning *
), owner as (
  insert into pouch.list_members (list_id, user_id, role)
  select id, @user_id, 'owner' from new_list
)
select * from new_list;

-- name: ListListsForMember :many
select sqlc.embed(l),
  count(i.id) filter (where i.hidden_at is null) as item_count
from pouch.lists l
join pouch.list_members m on m.list_id = l.id
left join pouch.items i on i.list_id = l.id
where m.user_id = $1
group by l.id
order by l.created_at desc, l.id desc;

-- name: GetListForMember :one
select sqlc.embed(l), m.role from pouch.lists l
join pouch.list_members m on m.list_id = l.id
where l.share_slug = @share_slug and m.user_id = @user_id;

-- name: JoinListByToken :one
with list as (
  select id, share_slug from pouch.lists
  where (@role::pouch.member_role = 'owner' and edit_token = @token)
     or (@role::pouch.member_role = 'editor' and collaborator_token = @token)
), joined as (
  insert into pouch.list_members (list_id, user_id, role)
  select id, @user_id, @role::pouch.member_role from list
  on conflict (list_id, user_id) do update set role = 'owner' where excluded.role = 'owner'
)
select share_slug from list;

-- name: DeleteListForOwner :one
delete from pouch.lists l
using pouch.list_members m
where l.share_slug = @share_slug and m.list_id = l.id and m.user_id = @user_id and m.role = 'owner'
returning l.id;

-- name: RenameListForOwner :one
update pouch.lists l set title = @title
from pouch.list_members m
where l.share_slug = @share_slug and m.list_id = l.id and m.user_id = @user_id and m.role = 'owner'
returning l.*;

-- name: GetSharedList :one
select * from pouch.lists where share_slug = $1;

-- name: MoveMemberships :exec
with moved as (
  delete from pouch.list_members m where m.user_id = @from_user returning m.list_id, m.role, m.created_at
)
insert into pouch.list_members (list_id, user_id, role, created_at)
select moved.list_id, @to_user, moved.role, moved.created_at from moved
on conflict (list_id, user_id) do update set role = 'owner' where excluded.role = 'owner';
