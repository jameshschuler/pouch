package httpapi

import (
	"context"
	"errors"
	"github.com/google/uuid"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jameshschuler/pouch/apps/api/internal/auth"
	"github.com/jameshschuler/pouch/apps/api/internal/db"
)

type rejectingAuthenticator struct{}

func (rejectingAuthenticator) Verify(context.Context, string) (auth.User, error) {
	return auth.User{}, auth.ErrInvalidToken
}

func (rejectingAuthenticator) DeleteUser(context.Context, uuid.UUID) error {
	return nil
}

func (rejectingAuthenticator) Middleware(http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	})
}

func TestGetSharedList(t *testing.T) {
	workID := "OL151798W"
	queries := &fakeQueries{items: []db.Item{{ID: itemID, Source: db.ItemSourceOpenLibrary, ExternalID: &workID, Title: "Goodnight Moon", Authors: []string{"Margaret Wise Brown"}, CreatedAt: createdAt}}}
	srv := httptest.NewServer(NewHandler(queries, rejectingAuthenticator{}, queries.wake, []string{allowedOrigin}))
	t.Cleanup(srv.Close)

	status, body := do(t, http.MethodGet, srv.URL+"/api/v1/shared-lists/"+shareSlug, "")

	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d without signing in (body %s)", status, http.StatusOK, body)
	}
	if queries.sharedSlug != shareSlug || queries.itemsList != listID {
		t.Errorf("looked up slug %q and items for %s", queries.sharedSlug, queries.itemsList)
	}
	if !strings.HasPrefix(body, `{"title":"Bedtime books","type":"books","items":[{"id":"5d2c8e1a-7b3f-4a6d-9e0c-1f2a3b4c5d6e"`) {
		t.Errorf("body = %s", body)
	}
	for _, private := range []string{"editToken", editToken, "shareSlug"} {
		if strings.Contains(body, private) {
			t.Errorf("body leaks %q: %s", private, body)
		}
	}
}

func TestSharedListErrors(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		wantStatus int
		wantBody   string
	}{
		{"unknown share link", pgx.ErrNoRows, http.StatusNotFound, `{"error":"list not found"}`},
		{"database error", errors.New("connection refused"), http.StatusInternalServerError, `{"error":"internal server error"}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := newTestServerWith(t, &fakeQueries{err: tt.err})

			status, body := do(t, http.MethodGet, srv.URL+"/api/v1/shared-lists/nope", "")

			if status != tt.wantStatus || body != tt.wantBody {
				t.Errorf("got %d %s, want %d %s", status, body, tt.wantStatus, tt.wantBody)
			}
		})
	}
}

func TestOtherRoutesStillNeedSignIn(t *testing.T) {
	srv := httptest.NewServer(NewHandler(&fakeQueries{}, rejectingAuthenticator{}, func() {}, []string{allowedOrigin}))
	t.Cleanup(srv.Close)

	for _, path := range []string{"/api/v1/me", "/api/v1/lists", "/api/v1/lists/" + shareSlug} {
		if status, _ := do(t, http.MethodGet, srv.URL+path, ""); status != http.StatusUnauthorized {
			t.Errorf("GET %s = %d, want 401", path, status)
		}
	}
}

func boughtURL(base string) string {
	return base + "/api/v1/shared-lists/" + shareSlug + "/items/" + itemID.String() + "/bought"
}

func TestMarkBoughtWithoutSigningIn(t *testing.T) {
	tests := []struct {
		name       string
		method     string
		wantBought bool
		wantField  string
	}{
		{"mark bought", http.MethodPut, true, `"boughtAt":"2026-11-28T09:30:00Z"`},
		{"undo", http.MethodDelete, false, `"boughtAt":null`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			queries := &fakeQueries{}
			srv := httptest.NewServer(NewHandler(queries, rejectingAuthenticator{}, queries.wake, []string{allowedOrigin}))
			t.Cleanup(srv.Close)

			status, body := do(t, tt.method, boughtURL(srv.URL), "")

			if status != http.StatusOK {
				t.Fatalf("status = %d, want %d without signing in (body %s)", status, http.StatusOK, body)
			}
			if *queries.boughtArgs != (db.SetItemBoughtParams{Bought: tt.wantBought, ID: itemID, ShareSlug: shareSlug}) {
				t.Errorf("params = %+v", *queries.boughtArgs)
			}
			if !strings.Contains(body, tt.wantField) {
				t.Errorf("body = %s, want %s", body, tt.wantField)
			}
		})
	}
}

func TestMarkBoughtErrors(t *testing.T) {
	tests := []struct {
		name       string
		path       string
		err        error
		wantStatus int
		wantBody   string
	}{
		{"item not on this list", "", pgx.ErrNoRows, http.StatusNotFound, `{"error":"item not found"}`},
		{"item id isn't a uuid", "/api/v1/shared-lists/" + shareSlug + "/items/rings/bought", nil, http.StatusNotFound, `{"error":"item not found"}`},
		{"database error", "", errors.New("connection refused"), http.StatusInternalServerError, `{"error":"internal server error"}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := newTestServerWith(t, &fakeQueries{err: tt.err})
			url := boughtURL(srv.URL)
			if tt.path != "" {
				url = srv.URL + tt.path
			}

			status, body := do(t, http.MethodPut, url, "")

			if status != tt.wantStatus || body != tt.wantBody {
				t.Errorf("got %d %s, want %d %s", status, body, tt.wantStatus, tt.wantBody)
			}
		})
	}
}
