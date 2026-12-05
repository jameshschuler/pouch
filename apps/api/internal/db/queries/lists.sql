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
order by l.updated_at desc, l.id desc;

-- name: ListPreviewItemsForMember :many
select ranked.list_id, ranked.id, ranked.title, ranked.image_url
from (
  select i.list_id, i.id, i.title, i.image_url,
    row_number() over (
      partition by i.list_id
      order by i.bought_at is not null, i.pinned_at nulls last, i.created_at desc, i.id desc
    ) as rank
  from pouch.items i
  join pouch.list_members m on m.list_id = i.list_id
  where m.user_id = @user_id and i.hidden_at is null
) ranked
where ranked.rank <= @per_list::bigint
order by ranked.list_id, ranked.rank;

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

-- name: ListMembersForList :many
select m.user_id, m.role from pouch.list_members m
where m.list_id = @list_id
order by m.role, m.created_at, m.user_id;

-- name: RemoveMemberForOwner :one
delete from pouch.list_members m
using pouch.lists l, pouch.list_members owner
where m.list_id = l.id and m.user_id = @member_id and m.role = 'editor'
  and l.share_slug = @share_slug
  and owner.list_id = l.id and owner.user_id = @user_id and owner.role = 'owner'
returning m.user_id;

-- name: ResetListLinksForOwner :one
update pouch.lists l
set share_slug = coalesce(sqlc.narg(new_share_slug), l.share_slug),
    edit_token = coalesce(sqlc.narg(new_edit_token), l.edit_token),
    collaborator_token = coalesce(sqlc.narg(new_collaborator_token), l.collaborator_token)
from pouch.list_members m
where l.share_slug = @share_slug and m.list_id = l.id and m.user_id = @user_id and m.role = 'owner'
returning l.*;

-- name: ListListsOwnedOnlyBy :many
select l.id from pouch.lists l
where exists (
    select 1 from pouch.list_members m
    where m.list_id = l.id and m.user_id = @user_id and m.role = 'owner'
  )
  and not exists (
    select 1 from pouch.list_members o
    where o.list_id = l.id and o.user_id <> @user_id and o.role = 'owner'
  );

-- name: DeleteListsWithoutOwner :exec
delete from pouch.lists l
where l.id = any(@list_ids::uuid[])
  and not exists (select 1 from pouch.list_members m where m.list_id = l.id and m.role = 'owner');
