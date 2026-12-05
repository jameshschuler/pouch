package httpapi

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/jameshschuler/pouch/apps/api/internal/auth"
)

var (
	account       = auth.User{ID: uuid.MustParse("3c9e1b7a-5d2f-4e8b-a6c1-0f9d8e7c6b5a")}
	anonymousUser = auth.User{ID: uuid.MustParse("9b8a7c6d-5e4f-4a3b-8c2d-1e0f9a8b7c6d"), Anonymous: true}
)

func newMergeServer(t *testing.T, queries *fakeQueries, authenticator fakeAuthenticator) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(NewHandler(queries, authenticator, queries.wake, []string{allowedOrigin}))
	t.Cleanup(srv.Close)
	return srv
}

func TestMergeUser(t *testing.T) {
	queries := &fakeQueries{}
	srv := newMergeServer(t, queries, fakeAuthenticator{user: account, tokens: map[string]auth.User{"anon-token": anonymousUser}})

	status, body := do(t, http.MethodPost, srv.URL+"/api/v1/me/merge", `{"anonymousToken":"anon-token"}`)

	if status != http.StatusNoContent {
		t.Fatalf("status = %d, want 204 (body %s)", status, body)
	}
	if queries.merged != [2]uuid.UUID{anonymousUser.ID, account.ID} {
		t.Errorf("merged %v, want the anonymous user into the account", queries.merged)
	}
}

func TestMergeUserRefuses(t *testing.T) {
	otherAccount := auth.User{ID: uuid.MustParse("1a2b3c4d-5e6f-4a7b-8c9d-0e1f2a3b4c5d")}
	tests := []struct {
		name       string
		signedIn   auth.User
		body       string
		wantStatus int
		wantBody   string
	}{
		{"missing token", account, `{}`, http.StatusBadRequest, `{"error":"anonymousToken is required"}`},
		{"not json", account, `anon-token`, http.StatusBadRequest, `{"error":"invalid request body"}`},
		{"expired or made-up token", account, `{"anonymousToken":"made-up"}`, http.StatusBadRequest, `{"error":"anonymous session is not valid"}`},
		{"token for a real account", account, `{"anonymousToken":"other-account"}`, http.StatusBadRequest, `{"error":"session is not anonymous"}`},
		{"caller is still anonymous", anonymousUser, `{"anonymousToken":"other-anon"}`, http.StatusForbidden, `{"error":"log in before moving lists"}`},
	}
	tokens := map[string]auth.User{
		"anon-token":    anonymousUser,
		"other-anon":    {ID: uuid.MustParse("2b3c4d5e-6f7a-4b8c-9d0e-1f2a3b4c5d6e"), Anonymous: true},
		"other-account": otherAccount,
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			queries := &fakeQueries{}
			srv := newMergeServer(t, queries, fakeAuthenticator{user: tt.signedIn, tokens: tokens})

			status, body := do(t, http.MethodPost, srv.URL+"/api/v1/me/merge", tt.body)

			if status != tt.wantStatus || body != tt.wantBody {
				t.Errorf("got %d %s, want %d %s", status, body, tt.wantStatus, tt.wantBody)
			}
			if queries.merged != [2]uuid.UUID{} {
				t.Error("merged anyway")
			}
		})
	}
}

func TestMergeUserWhenSupabaseIsDown(t *testing.T) {
	queries := &fakeQueries{}
	srv := newMergeServer(t, queries, fakeAuthenticator{user: account, err: errors.New("call supabase: connection refused")})

	status, body := do(t, http.MethodPost, srv.URL+"/api/v1/me/merge", `{"anonymousToken":"anon-token"}`)

	if status != http.StatusInternalServerError || body != `{"error":"internal server error"}` {
		t.Errorf("got %d %s, want 500", status, body)
	}
	if queries.merged != [2]uuid.UUID{} {
		t.Error("merged without a verified session")
	}
}
