package httpapi

import (
	"errors"
	"net/http"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jameshschuler/pouch/apps/api/internal/db"
)

func TestOpenEditLink(t *testing.T) {
	queries := &fakeQueries{}
	srv := newTestServerWith(t, queries)

	status, body := do(t, http.MethodPost, srv.URL+"/api/v1/edit-links/open", `{"token":"`+editToken+`"}`)

	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (body %s)", status, http.StatusOK, body)
	}
	if queries.joinParams != (db.JoinListByEditTokenParams{EditToken: editToken, UserID: testUser.ID}) {
		t.Errorf("params = %+v, want the token and the signed-in user", queries.joinParams)
	}
	if want := `{"listId":"0b9a3f6e-2c1d-4e5f-8a7b-9c0d1e2f3a4b"}`; body != want {
		t.Errorf("body = %s, want %s", body, want)
	}
}

func TestOpenEditLinkRejectsBadInput(t *testing.T) {
	tests := []struct {
		name    string
		body    string
		wantErr string
	}{
		{"missing token", `{}`, "token is required"},
		{"empty token", `{"token":""}`, "token is required"},
		{"not json", `token=Ab3x9QkZ`, "invalid request body"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			queries := &fakeQueries{}
			srv := newTestServerWith(t, queries)

			status, body := do(t, http.MethodPost, srv.URL+"/api/v1/edit-links/open", tt.body)

			if status != http.StatusBadRequest || body != `{"error":"`+tt.wantErr+`"}` {
				t.Errorf("got %d %s, want 400 %s", status, body, tt.wantErr)
			}
			if queries.joinParams != (db.JoinListByEditTokenParams{}) {
				t.Error("JoinListByEditToken was called for invalid input")
			}
		})
	}
}

func TestOpenEditLinkErrors(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		wantStatus int
		wantBody   string
	}{
		{"unknown token", pgx.ErrNoRows, http.StatusNotFound, `{"error":"edit link not found"}`},
		{"database error", errors.New("connection refused"), http.StatusInternalServerError, `{"error":"internal server error"}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := newTestServerWith(t, &fakeQueries{err: tt.err})

			status, body := do(t, http.MethodPost, srv.URL+"/api/v1/edit-links/open", `{"token":"`+editToken+`"}`)

			if status != tt.wantStatus || body != tt.wantBody {
				t.Errorf("got %d %s, want %d %s", status, body, tt.wantStatus, tt.wantBody)
			}
		})
	}
}
