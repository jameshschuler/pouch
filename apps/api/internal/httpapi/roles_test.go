package httpapi

import (
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jameshschuler/pouch/apps/api/internal/db"
)

func TestGetListHidesTokensFromEditors(t *testing.T) {
	someoneElse := uuid.MustParse("9a8b7c6d-5e4f-4a3b-8c2d-1e0f9a8b7c6d")
	queries := &fakeQueries{role: db.MemberRoleEditor, items: []db.Item{
		{ID: itemID, Source: db.ItemSourceManual, Title: "Mine", Authors: []string{}, AddedBy: &testUser.ID, CreatedAt: createdAt},
		{ID: uuid.MustParse("7e6d5c4b-3a29-4180-9f8e-7d6c5b4a3928"), Source: db.ItemSourceManual, Title: "Theirs", Authors: []string{}, AddedBy: &someoneElse, CreatedAt: createdAt},
	}}
	srv := newTestServerWith(t, queries)

	status, body := do(t, http.MethodGet, srv.URL+"/api/v1/lists/"+shareSlug, "")

	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d", status, http.StatusOK)
	}
	for _, want := range []string{`"role":"editor"`, `"editToken":null`, `"collaboratorToken":null`} {
		if !strings.Contains(body, want) {
			t.Errorf("body = %s, want it to contain %s", body, want)
		}
	}
	if strings.Contains(body, editToken) || strings.Contains(body, collabTok) {
		t.Errorf("body leaks a token to an editor: %s", body)
	}
	if !strings.Contains(body, `"title":"Mine",`) || strings.Count(body, `"addedByYou":true`) != 1 {
		t.Errorf("want only the editor's own item marked addedByYou: %s", body)
	}
}

func TestDeleteListIsForOwnersOnly(t *testing.T) {
	queries := &fakeQueries{role: db.MemberRoleEditor}
	srv := newTestServerWith(t, queries)

	status, body := do(t, http.MethodDelete, srv.URL+"/api/v1/lists/"+shareSlug, "")

	if status != http.StatusForbidden || body != `{"error":"only owners can delete a list"}` {
		t.Errorf("got %d %s, want 403", status, body)
	}
	if queries.deleteList != (db.DeleteListForMemberParams{}) {
		t.Error("DeleteListForMember was called for an editor")
	}
}

func TestRenameListIsForOwnersOnly(t *testing.T) {
	queries := &fakeQueries{role: db.MemberRoleEditor}
	srv := newTestServerWith(t, queries)

	status, body := do(t, http.MethodPatch, srv.URL+"/api/v1/lists/"+shareSlug, `{"title":"Mine now"}`)

	if status != http.StatusForbidden || body != `{"error":"only owners can rename a list"}` {
		t.Errorf("got %d %s, want 403", status, body)
	}
	if queries.renameList != (db.RenameListForOwnerParams{}) {
		t.Error("RenameListForOwner was called for an editor")
	}
}

func TestCreateItemRecordsWhoAddedIt(t *testing.T) {
	queries := &fakeQueries{role: db.MemberRoleEditor, listType: db.ListTypeAnything}
	srv := newTestServerWith(t, queries)

	status, body := do(t, http.MethodPost, itemsURL(srv.URL), `{"title":"Wooden stacking rings"}`)

	if status != http.StatusCreated {
		t.Fatalf("status = %d, want %d (body %s)", status, http.StatusCreated, body)
	}
	if queries.newItem.AddedBy == nil || *queries.newItem.AddedBy != testUser.ID {
		t.Errorf("added by = %v, want the signed-in user", queries.newItem.AddedBy)
	}
	if !strings.Contains(body, `"addedByYou":true`) {
		t.Errorf("body = %s, want addedByYou true", body)
	}
}
