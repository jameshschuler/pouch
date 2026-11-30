-- name: ListItemsForList :many
select * from pouch.items
where list_id = $1 and hidden_at is null
order by created_at desc, id desc;

-- name: CreateItem :one
insert into pouch.items (list_id, source, external_id, title, authors, published_year, image_url, url, notes)
values (@list_id, @source, sqlc.narg(external_id), @title, @authors, sqlc.narg(published_year), sqlc.narg(image_url), sqlc.narg(url), sqlc.narg(notes))
returning *;

-- name: DeleteItemForMember :one
delete from pouch.items i
using pouch.lists l, pouch.list_members m
where i.id = @id and l.id = i.list_id and l.share_slug = @share_slug
  and m.list_id = l.id and m.user_id = @user_id
returning i.id;
