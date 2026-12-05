package db_test

import (
	"context"
	"errors"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jameshschuler/pouch/apps/api/internal/db"
	"github.com/jameshschuler/pouch/apps/api/internal/sharelink"
)

// These tests run against a throwaway Postgres with the migrations applied. CI sets
// POUCH_TEST_DATABASE_URL in the migrations job; without it they're skipped.

type testDB struct {
	store *db.Store
	pool  *pgxpool.Pool
}

func newTestDB(t *testing.T) testDB {
	t.Helper()
	url := os.Getenv("POUCH_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("POUCH_TEST_DATABASE_URL is not set")
	}
	pool, err := pgxpool.New(context.Background(), url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	return testDB{store: db.NewStore(pool), pool: pool}
}

func (d testDB) newUser(t *testing.T) uuid.UUID {
	t.Helper()
	var id uuid.UUID
	if err := d.pool.QueryRow(context.Background(), "insert into auth.users default values returning id").Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

func newListParams(owner uuid.UUID, listType db.ListType) db.CreateListParams {
	return db.CreateListParams{
		Title:             "Theo's first birthday",
		Type:              listType,
		ShareSlug:         sharelink.NewSlug(),
		EditToken:         sharelink.NewToken(),
		CollaboratorToken: sharelink.NewToken(),
		UserID:            owner,
	}
}

func (d testDB) newList(t *testing.T, owner uuid.UUID, listType db.ListType) db.CreateListRow {
	t.Helper()
	list, err := d.store.CreateList(context.Background(), newListParams(owner, listType))
	if err != nil {
		t.Fatal(err)
	}
	return list
}

func (d testDB) newCollaborator(t *testing.T, list db.CreateListRow) uuid.UUID {
	t.Helper()
	user := d.newUser(t)
	params := db.JoinListByTokenParams{Role: db.MemberRoleEditor, Token: list.CollaboratorToken, UserID: user}
	if _, err := d.store.JoinListByToken(context.Background(), params); err != nil {
		t.Fatal(err)
	}
	return user
}

func (d testDB) addItem(t *testing.T, listID, by uuid.UUID, title string, workID *string) db.Item {
	t.Helper()
	source := db.ItemSourceManual
	if workID != nil {
		source = db.ItemSourceOpenLibrary
	}
	item, err := d.store.CreateItem(context.Background(), db.CreateItemParams{
		ListID: listID, AddedBy: &by, Source: source, ExternalID: workID, Title: title, Authors: []string{},
	})
	if err != nil {
		t.Fatal(err)
	}
	return item
}

func (d testDB) roleOf(t *testing.T, list db.CreateListRow, user uuid.UUID) db.MemberRole {
	t.Helper()
	member, err := d.store.GetListForMember(context.Background(), db.GetListForMemberParams{ShareSlug: list.ShareSlug, UserID: user})
	if err != nil {
		t.Fatal(err)
	}
	return member.Role
}

func ptr[T any](v T) *T {
	return &v
}

func TestDeleteItemForMember(t *testing.T) {
	d := newTestDB(t)
	owner := d.newUser(t)
	list := d.newList(t, owner, db.ListTypeAnything)
	collaborator := d.newCollaborator(t, list)
	stranger := d.newUser(t)

	tests := []struct {
		name    string
		addedBy uuid.UUID
		remover uuid.UUID
		slug    string
		allowed bool
	}{
		{"owner removes a collaborator's item", collaborator, owner, list.ShareSlug, true},
		{"collaborator removes their own item", collaborator, collaborator, list.ShareSlug, true},
		{"collaborator can't remove the owner's item", owner, collaborator, list.ShareSlug, false},
		{"stranger can't remove an item", owner, stranger, list.ShareSlug, false},
		{"owner can't remove an item through another list's slug", owner, owner, sharelink.NewSlug(), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			item := d.addItem(t, list.ID, tt.addedBy, "Wooden stacking rings", nil)

			_, err := d.store.DeleteItemForMember(context.Background(), db.DeleteItemForMemberParams{ID: item.ID, ShareSlug: tt.slug, UserID: tt.remover})

			if tt.allowed && err != nil {
				t.Errorf("err = %v, want the item removed", err)
			}
			if !tt.allowed && !errors.Is(err, pgx.ErrNoRows) {
				t.Errorf("err = %v, want no rows", err)
			}
		})
	}
}

func TestUpdateItemForMember(t *testing.T) {
	d := newTestDB(t)
	owner := d.newUser(t)
	list := d.newList(t, owner, db.ListTypeAnything)
	collaborator := d.newCollaborator(t, list)
	stranger := d.newUser(t)

	tests := []struct {
		name    string
		addedBy uuid.UUID
		workID  *string
		editor  uuid.UUID
		slug    string
		allowed bool
	}{
		{"owner edits a collaborator's item", collaborator, nil, owner, list.ShareSlug, true},
		{"collaborator edits their own item", collaborator, nil, collaborator, list.ShareSlug, true},
		{"collaborator can't edit the owner's item", owner, nil, collaborator, list.ShareSlug, false},
		{"stranger can't edit an item", owner, nil, stranger, list.ShareSlug, false},
		{"owner can't edit an item through another list's slug", owner, nil, owner, sharelink.NewSlug(), false},
		{"owner can't edit a book from Open Library", owner, ptr("OL151798W"), owner, list.ShareSlug, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			item := d.addItem(t, list.ID, tt.addedBy, "Wooden stacking rings", tt.workID)

			updated, err := d.store.EditItem(context.Background(), db.UpdateItemForMemberParams{
				Title: "Rainbow stacking rings", Authors: []string{}, URL: ptr("https://example.com/rings"), Notes: ptr("Any color"),
				ID: item.ID, ShareSlug: tt.slug, UserID: tt.editor,
			})

			if tt.allowed && (err != nil || updated.Title != "Rainbow stacking rings" || updated.URL == nil || *updated.URL != "https://example.com/rings" || updated.Notes == nil || *updated.Notes != "Any color") {
				t.Errorf("got %+v, %v, want the item changed", updated, err)
			}
			if !tt.allowed && !errors.Is(err, pgx.ErrNoRows) {
				t.Errorf("err = %v, want no rows", err)
			}
		})
	}
}

func TestSetItemPinnedForMember(t *testing.T) {
	d := newTestDB(t)
	ctx := context.Background()
	owner := d.newUser(t)
	list := d.newList(t, owner, db.ListTypeAnything)
	collaborator := d.newCollaborator(t, list)
	stranger := d.newUser(t)

	tests := []struct {
		name    string
		addedBy uuid.UUID
		pinner  uuid.UUID
		slug    string
		allowed bool
	}{
		{"owner pins a collaborator's item", collaborator, owner, list.ShareSlug, true},
		{"collaborator pins their own item", collaborator, collaborator, list.ShareSlug, true},
		{"collaborator can't pin the owner's item", owner, collaborator, list.ShareSlug, false},
		{"stranger can't pin an item", owner, stranger, list.ShareSlug, false},
		{"owner can't pin through another list's slug", owner, owner, sharelink.NewSlug(), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			item := d.addItem(t, list.ID, tt.addedBy, "Wooden stacking rings", nil)

			pinned, err := d.store.SetItemPinnedForMember(ctx, db.SetItemPinnedForMemberParams{Pinned: true, ID: item.ID, ShareSlug: tt.slug, UserID: tt.pinner})

			if tt.allowed && (err != nil || pinned.PinnedAt == nil) {
				t.Errorf("got %+v, %v, want it pinned", pinned.PinnedAt, err)
			}
			if !tt.allowed && !errors.Is(err, pgx.ErrNoRows) {
				t.Errorf("err = %v, want no rows", err)
			}
		})
	}
}

func TestPinningKeepsTheFirstPinTime(t *testing.T) {
	d := newTestDB(t)
	ctx := context.Background()
	owner := d.newUser(t)
	list := d.newList(t, owner, db.ListTypeAnything)
	item := d.addItem(t, list.ID, owner, "Wooden stacking rings", nil)
	pin := func(pinned bool) *time.Time {
		t.Helper()
		got, err := d.store.SetItemPinnedForMember(ctx, db.SetItemPinnedForMemberParams{Pinned: pinned, ID: item.ID, ShareSlug: list.ShareSlug, UserID: owner})
		if err != nil {
			t.Fatal(err)
		}
		return got.PinnedAt
	}

	first := pin(true)
	if again := pin(true); again == nil || !again.Equal(*first) {
		t.Errorf("pinning again moved the pin from %v to %v", first, again)
	}
	if unpinned := pin(false); unpinned != nil {
		t.Errorf("unpinned = %v, want nil", unpinned)
	}
}

func TestListPreviewItemsForMember(t *testing.T) {
	d := newTestDB(t)
	ctx := context.Background()
	owner := d.newUser(t)
	list := d.newList(t, owner, db.ListTypeAnything)
	stranger := d.newUser(t)
	theirs := d.newList(t, stranger, db.ListTypeAnything)
	d.addItem(t, theirs.ID, stranger, "Not mine", nil)

	bought := d.addItem(t, list.ID, owner, "Bought blanket", nil)
	for _, title := range []string{"Oldest", "Second", "Third", "Newest"} {
		d.addItem(t, list.ID, owner, title, nil)
	}
	pinned := d.addItem(t, list.ID, owner, "Pinned rings", nil)
	if _, err := d.store.SetItemPinnedForMember(ctx, db.SetItemPinnedForMemberParams{Pinned: true, ID: pinned.ID, ShareSlug: list.ShareSlug, UserID: owner}); err != nil {
		t.Fatal(err)
	}
	if _, err := d.store.SetItemBought(ctx, db.SetItemBoughtParams{Bought: true, ID: bought.ID, ShareSlug: list.ShareSlug}); err != nil {
		t.Fatal(err)
	}

	rows, err := d.store.ListPreviewItemsForMember(ctx, db.ListPreviewItemsForMemberParams{UserID: owner, PerList: 4})
	if err != nil {
		t.Fatal(err)
	}

	var titles []string
	for _, row := range rows {
		if row.ListID != list.ID {
			t.Errorf("got an item from list %s", row.ListID)
		}
		titles = append(titles, row.Title)
	}
	want := []string{"Pinned rings", "Newest", "Third", "Second"}
	if !slices.Equal(titles, want) {
		t.Errorf("preview = %v, want %v", titles, want)
	}
}

func TestListChangesAreForOwnersOnly(t *testing.T) {
	d := newTestDB(t)
	owner := d.newUser(t)
	list := d.newList(t, owner, db.ListTypeBooks)
	collaborator := d.newCollaborator(t, list)
	ctx := context.Background()

	_, err := d.store.RenameListForOwner(ctx, db.RenameListForOwnerParams{Title: "Mine now", ShareSlug: list.ShareSlug, UserID: collaborator})
	if !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("collaborator rename: err = %v, want no rows", err)
	}
	_, err = d.store.DeleteListForOwner(ctx, db.DeleteListForOwnerParams{ShareSlug: list.ShareSlug, UserID: collaborator})
	if !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("collaborator delete: err = %v, want no rows", err)
	}

	renamed, err := d.store.RenameListForOwner(ctx, db.RenameListForOwnerParams{Title: "Theo's 1st birthday", ShareSlug: list.ShareSlug, UserID: owner})
	if err != nil || renamed.Title != "Theo's 1st birthday" {
		t.Errorf("owner rename: got %q, %v", renamed.Title, err)
	}
	if _, err := d.store.DeleteListForOwner(ctx, db.DeleteListForOwnerParams{ShareSlug: list.ShareSlug, UserID: owner}); err != nil {
		t.Errorf("owner delete: %v", err)
	}
}

func TestJoinListByToken(t *testing.T) {
	d := newTestDB(t)
	ctx := context.Background()

	t.Run("collaborator link makes an editor", func(t *testing.T) {
		list := d.newList(t, d.newUser(t), db.ListTypeBooks)
		user := d.newCollaborator(t, list)
		if role := d.roleOf(t, list, user); role != db.MemberRoleEditor {
			t.Errorf("role = %q, want editor", role)
		}
	})

	t.Run("edit link makes an owner", func(t *testing.T) {
		list := d.newList(t, d.newUser(t), db.ListTypeBooks)
		user := d.newUser(t)
		if _, err := d.store.JoinListByToken(ctx, db.JoinListByTokenParams{Role: db.MemberRoleOwner, Token: list.EditToken, UserID: user}); err != nil {
			t.Fatal(err)
		}
		if role := d.roleOf(t, list, user); role != db.MemberRoleOwner {
			t.Errorf("role = %q, want owner", role)
		}
	})

	t.Run("edit link upgrades a collaborator to owner", func(t *testing.T) {
		list := d.newList(t, d.newUser(t), db.ListTypeBooks)
		user := d.newCollaborator(t, list)
		if _, err := d.store.JoinListByToken(ctx, db.JoinListByTokenParams{Role: db.MemberRoleOwner, Token: list.EditToken, UserID: user}); err != nil {
			t.Fatal(err)
		}
		if role := d.roleOf(t, list, user); role != db.MemberRoleOwner {
			t.Errorf("role = %q, want owner", role)
		}
	})

	t.Run("collaborator link never downgrades an owner", func(t *testing.T) {
		owner := d.newUser(t)
		list := d.newList(t, owner, db.ListTypeBooks)
		if _, err := d.store.JoinListByToken(ctx, db.JoinListByTokenParams{Role: db.MemberRoleEditor, Token: list.CollaboratorToken, UserID: owner}); err != nil {
			t.Fatal(err)
		}
		if role := d.roleOf(t, list, owner); role != db.MemberRoleOwner {
			t.Errorf("role = %q, want owner", role)
		}
	})

	t.Run("each link only opens its own role", func(t *testing.T) {
		list := d.newList(t, d.newUser(t), db.ListTypeBooks)
		user := d.newUser(t)
		_, err := d.store.JoinListByToken(ctx, db.JoinListByTokenParams{Role: db.MemberRoleOwner, Token: list.CollaboratorToken, UserID: user})
		if !errors.Is(err, pgx.ErrNoRows) {
			t.Errorf("collaborator token as owner: err = %v, want no rows", err)
		}
		_, err = d.store.JoinListByToken(ctx, db.JoinListByTokenParams{Role: db.MemberRoleEditor, Token: list.EditToken, UserID: user})
		if !errors.Is(err, pgx.ErrNoRows) {
			t.Errorf("edit token as editor: err = %v, want no rows", err)
		}
	})
}

func TestSetItemBought(t *testing.T) {
	d := newTestDB(t)
	owner := d.newUser(t)
	list := d.newList(t, owner, db.ListTypeAnything)
	ctx := context.Background()

	item := d.addItem(t, list.ID, owner, "Wooden stacking rings", nil)
	bought, err := d.store.SetItemBought(ctx, db.SetItemBoughtParams{Bought: true, ID: item.ID, ShareSlug: list.ShareSlug})
	if err != nil || bought.BoughtAt == nil {
		t.Fatalf("mark bought: %v, bought at %v", err, bought.BoughtAt)
	}
	again, err := d.store.SetItemBought(ctx, db.SetItemBoughtParams{Bought: true, ID: item.ID, ShareSlug: list.ShareSlug})
	if err != nil || again.BoughtAt == nil || !again.BoughtAt.Equal(*bought.BoughtAt) {
		t.Errorf("marking again changed the time: %v, %v", again.BoughtAt, err)
	}
	undone, err := d.store.SetItemBought(ctx, db.SetItemBoughtParams{Bought: false, ID: item.ID, ShareSlug: list.ShareSlug})
	if err != nil || undone.BoughtAt != nil {
		t.Errorf("undo: %v, bought at %v", err, undone.BoughtAt)
	}

	_, err = d.store.SetItemBought(ctx, db.SetItemBoughtParams{Bought: true, ID: item.ID, ShareSlug: sharelink.NewSlug()})
	if !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("another list's slug: err = %v, want no rows", err)
	}

	hidden := d.addItem(t, list.ID, owner, "Muslin blanket", nil)
	if _, err := d.pool.Exec(ctx, "update pouch.items set hidden_at = now() where id = $1", hidden.ID); err != nil {
		t.Fatal(err)
	}
	_, err = d.store.SetItemBought(ctx, db.SetItemBoughtParams{Bought: true, ID: hidden.ID, ShareSlug: list.ShareSlug})
	if !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("hidden item: err = %v, want no rows", err)
	}
}

func TestImportListIsAllOrNothing(t *testing.T) {
	d := newTestDB(t)
	owner := d.newUser(t)
	params := newListParams(owner, db.ListTypeAnything)
	items := []db.CreateItemParams{
		{AddedBy: &owner, Source: db.ItemSourceManual, Title: "Wooden stacking rings", Authors: []string{}},
		{AddedBy: &owner, Source: db.ItemSourceManual, Title: "Bad link", Authors: []string{}, URL: ptr("ftp://example.com/rings")},
	}

	if _, err := d.store.ImportList(context.Background(), params, items); err == nil {
		t.Fatal("err = nil, want the bad link to fail the import")
	}

	_, err := d.store.GetSharedList(context.Background(), params.ShareSlug)
	if !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("list after failed import: err = %v, want no list", err)
	}
}

func TestCopyItemsSkipsBooksAlreadyOnTheList(t *testing.T) {
	d := newTestDB(t)
	owner := d.newUser(t)
	from := d.newList(t, owner, db.ListTypeBooks)
	to := d.newList(t, owner, db.ListTypeBooks)
	moon := d.addItem(t, from.ID, owner, "Goodnight Moon", ptr("OL2685424W"))
	caterpillar := d.addItem(t, from.ID, owner, "The Very Hungry Caterpillar", ptr("OL1863830W"))
	d.addItem(t, to.ID, owner, "Goodnight Moon", ptr("OL2685424W"))

	copied, err := d.store.CopyItems(context.Background(), db.CopyItemsParams{
		TargetListID: to.ID, UserID: &owner, SourceListID: from.ID, ItemIds: []uuid.UUID{moon.ID, caterpillar.ID},
	})

	if err != nil {
		t.Fatal(err)
	}
	if len(copied) != 1 {
		t.Errorf("copied %d items, want 1 (Goodnight Moon is already there)", len(copied))
	}
}

func TestItemChangesUpdateTheList(t *testing.T) {
	d := newTestDB(t)
	owner := d.newUser(t)
	list := d.newList(t, owner, db.ListTypeAnything)
	ctx := context.Background()
	lastWeek := time.Now().Add(-7 * 24 * time.Hour)

	listUpdatedAfter := func(t *testing.T, change func()) {
		t.Helper()
		if _, err := d.pool.Exec(ctx, "update pouch.lists set updated_at = $1 where id = $2", lastWeek, list.ID); err != nil {
			t.Fatal(err)
		}
		change()
		var updatedAt time.Time
		if err := d.pool.QueryRow(ctx, "select updated_at from pouch.lists where id = $1", list.ID).Scan(&updatedAt); err != nil {
			t.Fatal(err)
		}
		if !updatedAt.After(lastWeek.Add(time.Hour)) {
			t.Errorf("list updated at %v, want it bumped", updatedAt)
		}
	}

	var item db.Item
	t.Run("adding an item", func(t *testing.T) {
		listUpdatedAfter(t, func() { item = d.addItem(t, list.ID, owner, "Wooden stacking rings", nil) })
	})
	t.Run("marking it bought", func(t *testing.T) {
		listUpdatedAfter(t, func() {
			if _, err := d.store.SetItemBought(ctx, db.SetItemBoughtParams{Bought: true, ID: item.ID, ShareSlug: list.ShareSlug}); err != nil {
				t.Fatal(err)
			}
		})
	})
	t.Run("removing it", func(t *testing.T) {
		listUpdatedAfter(t, func() {
			if _, err := d.store.DeleteItemForMember(ctx, db.DeleteItemForMemberParams{ID: item.ID, ShareSlug: list.ShareSlug, UserID: owner}); err != nil {
				t.Fatal(err)
			}
		})
	})
}

func TestMergeUser(t *testing.T) {
	d := newTestDB(t)
	ctx := context.Background()
	anonymous := d.newUser(t)
	account := d.newUser(t)

	onlyAnonymous := d.newList(t, anonymous, db.ListTypeBooks)
	anonymousOwnsAccountCollaborates := d.newList(t, anonymous, db.ListTypeAnything)
	if _, err := d.store.JoinListByToken(ctx, db.JoinListByTokenParams{Role: db.MemberRoleEditor, Token: anonymousOwnsAccountCollaborates.CollaboratorToken, UserID: account}); err != nil {
		t.Fatal(err)
	}
	accountOwnsAnonymousCollaborates := d.newList(t, account, db.ListTypeAnything)
	if _, err := d.store.JoinListByToken(ctx, db.JoinListByTokenParams{Role: db.MemberRoleEditor, Token: accountOwnsAnonymousCollaborates.CollaboratorToken, UserID: anonymous}); err != nil {
		t.Fatal(err)
	}
	item := d.addItem(t, accountOwnsAnonymousCollaborates.ID, anonymous, "Wooden stacking rings", nil)

	if err := d.store.MergeUser(ctx, anonymous, account); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name string
		list db.CreateListRow
		want db.MemberRole
	}{
		{"a list only the anonymous user had", onlyAnonymous, db.MemberRoleOwner},
		{"the higher role wins", anonymousOwnsAccountCollaborates, db.MemberRoleOwner},
		{"the account keeps its own higher role", accountOwnsAnonymousCollaborates, db.MemberRoleOwner},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if role := d.roleOf(t, tt.list, account); role != tt.want {
				t.Errorf("role = %q, want %q", role, tt.want)
			}
		})
	}

	lists, err := d.store.ListListsForMember(ctx, anonymous)
	if err != nil || len(lists) != 0 {
		t.Errorf("anonymous user still on %d lists (%v), want none", len(lists), err)
	}
	items, err := d.store.ListItemsForList(ctx, accountOwnsAnonymousCollaborates.ID)
	if err != nil || len(items) != 1 || items[0].ID != item.ID || items[0].AddedBy == nil || *items[0].AddedBy != account {
		t.Errorf("item added by = %v (%v), want the account", items, err)
	}
}

func TestMergeUserKeepsWhenTheyJoined(t *testing.T) {
	d := newTestDB(t)
	ctx := context.Background()
	anonymous := d.newUser(t)
	account := d.newUser(t)
	list := d.newList(t, anonymous, db.ListTypeBooks)
	joined := time.Date(2026, 3, 14, 9, 30, 0, 0, time.UTC)
	if _, err := d.pool.Exec(ctx, "update pouch.list_members set created_at = $1 where user_id = $2", joined, anonymous); err != nil {
		t.Fatal(err)
	}

	if err := d.store.MergeUser(ctx, anonymous, account); err != nil {
		t.Fatal(err)
	}

	var got time.Time
	if err := d.pool.QueryRow(ctx, "select created_at from pouch.list_members where list_id = $1 and user_id = $2", list.ID, account).Scan(&got); err != nil {
		t.Fatal(err)
	}
	if !got.Equal(joined) {
		t.Errorf("joined at %v, want %v", got, joined)
	}
}

func TestMergeUserWithNothingToMove(t *testing.T) {
	d := newTestDB(t)

	if err := d.store.MergeUser(context.Background(), d.newUser(t), d.newUser(t)); err != nil {
		t.Errorf("err = %v, want nil", err)
	}
}
