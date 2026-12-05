package httpapi

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jameshschuler/pouch/apps/api/internal/db"
)

func TestResetLink(t *testing.T) {
	tests := []struct {
		link  string
		check func(db.ResetListLinksForOwnerParams) bool
	}{
		{"share", func(p db.ResetListLinksForOwnerParams) bool {
			return p.NewShareSlug != nil && p.NewEditToken == nil && p.NewCollaboratorToken == nil
		}},
		{"edit", func(p db.ResetListLinksForOwnerParams) bool {
			return p.NewShareSlug == nil && p.NewEditToken != nil && p.NewCollaboratorToken == nil
		}},
		{"collaborator", func(p db.ResetListLinksForOwnerParams) bool {
			return p.NewShareSlug == nil && p.NewEditToken == nil && p.NewCollaboratorToken != nil
		}},
	}
	for _, tt := range tests {
		t.Run(tt.link, func(t *testing.T) {
			queries := &fakeQueries{}
			srv := newTestServerWith(t, queries)

			status, body := do(t, http.MethodPost, srv.URL+"/api/v1/lists/"+shareSlug+"/links/reset", `{"link":"`+tt.link+`"}`)

			if status != http.StatusOK {
				t.Fatalf("got %d %s, want 200", status, body)
			}
			if len(queries.resetArgs) != 1 || !tt.check(queries.resetArgs[0]) {
				t.Fatalf("params = %+v, want only the %s link replaced", queries.resetArgs, tt.link)
			}
			got := queries.resetArgs[0]
			if got.ShareSlug != shareSlug || got.UserID != testUser.ID {
				t.Errorf("params = %+v, want the list and the signed-in user", got)
			}
		})
	}
}

func TestResetLinkTriesAgainWhenTaken(t *testing.T) {
	taken := &pgconn.PgError{Code: uniqueViolation, ConstraintName: "lists_share_slug_key"}
	queries := &fakeQueries{resetErrs: []error{taken, nil}}
	srv := newTestServerWith(t, queries)

	status, body := do(t, http.MethodPost, srv.URL+"/api/v1/lists/"+shareSlug+"/links/reset", `{"link":"share"}`)

	if status != http.StatusOK || len(queries.resetArgs) != 2 || *queries.resetArgs[0].NewShareSlug == *queries.resetArgs[1].NewShareSlug {
		t.Errorf("got %d %s after %d tries, want a second try with a new slug", status, body, len(queries.resetArgs))
	}
}

func TestResetLinkRefuses(t *testing.T) {
	tests := []struct {
		name       string
		queries    *fakeQueries
		slug       string
		body       string
		wantStatus int
		wantBody   string
	}{
		{"unknown link", &fakeQueries{}, shareSlug, `{"link":"giver"}`, http.StatusBadRequest, `{"error":"link must be share, edit or collaborator"}`},
		{"collaborator", &fakeQueries{role: db.MemberRoleEditor}, shareSlug, `{"link":"share"}`, http.StatusForbidden, `{"error":"only owners can reset links"}`},
		{"list not found", &fakeQueries{}, missingSlug, `{"link":"share"}`, http.StatusNotFound, `{"error":"list not found"}`},
		{"no longer an owner", &fakeQueries{resetErrs: []error{pgx.ErrNoRows}}, shareSlug, `{"link":"share"}`, http.StatusNotFound, `{"error":"list not found"}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := newTestServerWith(t, tt.queries)

			status, body := do(t, http.MethodPost, srv.URL+"/api/v1/lists/"+tt.slug+"/links/reset", tt.body)

			if status != tt.wantStatus || body != tt.wantBody {
				t.Errorf("got %d %s, want %d %s", status, body, tt.wantStatus, tt.wantBody)
			}
		})
	}
}

func newAccountServer(t *testing.T, queries *fakeQueries, authenticator fakeAuthenticator) *httptest.Server {
	t.Helper()
	authenticator.user = testUser
	srv := httptest.NewServer(NewHandler(queries, authenticator, queries.wake, []string{allowedOrigin}))
	t.Cleanup(srv.Close)
	return srv
}

func TestDeleteAccount(t *testing.T) {
	queries := &fakeQueries{owned: []uuid.UUID{listID}}
	var deleted uuid.UUID
	srv := newAccountServer(t, queries, fakeAuthenticator{deleted: &deleted})

	status, body := do(t, http.MethodDelete, srv.URL+"/api/v1/me", "")

	if status != http.StatusNoContent {
		t.Fatalf("got %d %s, want 204", status, body)
	}
	if queries.ownedBy != testUser.ID || deleted != testUser.ID {
		t.Errorf("looked up lists of %v and deleted user %v, want the signed-in user for both", queries.ownedBy, deleted)
	}
	if len(queries.unowned) != 1 || queries.unowned[0] != listID {
		t.Errorf("deleted lists %v, want the ones only they owned", queries.unowned)
	}
}

func TestDeleteAccountFails(t *testing.T) {
	tests := []struct {
		name         string
		queries      *fakeQueries
		deleteErr    error
		wantDeleted  bool
		wantListsRun bool
	}{
		{"owned lists can't be read", &fakeQueries{ownedErr: errors.New("connection refused")}, nil, false, false},
		{"supabase refuses, so nothing is deleted", &fakeQueries{owned: []uuid.UUID{listID}}, errors.New("supabase returned 401"), true, false},
		{"lists can't be deleted after the user is gone", &fakeQueries{owned: []uuid.UUID{listID}, unownedErr: errors.New("connection refused")}, nil, true, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var deleted uuid.UUID
			srv := newAccountServer(t, tt.queries, fakeAuthenticator{deleted: &deleted, deleteErr: tt.deleteErr})

			status, body := do(t, http.MethodDelete, srv.URL+"/api/v1/me", "")

			if status != http.StatusInternalServerError || body != `{"error":"internal server error"}` {
				t.Errorf("got %d %s, want 500", status, body)
			}
			if (deleted != uuid.Nil) != tt.wantDeleted {
				t.Errorf("user deleted = %v, want %v", deleted != uuid.Nil, tt.wantDeleted)
			}
			if (tt.queries.unowned != nil) != tt.wantListsRun {
				t.Errorf("deleted lists = %v, want attempted %v", tt.queries.unowned, tt.wantListsRun)
			}
		})
	}
}
