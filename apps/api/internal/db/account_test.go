package db_test

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jameshschuler/pouch/apps/api/internal/db"
)

func TestResetListLinksForOwner(t *testing.T) {
	d := newTestDB(t)
	ctx := context.Background()
	owner := d.newUser(t)
	list := d.newList(t, owner, db.ListTypeAnything)
	collaborator := d.newCollaborator(t, list)
	slug, token := "nEwSlUg001", "newtoken0000001"

	if _, err := d.store.ResetListLinksForOwner(ctx, db.ResetListLinksForOwnerParams{NewShareSlug: &slug, ShareSlug: list.ShareSlug, UserID: collaborator}); !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("collaborator reset: err = %v, want no rows", err)
	}

	reset, err := d.store.ResetListLinksForOwner(ctx, db.ResetListLinksForOwnerParams{NewShareSlug: &slug, ShareSlug: list.ShareSlug, UserID: owner})
	if err != nil {
		t.Fatal(err)
	}
	if reset.ShareSlug != slug || reset.EditToken != list.EditToken || reset.CollaboratorToken != list.CollaboratorToken {
		t.Errorf("after share reset = %+v, want only the slug changed", reset)
	}

	reset, err = d.store.ResetListLinksForOwner(ctx, db.ResetListLinksForOwnerParams{NewCollaboratorToken: &token, ShareSlug: slug, UserID: owner})
	if err != nil {
		t.Fatal(err)
	}
	if reset.CollaboratorToken != token || reset.ShareSlug != slug || reset.EditToken != list.EditToken {
		t.Errorf("after collaborator reset = %+v, want only the collaborator token changed", reset)
	}
	if _, err := d.store.JoinListByToken(ctx, db.JoinListByTokenParams{Role: db.MemberRoleEditor, Token: list.CollaboratorToken, UserID: d.newUser(t)}); !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("old collaborator link: err = %v, want it to stop working", err)
	}
	moved := list
	moved.ShareSlug = slug
	if role := d.roleOf(t, moved, collaborator); role != db.MemberRoleEditor {
		t.Errorf("collaborator role = %q, want them kept", role)
	}
}

func TestDeletingAUserDeletesListsTheyOwnedAlone(t *testing.T) {
	d := newTestDB(t)
	ctx := context.Background()
	user, other := d.newUser(t), d.newUser(t)
	ownedAlone := d.newList(t, user, db.ListTypeAnything)
	ownedTogether := d.newList(t, user, db.ListTypeAnything)
	if _, err := d.store.JoinListByToken(ctx, db.JoinListByTokenParams{Role: db.MemberRoleOwner, Token: ownedTogether.EditToken, UserID: other}); err != nil {
		t.Fatal(err)
	}
	collaborating := d.newList(t, other, db.ListTypeAnything)
	if _, err := d.store.JoinListByToken(ctx, db.JoinListByTokenParams{Role: db.MemberRoleEditor, Token: collaborating.CollaboratorToken, UserID: user}); err != nil {
		t.Fatal(err)
	}
	ownedWithCollaborator := d.newList(t, user, db.ListTypeAnything)
	if _, err := d.store.JoinListByToken(ctx, db.JoinListByTokenParams{Role: db.MemberRoleEditor, Token: ownedWithCollaborator.CollaboratorToken, UserID: other}); err != nil {
		t.Fatal(err)
	}
	if _, err := d.store.RemoveMemberForOwner(ctx, db.RemoveMemberForOwnerParams{MemberID: other, UserID: user, ShareSlug: ownedWithCollaborator.ShareSlug}); err != nil {
		t.Fatal(err)
	}
	if _, err := d.store.JoinListByToken(ctx, db.JoinListByTokenParams{Role: db.MemberRoleEditor, Token: ownedWithCollaborator.CollaboratorToken, UserID: other}); err != nil {
		t.Fatal(err)
	}
	if _, err := d.store.GetSharedList(ctx, ownedWithCollaborator.ShareSlug); err != nil {
		t.Fatalf("removing a collaborator deleted the list: %v", err)
	}

	if _, err := d.pool.Exec(ctx, "set role supabase_auth_admin; delete from auth.users where id = '"+user.String()+"'; reset role"); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name string
		list db.CreateListRow
		kept bool
	}{
		{"list only they owned is deleted", ownedAlone, false},
		{"list they owned with a collaborator is deleted", ownedWithCollaborator, false},
		{"list with another owner is kept", ownedTogether, true},
		{"list they collaborated on is kept", collaborating, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := d.store.GetSharedList(ctx, tt.list.ShareSlug)
			if kept := err == nil; kept != tt.kept {
				t.Errorf("kept = %v (%v), want %v", kept, err, tt.kept)
			}
		})
	}
}

func TestMergeKeepsListsWhenOwnershipMoves(t *testing.T) {
	d := newTestDB(t)
	ctx := context.Background()
	anonymous, account := d.newUser(t), d.newUser(t)
	list := d.newList(t, anonymous, db.ListTypeAnything)

	if err := d.store.MergeUser(ctx, anonymous, account); err != nil {
		t.Fatal(err)
	}

	if _, err := d.store.GetSharedList(ctx, list.ShareSlug); err != nil {
		t.Errorf("merging deleted the list: %v", err)
	}
}
