-- name: ListItemsForList :many
select * from pouch.items
where list_id = $1 and hidden_at is null
order by bought_at is not null, created_at desc, id desc;

-- name: CreateItem :one
insert into pouch.items (list_id, added_by, source, external_id, title, authors, published_year, isbn, image_url, url, notes, title_from_link, price_cents, currency)
values (@list_id, @added_by, @source, sqlc.narg(external_id), @title, @authors, sqlc.narg(published_year), sqlc.narg(isbn), sqlc.narg(image_url), sqlc.narg(url), sqlc.narg(notes), @title_from_link, sqlc.narg(price_cents), sqlc.narg(currency))
returning *;

-- name: DeleteItemForMember :one
delete from pouch.items i
using pouch.lists l, pouch.list_members m
where i.id = @id and l.id = i.list_id and l.share_slug = @share_slug
  and m.list_id = l.id and m.user_id = @user_id
  and (m.role = 'owner' or i.added_by = @user_id)
returning i.id;

-- name: UpdateItemForMember :one
update pouch.items i
set title = @title, authors = @authors, published_year = sqlc.narg(published_year), isbn = sqlc.narg(isbn),
    url = sqlc.narg(url), notes = sqlc.narg(notes), title_from_link = @title_from_link,
    image_url = case when i.url is not distinct from sqlc.narg(url) then i.image_url end,
    price_cents = sqlc.narg(price_cents), currency = sqlc.narg(currency),
    site_name = case when i.url is not distinct from sqlc.narg(url) then i.site_name end
from pouch.lists l, pouch.list_members m, pouch.items old
where i.id = @id and i.source = 'manual' and i.hidden_at is null
  and l.id = i.list_id and l.share_slug = @share_slug
  and m.list_id = l.id and m.user_id = @user_id
  and (m.role = 'owner' or i.added_by = @user_id)
  and old.id = i.id
returning sqlc.embed(i), old.url is distinct from i.url as link_changed;

-- name: SetItemPinnedForMember :one
update pouch.items i
set pinned_at = case when @pinned::boolean then coalesce(i.pinned_at, now()) end
from pouch.lists l, pouch.list_members m
where i.id = @id and i.hidden_at is null
  and l.id = i.list_id and l.share_slug = @share_slug
  and m.list_id = l.id and m.user_id = @user_id
  and (m.role = 'owner' or i.added_by = @user_id)
returning i.*;

-- name: SetItemBought :one
update pouch.items i
set bought_at = case when @bought::boolean then coalesce(i.bought_at, now()) end
from pouch.lists l
where i.id = @id and i.hidden_at is null and l.id = i.list_id and l.share_slug = @share_slug
returning i.*;

-- name: CopyItems :many
insert into pouch.items (list_id, added_by, source, external_id, title, authors, published_year, isbn, image_url, url, notes, price_cents, currency, site_name)
select @target_list_id, @user_id, i.source, i.external_id, i.title, i.authors, i.published_year, i.isbn, i.image_url, i.url, i.notes, i.price_cents, i.currency, i.site_name
from pouch.items i
where i.list_id = @source_list_id and i.id = any(@item_ids::uuid[]) and i.hidden_at is null
on conflict (list_id, source, external_id) where external_id is not null do nothing
returning id;

-- name: ReassignAddedBy :exec
update pouch.items set added_by = @to_user where added_by = @from_user;
