package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jameshschuler/pouch/apps/api/internal/db"
)

var (
	listID    = uuid.MustParse("0b9a3f6e-2c1d-4e5f-8a7b-9c0d1e2f3a4b")
	createdAt = time.Date(2026, 11, 28, 9, 30, 0, 0, time.UTC)
)

type fakeQueries struct {
	created    db.CreateListParams
	createErrs []error
	slugs      []string
	lists      []db.ListListsForOwnerRow
	listsOwner uuid.UUID
	getParams  db.GetListForOwnerParams
	err        error
}

func (f *fakeQueries) CreateList(_ context.Context, arg db.CreateListParams) (db.List, error) {
	f.created = arg
	f.slugs = append(f.slugs, arg.ShareSlug)
	if len(f.createErrs) > 0 {
		err := f.createErrs[0]
		f.createErrs = f.createErrs[1:]
		return db.List{}, err
	}
	if f.err != nil {
		return db.List{}, f.err
	}
	return db.List{ID: listID, OwnerID: arg.OwnerID, Kind: arg.Kind, Title: arg.Title, ShareSlug: arg.ShareSlug, CreatedAt: createdAt}, nil
}

func (f *fakeQueries) ListListsForOwner(_ context.Context, ownerID uuid.UUID) ([]db.ListListsForOwnerRow, error) {
	f.listsOwner = ownerID
	return f.lists, f.err
}

func (f *fakeQueries) GetListForOwner(_ context.Context, arg db.GetListForOwnerParams) (db.List, error) {
	f.getParams = arg
	if f.err != nil {
		return db.List{}, f.err
	}
	return db.List{ID: arg.ID, OwnerID: arg.OwnerID, Kind: db.ListKindCollection, Title: "Bedtime books", ShareSlug: "k3x9QaB2cD", CreatedAt: createdAt}, nil
}

func do(t *testing.T, method, url, body string) (int, string) {
	t.Helper()
	req, err := http.NewRequest(method, url, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = res.Body.Close() })
	b, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	return res.StatusCode, strings.TrimSpace(string(b))
}

func TestCreateList(t *testing.T) {
	queries := &fakeQueries{}
	srv := newTestServerWith(t, queries)

	status, body := do(t, http.MethodPost, srv.URL+"/api/v1/lists", `{"kind":"gift","title":"  Baby's wishlist  "}`)

	if status != http.StatusCreated {
		t.Fatalf("status = %d, want %d (body %s)", status, http.StatusCreated, body)
	}
	if queries.created.OwnerID != testUser.ID {
		t.Errorf("owner = %s, want %s", queries.created.OwnerID, testUser.ID)
	}
	if queries.created.Title != "Baby's wishlist" {
		t.Errorf("title = %q, want it trimmed", queries.created.Title)
	}
	if len(queries.created.ShareSlug) != 10 {
		t.Errorf("share slug = %q, want 10 characters", queries.created.ShareSlug)
	}

	var got listResponse
	if err := json.Unmarshal([]byte(body), &got); err != nil {
		t.Fatal(err)
	}
	if got.ID != listID || got.Kind != db.ListKindGift || got.ShareSlug != queries.created.ShareSlug {
		t.Errorf("response = %+v", got)
	}
}

func TestCreateListRejectsBadInput(t *testing.T) {
	tests := []struct {
		name    string
		body    string
		wantErr string
	}{
		{"unknown kind", `{"kind":"shoes","title":"Sneakers"}`, "kind must be gift or collection"},
		{"missing kind", `{"title":"Bedtime books"}`, "kind must be gift or collection"},
		{"blank title", `{"kind":"collection","title":"   "}`, "title is required"},
		{"title too long", `{"kind":"collection","title":"` + strings.Repeat("a", 101) + `"}`, "title must be 100 characters or fewer"},
		{"unknown field", `{"kind":"collection","title":"Bedtime books","budget":50}`, "invalid request body"},
		{"not json", `kind=collection`, "invalid request body"},
		{"trailing data", `{"kind":"collection","title":"Bedtime books"}{"kind":"gift"}`, "invalid request body"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			queries := &fakeQueries{}
			srv := newTestServerWith(t, queries)

			status, body := do(t, http.MethodPost, srv.URL+"/api/v1/lists", tt.body)

			if status != http.StatusBadRequest {
				t.Fatalf("status = %d, want %d", status, http.StatusBadRequest)
			}
			if want := `{"error":"` + tt.wantErr + `"}`; body != want {
				t.Errorf("body = %s, want %s", body, want)
			}
			if queries.created != (db.CreateListParams{}) {
				t.Error("CreateList was called for invalid input")
			}
		})
	}
}

func TestCreateListRejectsHugeBody(t *testing.T) {
	queries := &fakeQueries{}
	srv := newTestServerWith(t, queries)

	status, body := do(t, http.MethodPost, srv.URL+"/api/v1/lists", `{"kind":"collection","title":"`+strings.Repeat("a", maxBodyBytes)+`"}`)

	if status != http.StatusRequestEntityTooLarge || body != `{"error":"request body is too large"}` {
		t.Errorf("got %d %s, want 413 request body is too large", status, body)
	}
}

func TestCreateListRetriesTakenSlug(t *testing.T) {
	taken := &pgconn.PgError{Code: uniqueViolation, ConstraintName: "lists_share_slug_key"}
	tests := []struct {
		name       string
		errs       []error
		wantStatus int
		wantCalls  int
	}{
		{"one clash, then free", []error{taken}, http.StatusCreated, 2},
		{"clashes every time", []error{taken, taken, taken}, http.StatusInternalServerError, slugAttempts},
		{"other unique violation", []error{&pgconn.PgError{Code: uniqueViolation, ConstraintName: "lists_pkey"}}, http.StatusInternalServerError, 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			queries := &fakeQueries{createErrs: tt.errs}
			srv := newTestServerWith(t, queries)

			status, _ := do(t, http.MethodPost, srv.URL+"/api/v1/lists", `{"kind":"collection","title":"Bedtime books"}`)

			if status != tt.wantStatus {
				t.Errorf("status = %d, want %d", status, tt.wantStatus)
			}
			if len(queries.slugs) != tt.wantCalls {
				t.Fatalf("CreateList called %d times, want %d", len(queries.slugs), tt.wantCalls)
			}
			if len(queries.slugs) > 1 && queries.slugs[0] == queries.slugs[1] {
				t.Error("retry reused the taken slug")
			}
		})
	}
}

func TestCreateListAllowsMaxLengthTitle(t *testing.T) {
	srv := newTestServerWith(t, &fakeQueries{})
	title := strings.Repeat("é", 100)

	status, body := do(t, http.MethodPost, srv.URL+"/api/v1/lists", `{"kind":"collection","title":"`+title+`"}`)

	if status != http.StatusCreated {
		t.Fatalf("status = %d, want %d (body %s)", status, http.StatusCreated, body)
	}
}

func TestListLists(t *testing.T) {
	queries := &fakeQueries{lists: []db.ListListsForOwnerRow{
		{List: db.List{ID: listID, Kind: db.ListKindCollection, Title: "Bedtime books", ShareSlug: "k3x9QaB2cD", CreatedAt: createdAt}, ItemCount: 12},
	}}
	srv := newTestServerWith(t, queries)

	status, body := do(t, http.MethodGet, srv.URL+"/api/v1/lists", "")

	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d", status, http.StatusOK)
	}
	if queries.listsOwner != testUser.ID {
		t.Errorf("owner = %s, want %s", queries.listsOwner, testUser.ID)
	}
	want := `[{"id":"0b9a3f6e-2c1d-4e5f-8a7b-9c0d1e2f3a4b","kind":"collection","title":"Bedtime books","shareSlug":"k3x9QaB2cD","createdAt":"2026-11-28T09:30:00Z","itemCount":12}]`
	if body != want {
		t.Errorf("body = %s, want %s", body, want)
	}
}

func TestListListsEmpty(t *testing.T) {
	srv := newTestServerWith(t, &fakeQueries{})

	status, body := do(t, http.MethodGet, srv.URL+"/api/v1/lists", "")

	if status != http.StatusOK || body != "[]" {
		t.Errorf("got %d %s, want 200 []", status, body)
	}
}

func TestGetList(t *testing.T) {
	queries := &fakeQueries{}
	srv := newTestServerWith(t, queries)

	status, body := do(t, http.MethodGet, srv.URL+"/api/v1/lists/"+listID.String(), "")

	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d", status, http.StatusOK)
	}
	if queries.getParams != (db.GetListForOwnerParams{ID: listID, OwnerID: testUser.ID}) {
		t.Errorf("params = %+v, want the list ID and the signed-in owner", queries.getParams)
	}
	want := `{"id":"0b9a3f6e-2c1d-4e5f-8a7b-9c0d1e2f3a4b","kind":"collection","title":"Bedtime books","shareSlug":"k3x9QaB2cD","createdAt":"2026-11-28T09:30:00Z"}`
	if body != want {
		t.Errorf("body = %s, want %s", body, want)
	}
}

func TestGetListNotFound(t *testing.T) {
	tests := []struct {
		name string
		id   string
		err  error
	}{
		{"someone else's or missing", listID.String(), pgx.ErrNoRows},
		{"not a uuid", "bedtime-books", nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := newTestServerWith(t, &fakeQueries{err: tt.err})

			status, body := do(t, http.MethodGet, srv.URL+"/api/v1/lists/"+tt.id, "")

			if status != http.StatusNotFound || body != `{"error":"list not found"}` {
				t.Errorf("got %d %s, want 404 list not found", status, body)
			}
		})
	}
}

func TestDatabaseErrorIsHidden(t *testing.T) {
	srv := newTestServerWith(t, &fakeQueries{err: errors.New("connection refused")})

	status, body := do(t, http.MethodGet, srv.URL+"/api/v1/lists", "")

	if status != http.StatusInternalServerError || body != `{"error":"internal server error"}` {
		t.Errorf("got %d %s, want 500 internal server error", status, body)
	}
}
