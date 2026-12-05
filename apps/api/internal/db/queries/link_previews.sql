-- name: EnqueueLinkPreview :exec
insert into pouch.link_preview_jobs (item_id, url)
values (@item_id, @url)
on conflict (item_id) do update
set url = excluded.url, status = 'queued', attempts = 0, run_after = now(), locked_until = null,
    last_error = null, updated_at = now();

-- name: DeleteLinkPreviewJob :exec
delete from pouch.link_preview_jobs where item_id = @item_id;

-- name: ClaimLinkPreviewJob :one
update pouch.link_preview_jobs
set attempts = attempts + 1, locked_until = now() + interval '2 minutes', updated_at = now()
where id = (
  select j.id from pouch.link_preview_jobs j
  where j.status = 'queued' and j.run_after <= now() and (j.locked_until is null or j.locked_until < now())
  order by j.run_after
  limit 1
  for update skip locked
)
returning *;

-- name: ApplyLinkPreview :exec
update pouch.items
set title = case when title_from_link and @title::text <> '' then @title::text else title end,
    image_url = coalesce(sqlc.narg(image_url), image_url),
    price_cents = case when price_cents is null then sqlc.narg(price_cents) else price_cents end,
    currency = case when price_cents is null then sqlc.narg(currency) else currency end,
    site_name = sqlc.narg(site_name)
where id = @item_id and url = @url;

-- name: CompleteLinkPreviewJob :execrows
update pouch.link_preview_jobs
set status = 'done', locked_until = null, last_error = null, updated_at = now()
where id = @id and locked_until = @locked_until;

-- name: RetryLinkPreviewJob :exec
update pouch.link_preview_jobs
set run_after = @run_after, locked_until = null, last_error = @last_error, updated_at = now()
where id = @id and locked_until = @locked_until;

-- name: FailLinkPreviewJob :exec
update pouch.link_preview_jobs
set status = 'failed', locked_until = null, last_error = @last_error, updated_at = now()
where id = @id and locked_until = @locked_until;

-- name: DeleteOldLinkPreviewJobs :exec
delete from pouch.link_preview_jobs
where status <> 'queued' and updated_at < now() - interval '30 days';

-- name: ListPendingPreviews :many
select j.item_id from pouch.link_preview_jobs j
join pouch.items i on i.id = j.item_id
where i.list_id = @list_id and j.status = 'queued';
