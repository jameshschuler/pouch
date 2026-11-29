-- name: CreateList :one
insert into pouch.lists (owner_id, kind, title, share_slug)
values ($1, $2, $3, $4)
returning *;

-- name: ListListsForOwner :many
select sqlc.embed(l),
  count(i.id) filter (where i.hidden_at is null) as item_count
from pouch.lists l
left join pouch.items i on i.list_id = l.id
where l.owner_id = $1
group by l.id
order by l.created_at desc, l.id desc;

-- name: GetListForOwner :one
select * from pouch.lists
where id = $1 and owner_id = $2;
