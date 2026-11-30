-- name: CreateList :one
with new_list as (
  insert into pouch.lists (title, type, share_slug, edit_token)
  values (@title, @type, @share_slug, @edit_token)
  returning *
), owner as (
  insert into pouch.list_members (list_id, user_id)
  select id, @user_id from new_list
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
select l.* from pouch.lists l
join pouch.list_members m on m.list_id = l.id
where l.share_slug = @share_slug and m.user_id = @user_id;

-- name: JoinListByEditToken :one
with list as (
  select id, share_slug from pouch.lists where edit_token = @edit_token
), joined as (
  insert into pouch.list_members (list_id, user_id)
  select id, @user_id from list
  on conflict do nothing
)
select share_slug from list;

-- name: DeleteListForMember :one
delete from pouch.lists l
using pouch.list_members m
where l.share_slug = @share_slug and m.list_id = l.id and m.user_id = @user_id
returning l.id;

-- name: GetSharedList :one
select * from pouch.lists where share_slug = $1;
