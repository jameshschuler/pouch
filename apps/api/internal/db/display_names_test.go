package db_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jameshschuler/pouch/apps/api/internal/db"
)

func TestDisplayName(t *testing.T) {
	d := newTestDB(t)
	ctx := context.Background()
	user := d.newUser(t)

	if _, err := d.store.GetDisplayName(ctx, user); !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("before saving: err = %v, want no rows", err)
	}
	for _, name := range []string{"Sam", "Sam Rivera"} {
		if _, err := d.store.SetDisplayName(ctx, db.SetDisplayNameParams{UserID: user, DisplayName: name}); err != nil {
			t.Fatal(err)
		}
	}
	if got, err := d.store.GetDisplayName(ctx, user); err != nil || got != "Sam Rivera" {
		t.Errorf("name = %q, %v, want the latest name", got, err)
	}
}

func TestListMembersForList(t *testing.T) {
	d := newTestDB(t)
	ctx := context.Background()
	owner, collaborator, stranger := d.newUser(t), d.newUser(t), d.newUser(t)
	list := d.newList(t, owner, db.ListTypeAnything)
	d.newList(t, stranger, db.ListTypeAnything)
	if _, err := d.store.JoinListByToken(ctx, db.JoinListByTokenParams{Role: db.MemberRoleEditor, Token: list.CollaboratorToken, UserID: collaborator}); err != nil {
		t.Fatal(err)
	}
	if _, err := d.store.SetDisplayName(ctx, db.SetDisplayNameParams{UserID: collaborator, DisplayName: "Sam"}); err != nil {
		t.Fatal(err)
	}

	members, err := d.store.ListMembersForList(ctx, list.ID)
	if err != nil {
		t.Fatal(err)
	}
	want := []db.ListMembersForListRow{{UserID: owner, Role: db.MemberRoleOwner}, {UserID: collaborator, Role: db.MemberRoleEditor}}
	if len(members) != 2 || members[0] != want[0] || members[1] != want[1] {
		t.Errorf("members = %+v, want the owner, then the collaborator", members)
	}
}

func TestListNamesForList(t *testing.T) {
	d := newTestDB(t)
	ctx := context.Background()
	owner, sam, alex, stranger := d.newUser(t), d.newUser(t), d.newUser(t), d.newUser(t)
	list := d.newList(t, owner, db.ListTypeAnything)
	for _, user := range []uuid.UUID{sam, alex} {
		if _, err := d.store.JoinListByToken(ctx, db.JoinListByTokenParams{Role: db.MemberRoleEditor, Token: list.CollaboratorToken, UserID: user}); err != nil {
			t.Fatal(err)
		}
	}
	d.addItem(t, list.ID, alex, "Play silks", nil)
	for user, name := range map[uuid.UUID]string{sam: "Sam", alex: "Alex", stranger: "Riley"} {
		if _, err := d.store.SetDisplayName(ctx, db.SetDisplayNameParams{UserID: user, DisplayName: name}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := d.store.RemoveMemberForOwner(ctx, db.RemoveMemberForOwnerParams{MemberID: alex, UserID: owner, ShareSlug: list.ShareSlug}); err != nil {
		t.Fatal(err)
	}

	rows, err := d.store.ListNamesForList(ctx, list.ID)
	if err != nil {
		t.Fatal(err)
	}
	got := map[uuid.UUID]string{}
	for _, row := range rows {
		got[row.UserID] = row.DisplayName
	}
	if len(got) != 2 || got[sam] != "Sam" || got[alex] != "Alex" {
		t.Errorf("names = %v, want Sam and Alex (removed, but added an item) and nobody else", got)
	}
}

func TestRemoveMemberForOwner(t *testing.T) {
	d := newTestDB(t)
	ctx := context.Background()
	owner, collaborator, other, coOwner := d.newUser(t), d.newUser(t), d.newUser(t), d.newUser(t)
	list := d.newList(t, owner, db.ListTypeAnything)
	for _, user := range []db.JoinListByTokenParams{
		{Role: db.MemberRoleEditor, Token: list.CollaboratorToken, UserID: collaborator},
		{Role: db.MemberRoleEditor, Token: list.CollaboratorToken, UserID: other},
		{Role: db.MemberRoleOwner, Token: list.EditToken, UserID: coOwner},
	} {
		if _, err := d.store.JoinListByToken(ctx, user); err != nil {
			t.Fatal(err)
		}
	}
	item := d.addItem(t, list.ID, collaborator, "Play silks", nil)

	tests := []struct {
		name    string
		remover string
		params  db.RemoveMemberForOwnerParams
		allowed bool
	}{
		{"collaborator can't remove another member", "collaborator", db.RemoveMemberForOwnerParams{MemberID: other, UserID: collaborator, ShareSlug: list.ShareSlug}, false},
		{"owner can't remove themselves", "owner", db.RemoveMemberForOwnerParams{MemberID: owner, UserID: owner, ShareSlug: list.ShareSlug}, false},
		{"owner can't remove another owner", "owner", db.RemoveMemberForOwnerParams{MemberID: coOwner, UserID: owner, ShareSlug: list.ShareSlug}, false},
		{"owner can't remove through another list's slug", "owner", db.RemoveMemberForOwnerParams{MemberID: collaborator, UserID: owner, ShareSlug: "nOtAsLuG00"}, false},
		{"owner removes a collaborator", "owner", db.RemoveMemberForOwnerParams{MemberID: collaborator, UserID: owner, ShareSlug: list.ShareSlug}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := d.store.RemoveMemberForOwner(ctx, tt.params)
			if tt.allowed && err != nil {
				t.Fatal(err)
			}
			if !tt.allowed && !errors.Is(err, pgx.ErrNoRows) {
				t.Errorf("err = %v, want no rows", err)
			}
		})
	}

	members, err := d.store.ListMembersForList(ctx, list.ID)
	if err != nil || len(members) != 3 {
		t.Errorf("members = %+v, %v, want both owners and the other collaborator", members, err)
	}
	items, err := d.store.ListItemsForList(ctx, list.ID)
	if err != nil || len(items) != 1 || items[0].ID != item.ID {
		t.Errorf("items = %+v, %v, want the removed member's item kept", items, err)
	}
}

func TestMergeUserMovesTheName(t *testing.T) {
	tests := []struct {
		name        string
		accountName string
		want        string
	}{
		{"account without a name takes it", "", "Sam"},
		{"account keeps its own name", "Samantha", "Samantha"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := newTestDB(t)
			ctx := context.Background()
			anonymous, account := d.newUser(t), d.newUser(t)
			if _, err := d.store.SetDisplayName(ctx, db.SetDisplayNameParams{UserID: anonymous, DisplayName: "Sam"}); err != nil {
				t.Fatal(err)
			}
			if tt.accountName != "" {
				if _, err := d.store.SetDisplayName(ctx, db.SetDisplayNameParams{UserID: account, DisplayName: tt.accountName}); err != nil {
					t.Fatal(err)
				}
			}

			if err := d.store.MergeUser(ctx, anonymous, account); err != nil {
				t.Fatal(err)
			}

			if got, err := d.store.GetDisplayName(ctx, account); err != nil || got != tt.want {
				t.Errorf("name = %q, %v, want %q", got, err, tt.want)
			}
			if _, err := d.store.GetDisplayName(ctx, anonymous); !errors.Is(err, pgx.ErrNoRows) {
				t.Errorf("anonymous user's name: err = %v, want it moved away", err)
			}
		})
	}
}
