package db_test

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jameshschuler/pouch/apps/api/internal/db"
)

func (d testDB) addLinkedItem(t *testing.T, list db.CreateListRow, by uuid.UUID, title, link string, titleFromLink bool) db.Item {
	t.Helper()
	item, err := d.store.AddItem(context.Background(), db.CreateItemParams{
		ListID: list.ID, AddedBy: &by, Source: db.ItemSourceManual, Title: title, Authors: []string{}, URL: &link, TitleFromLink: titleFromLink,
	})
	if err != nil {
		t.Fatal(err)
	}
	return item
}

func (d testDB) isPending(t *testing.T, listID, itemID uuid.UUID) bool {
	t.Helper()
	pending, err := d.store.ListPendingPreviews(context.Background(), listID)
	if err != nil {
		t.Fatal(err)
	}
	return slices.Contains(pending, itemID)
}

// claim takes due jobs until it finds the one for itemID. Other tests share the queue, so it skips
// theirs.
func (d testDB) claim(t *testing.T, itemID uuid.UUID) (db.LinkPreviewJob, bool) {
	t.Helper()
	for {
		job, err := d.store.ClaimLinkPreviewJob(context.Background())
		if errors.Is(err, pgx.ErrNoRows) {
			return db.LinkPreviewJob{}, false
		}
		if err != nil {
			t.Fatal(err)
		}
		if job.ItemID == itemID {
			return job, true
		}
	}
}

func TestLinksQueueAPreview(t *testing.T) {
	d := newTestDB(t)
	ctx := context.Background()
	owner := d.newUser(t)
	list := d.newList(t, owner, db.ListTypeAnything)

	linked := d.addLinkedItem(t, list, owner, "Wooden stacking rings", "https://example.com/rings", true)
	unlinked, err := d.store.AddItem(ctx, db.CreateItemParams{ListID: list.ID, AddedBy: &owner, Source: db.ItemSourceManual, Title: "Play silks", Authors: []string{}})
	if err != nil {
		t.Fatal(err)
	}
	if !d.isPending(t, list.ID, linked.ID) || d.isPending(t, list.ID, unlinked.ID) {
		t.Errorf("adding: want only the linked item queued")
	}

	link := "https://example.com/silks"
	if _, err := d.store.EditItem(ctx, db.UpdateItemForMemberParams{Title: "Play silks", Authors: []string{}, URL: &link, ID: unlinked.ID, ShareSlug: list.ShareSlug, UserID: owner}); err != nil {
		t.Fatal(err)
	}
	if !d.isPending(t, list.ID, unlinked.ID) {
		t.Errorf("editing: want the item queued once it has a link")
	}

	imported, err := d.store.ImportList(ctx, newListParams(owner, db.ListTypeAnything), []db.CreateItemParams{
		{Source: db.ItemSourceManual, Title: "Rainbow stacker", Authors: []string{}, URL: &link},
	})
	if err != nil {
		t.Fatal(err)
	}
	pending, err := d.store.ListPendingPreviews(ctx, imported.ID)
	if err != nil || len(pending) != 1 {
		t.Errorf("importing: pending = %v, %v, want 1", pending, err)
	}
}

func TestClaimLinkPreviewJob(t *testing.T) {
	d := newTestDB(t)
	ctx := context.Background()
	owner := d.newUser(t)
	list := d.newList(t, owner, db.ListTypeAnything)
	item := d.addLinkedItem(t, list, owner, "Rings", "https://example.com/rings", true)

	job, ok := d.claim(t, item.ID)
	if !ok || job.Attempts != 1 || job.URL != "https://example.com/rings" {
		t.Fatalf("first claim = %+v, %v", job, ok)
	}
	if _, ok := d.claim(t, item.ID); ok {
		t.Error("a locked job was claimed twice")
	}

	if _, err := d.pool.Exec(ctx, "update pouch.link_preview_jobs set locked_until = now() - interval '1 second' where id = $1", job.ID); err != nil {
		t.Fatal(err)
	}
	again, ok := d.claim(t, item.ID)
	if !ok || again.Attempts != 2 {
		t.Errorf("claim after the lock ran out = %+v, %v, want attempt 2", again, ok)
	}

	later := again.RunAfter.Add(time.Hour)
	if err := d.store.RetryLinkPreviewJob(ctx, db.RetryLinkPreviewJobParams{ID: again.ID, LockedUntil: again.LockedUntil, RunAfter: later}); err != nil {
		t.Fatal(err)
	}
	if _, ok := d.claim(t, item.ID); ok {
		t.Error("a job waiting to retry was claimed early")
	}
	if !d.isPending(t, list.ID, item.ID) {
		t.Error("a job waiting to retry should still count as pending")
	}
}

func TestFinishLinkPreview(t *testing.T) {
	d := newTestDB(t)
	ctx := context.Background()
	owner := d.newUser(t)
	list := d.newList(t, owner, db.ListTypeAnything)
	image, site, price, currency := "https://cdn.example/bib.jpg", "Kinder Planet Company", int64(1800), "USD"

	tests := []struct {
		name          string
		title         string
		titleFromLink bool
		jobURL        string
		wantTitle     string
		wantPreview   bool
	}{
		{"name from the link is replaced", "Cat print bib", true, "https://example.com/cat-print-bib", "Wash your little paws bib", true},
		{"typed name is kept", "Bib for Theo", false, "https://example.com/cat-print-bib", "Bib for Theo", true},
		{"link changed since the job", "Cat print bib", true, "https://example.com/old-link", "Cat print bib", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			item := d.addLinkedItem(t, list, owner, tt.title, "https://example.com/cat-print-bib", tt.titleFromLink)
			job, ok := d.claim(t, item.ID)
			if !ok {
				t.Fatal("job not claimed")
			}

			err := d.store.FinishLinkPreview(ctx, job, db.ApplyLinkPreviewParams{
				ItemID: item.ID, URL: &tt.jobURL, Title: "Wash your little paws bib", ImageURL: &image, SiteName: &site, PriceCents: &price, Currency: &currency,
			})
			if err != nil {
				t.Fatal(err)
			}

			got := d.item(t, list.ID, item.ID)
			if got.Title != tt.wantTitle {
				t.Errorf("title = %q, want %q", got.Title, tt.wantTitle)
			}
			if filled := got.ImageURL != nil && got.SiteName != nil && got.PriceCents != nil && got.Currency != nil; filled != tt.wantPreview {
				t.Errorf("preview filled = %v, want %v (%+v)", filled, tt.wantPreview, got)
			}
			if d.isPending(t, list.ID, item.ID) {
				t.Error("finished job still pending")
			}
		})
	}
}

func TestFinishSkipsAJobQueuedAgainDuringTheFetch(t *testing.T) {
	d := newTestDB(t)
	ctx := context.Background()
	owner := d.newUser(t)
	list := d.newList(t, owner, db.ListTypeAnything)
	link := "https://example.com/rings"
	item := d.addLinkedItem(t, list, owner, "Rings", link, true)
	job, ok := d.claim(t, item.ID)
	if !ok {
		t.Fatal("job not claimed")
	}
	if err := d.store.EnqueueLinkPreview(ctx, db.EnqueueLinkPreviewParams{ItemID: item.ID, URL: link}); err != nil {
		t.Fatal(err)
	}

	if err := d.store.FinishLinkPreview(ctx, job, db.ApplyLinkPreviewParams{ItemID: item.ID, URL: &link, Title: "Stacking rings"}); err != nil {
		t.Fatal(err)
	}
	reason := "store answered 500"
	if err := d.store.FailLinkPreviewJob(ctx, db.FailLinkPreviewJobParams{ID: job.ID, LockedUntil: job.LockedUntil, LastError: &reason}); err != nil {
		t.Fatal(err)
	}

	if got := d.item(t, list.ID, item.ID); got.Title != "Rings" {
		t.Errorf("title = %q, want the stale fetch ignored", got.Title)
	}
	if !d.isPending(t, list.ID, item.ID) {
		t.Error("the newer job should still be queued")
	}
}

func TestEditingQueuesOnlyWhenTheLinkChanges(t *testing.T) {
	d := newTestDB(t)
	ctx := context.Background()
	owner := d.newUser(t)
	list := d.newList(t, owner, db.ListTypeAnything)
	link := "https://example.com/rings"
	item := d.addLinkedItem(t, list, owner, "Rings", link, false)
	job, ok := d.claim(t, item.ID)
	if !ok {
		t.Fatal("job not claimed")
	}
	if err := d.store.FinishLinkPreview(ctx, job, db.ApplyLinkPreviewParams{ItemID: item.ID, URL: &link}); err != nil {
		t.Fatal(err)
	}

	edit := func(url *string) {
		t.Helper()
		if _, err := d.store.EditItem(ctx, db.UpdateItemForMemberParams{Title: "Rings", Authors: []string{}, URL: url, ID: item.ID, ShareSlug: list.ShareSlug, UserID: owner}); err != nil {
			t.Fatal(err)
		}
	}

	edit(&link)
	if d.isPending(t, list.ID, item.ID) {
		t.Error("same link: want no new fetch")
	}
	other := "https://example.com/stacker"
	edit(&other)
	if !d.isPending(t, list.ID, item.ID) {
		t.Error("new link: want a fetch queued")
	}
	edit(nil)
	if d.isPending(t, list.ID, item.ID) {
		t.Error("link removed: want the queued fetch dropped")
	}
}

func TestEditingTheLinkClearsTheOldPreview(t *testing.T) {
	d := newTestDB(t)
	ctx := context.Background()
	owner := d.newUser(t)
	list := d.newList(t, owner, db.ListTypeAnything)
	link := "https://example.com/rings"
	item := d.addLinkedItem(t, list, owner, "Rings", link, false)
	image, price, currency := "https://cdn.example/rings.jpg", int64(2400), "USD"
	if err := d.store.ApplyLinkPreview(ctx, db.ApplyLinkPreviewParams{ItemID: item.ID, URL: &link, ImageURL: &image, PriceCents: &price, Currency: &currency}); err != nil {
		t.Fatal(err)
	}

	edit := func(url string) db.Item {
		t.Helper()
		updated, err := d.store.EditItem(ctx, db.UpdateItemForMemberParams{Title: "Rings", Authors: []string{}, URL: &url, PriceCents: &price, Currency: &currency, ID: item.ID, ShareSlug: list.ShareSlug, UserID: owner})
		if err != nil {
			t.Fatal(err)
		}
		return updated
	}

	if same := edit(link); same.ImageURL == nil || same.PriceCents == nil {
		t.Errorf("same link: %+v, want the picture and price kept", same)
	}
	if changed := edit("https://example.com/stacker"); changed.ImageURL != nil || changed.SiteName != nil || changed.PriceCents == nil {
		t.Errorf("new link: %+v, want the old picture cleared and the price as sent", changed)
	}
}

func TestPreviewKeepsAnEnteredPrice(t *testing.T) {
	d := newTestDB(t)
	ctx := context.Background()
	owner := d.newUser(t)
	list := d.newList(t, owner, db.ListTypeAnything)
	link, entered, usd := "https://example.com/rings", int64(1999), "USD"
	item, err := d.store.AddItem(ctx, db.CreateItemParams{
		ListID: list.ID, AddedBy: &owner, Source: db.ItemSourceManual, Title: "Rings", Authors: []string{}, URL: &link, PriceCents: &entered, Currency: &usd,
	})
	if err != nil {
		t.Fatal(err)
	}
	fetched, gbp := int64(2399), "GBP"

	if err := d.store.ApplyLinkPreview(ctx, db.ApplyLinkPreviewParams{ItemID: item.ID, URL: &link, PriceCents: &fetched, Currency: &gbp}); err != nil {
		t.Fatal(err)
	}

	if got := d.item(t, list.ID, item.ID); *got.PriceCents != entered || *got.Currency != usd {
		t.Errorf("price = %d %s, want the entered %d %s", *got.PriceCents, *got.Currency, entered, usd)
	}
}

func TestDeletingAnItemDropsItsPreviewJob(t *testing.T) {
	d := newTestDB(t)
	ctx := context.Background()
	owner := d.newUser(t)
	list := d.newList(t, owner, db.ListTypeAnything)
	item := d.addLinkedItem(t, list, owner, "Rings", "https://example.com/rings", false)

	if _, err := d.store.DeleteItemForMember(ctx, db.DeleteItemForMemberParams{ID: item.ID, ShareSlug: list.ShareSlug, UserID: owner}); err != nil {
		t.Fatal(err)
	}

	var jobs int
	if err := d.pool.QueryRow(ctx, "select count(*) from pouch.link_preview_jobs where item_id = $1", item.ID).Scan(&jobs); err != nil {
		t.Fatal(err)
	}
	if jobs != 0 {
		t.Errorf("%d jobs left for a deleted item", jobs)
	}
}

func (d testDB) item(t *testing.T, listID, itemID uuid.UUID) db.Item {
	t.Helper()
	items, err := d.store.ListItemsForList(context.Background(), listID)
	if err != nil {
		t.Fatal(err)
	}
	for _, item := range items {
		if item.ID == itemID {
			return item
		}
	}
	t.Fatalf("item %s not found", itemID)
	return db.Item{}
}
