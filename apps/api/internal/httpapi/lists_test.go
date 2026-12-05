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
	listID       = uuid.MustParse("0b9a3f6e-2c1d-4e5f-8a7b-9c0d1e2f3a4b")
	createdAt    = time.Date(2026, 11, 28, 9, 30, 0, 0, time.UTC)
	updatedAt    = time.Date(2026, 11, 30, 14, 5, 0, 0, time.UTC)
	editToken    = "Ab3x9QkZ"
	collabTok    = "Cd4y0RlA"
	targetSlug   = "t4rg3tL1st"
	missingSlug  = "m1ss1ngL1s"
	targetListID = uuid.MustParse("1c2d3e4f-5a6b-4c7d-8e9f-0a1b2c3d4e5f")
	shareSlug    = "k3x9QaB2cD"
	itemID       = uuid.MustParse("5d2c8e1a-7b3f-4a6d-9e0c-1f2a3b4c5d6e")
)

type fakeQueries struct {
	created    db.CreateListParams
	createErrs []error
	slugs      []string
	tokens     []string
	lists      []db.ListListsForMemberRow
	previews   []db.ListPreviewItemsForMemberRow
	previewArg db.ListPreviewItemsForMemberParams
	listsUser  uuid.UUID
	getParams  db.GetListForMemberParams
	sharedSlug string
	joinParams db.JoinListByTokenParams
	role       db.MemberRole
	listType   db.ListType
	items      []db.Item
	itemsList  uuid.UUID
	newItem    *db.CreateItemParams
	createErr  error
	deleteItem db.DeleteItemForMemberParams
	updateItem *db.UpdateItemForMemberParams
	updateErr  error
	pending    []uuid.UUID
	pinArgs    *db.SetItemPinnedForMemberParams
	wakes      int
	deleteList db.DeleteListForOwnerParams
	renameList db.RenameListForOwnerParams
	merged     [2]uuid.UUID
	boughtArgs *db.SetItemBoughtParams
	targetType db.ListType
	copyArgs   *db.CopyItemsParams
	imported   []db.CreateItemParams
	importList db.CreateListParams
	name       string
	savedName  *db.SetDisplayNameParams
	members    []db.ListMembersForListRow
	removed    *db.RemoveMemberForOwnerParams
	removeErr  error
	resetArgs  []db.ResetListLinksForOwnerParams
	resetErrs  []error
	ownedBy    uuid.UUID
	owned      []uuid.UUID
	ownedErr   error
	unowned    []uuid.UUID
	unownedErr error
	names      []db.ListNamesForListRow
	err        error
}

func (f *fakeQueries) CreateList(_ context.Context, arg db.CreateListParams) (db.CreateListRow, error) {
	f.created = arg
	f.slugs = append(f.slugs, arg.ShareSlug)
	f.tokens = append(f.tokens, arg.EditToken)
	if len(f.createErrs) > 0 {
		err := f.createErrs[0]
		f.createErrs = f.createErrs[1:]
		return db.CreateListRow{}, err
	}
	if f.err != nil {
		return db.CreateListRow{}, f.err
	}
	return db.CreateListRow{ID: listID, Title: arg.Title, Type: arg.Type, ShareSlug: arg.ShareSlug, CreatedAt: createdAt, UpdatedAt: updatedAt, EditToken: arg.EditToken, CollaboratorToken: arg.CollaboratorToken}, nil
}

func (f *fakeQueries) ListPreviewItemsForMember(_ context.Context, arg db.ListPreviewItemsForMemberParams) ([]db.ListPreviewItemsForMemberRow, error) {
	f.previewArg = arg
	return f.previews, nil
}

func (f *fakeQueries) ListListsForMember(_ context.Context, userID uuid.UUID) ([]db.ListListsForMemberRow, error) {
	f.listsUser = userID
	return f.lists, f.err
}

func (f *fakeQueries) GetListForMember(_ context.Context, arg db.GetListForMemberParams) (db.GetListForMemberRow, error) {
	f.getParams = arg
	if f.err != nil {
		return db.GetListForMemberRow{}, f.err
	}
	if arg.ShareSlug == missingSlug {
		return db.GetListForMemberRow{}, pgx.ErrNoRows
	}
	role := f.role
	if role == "" {
		role = db.MemberRoleOwner
	}
	listType := f.listType
	if listType == "" {
		listType = db.ListTypeBooks
	}
	id := listID
	if arg.ShareSlug == targetSlug {
		id, listType = targetListID, f.targetType
		if listType == "" {
			listType = db.ListTypeBooks
		}
	}
	list := db.List{ID: id, Title: "Bedtime books", Type: listType, ShareSlug: arg.ShareSlug, CreatedAt: createdAt, UpdatedAt: updatedAt, EditToken: editToken, CollaboratorToken: collabTok}
	return db.GetListForMemberRow{List: list, Role: role}, nil
}

func (f *fakeQueries) GetSharedList(_ context.Context, slug string) (db.List, error) {
	f.sharedSlug = slug
	if f.err != nil {
		return db.List{}, f.err
	}
	return db.List{ID: listID, Title: "Bedtime books", Type: db.ListTypeBooks, ShareSlug: slug, CreatedAt: createdAt, UpdatedAt: updatedAt, EditToken: editToken}, nil
}

func (f *fakeQueries) RenameListForOwner(_ context.Context, arg db.RenameListForOwnerParams) (db.List, error) {
	f.renameList = arg
	return db.List{ID: listID, Title: arg.Title, Type: db.ListTypeBooks, ShareSlug: arg.ShareSlug, CreatedAt: createdAt, UpdatedAt: updatedAt, EditToken: editToken}, f.err
}

func (f *fakeQueries) MergeUser(_ context.Context, from, to uuid.UUID) error {
	f.merged = [2]uuid.UUID{from, to}
	return f.err
}

func (f *fakeQueries) DeleteListForOwner(_ context.Context, arg db.DeleteListForOwnerParams) (uuid.UUID, error) {
	f.deleteList = arg
	return listID, f.err
}

func (f *fakeQueries) ListItemsForList(_ context.Context, listID uuid.UUID) ([]db.Item, error) {
	f.itemsList = listID
	return f.items, f.err
}

func (f *fakeQueries) AddItem(_ context.Context, arg db.CreateItemParams) (db.Item, error) {
	f.newItem = &arg
	if f.createErr != nil {
		return db.Item{}, f.createErr
	}
	return db.Item{ID: itemID, ListID: arg.ListID, AddedBy: arg.AddedBy, Source: arg.Source, ExternalID: arg.ExternalID, Title: arg.Title, Authors: arg.Authors, PublishedYear: arg.PublishedYear, ISBN: arg.ISBN, ImageURL: arg.ImageURL, URL: arg.URL, Notes: arg.Notes, CreatedAt: createdAt}, nil
}

func (f *fakeQueries) SetItemBought(_ context.Context, arg db.SetItemBoughtParams) (db.Item, error) {
	f.boughtArgs = &arg
	if f.err != nil {
		return db.Item{}, f.err
	}
	item := db.Item{ID: arg.ID, Source: db.ItemSourceManual, Title: "Wooden stacking rings", Authors: []string{}, CreatedAt: createdAt}
	if arg.Bought {
		item.BoughtAt = &createdAt
	}
	return item, nil
}

func (f *fakeQueries) CopyItems(_ context.Context, arg db.CopyItemsParams) ([]uuid.UUID, error) {
	f.copyArgs = &arg
	return arg.ItemIds[:len(arg.ItemIds)-1], f.err
}

func (f *fakeQueries) ImportList(_ context.Context, list db.CreateListParams, items []db.CreateItemParams) (db.CreateListRow, error) {
	f.importList = list
	f.imported = items
	if f.err != nil {
		return db.CreateListRow{}, f.err
	}
	return db.CreateListRow{ID: listID, Title: list.Title, Type: list.Type, ShareSlug: list.ShareSlug, CreatedAt: createdAt, UpdatedAt: updatedAt, EditToken: list.EditToken, CollaboratorToken: list.CollaboratorToken}, nil
}

func (f *fakeQueries) DeleteItemForMember(_ context.Context, arg db.DeleteItemForMemberParams) (uuid.UUID, error) {
	f.deleteItem = arg
	return arg.ID, f.err
}

func (f *fakeQueries) EditItem(_ context.Context, arg db.UpdateItemForMemberParams) (db.Item, error) {
	f.updateItem = &arg
	if f.updateErr != nil {
		return db.Item{}, f.updateErr
	}
	return db.Item{ID: arg.ID, Source: db.ItemSourceManual, Title: arg.Title, Authors: arg.Authors, PublishedYear: arg.PublishedYear, ISBN: arg.ISBN, URL: arg.URL, Notes: arg.Notes, AddedBy: &arg.UserID, CreatedAt: createdAt}, nil
}

func (f *fakeQueries) SetItemPinnedForMember(_ context.Context, arg db.SetItemPinnedForMemberParams) (db.Item, error) {
	f.pinArgs = &arg
	if f.updateErr != nil {
		return db.Item{}, f.updateErr
	}
	item := db.Item{ID: arg.ID, Source: db.ItemSourceManual, Title: "Wooden stacking rings", Authors: []string{}, CreatedAt: createdAt}
	if arg.Pinned {
		item.PinnedAt = &createdAt
	}
	return item, nil
}

func (f *fakeQueries) ListPendingPreviews(_ context.Context, _ uuid.UUID) ([]uuid.UUID, error) {
	return f.pending, nil
}

func (f *fakeQueries) GetDisplayName(context.Context, uuid.UUID) (string, error) {
	if f.name == "" {
		return "", pgx.ErrNoRows
	}
	return f.name, f.err
}

func (f *fakeQueries) SetDisplayName(_ context.Context, arg db.SetDisplayNameParams) (string, error) {
	f.savedName = &arg
	return arg.DisplayName, f.err
}

func (f *fakeQueries) ListMembersForList(context.Context, uuid.UUID) ([]db.ListMembersForListRow, error) {
	return f.members, nil
}

func (f *fakeQueries) RemoveMemberForOwner(_ context.Context, arg db.RemoveMemberForOwnerParams) (uuid.UUID, error) {
	f.removed = &arg
	return arg.MemberID, f.removeErr
}

func (f *fakeQueries) ResetListLinksForOwner(_ context.Context, arg db.ResetListLinksForOwnerParams) (db.List, error) {
	f.resetArgs = append(f.resetArgs, arg)
	if len(f.resetErrs) > 0 {
		err := f.resetErrs[0]
		f.resetErrs = f.resetErrs[1:]
		if err != nil {
			return db.List{}, err
		}
	}
	list := db.List{ShareSlug: arg.ShareSlug, EditToken: editToken, CollaboratorToken: collabTok}
	if arg.NewShareSlug != nil {
		list.ShareSlug = *arg.NewShareSlug
	}
	if arg.NewEditToken != nil {
		list.EditToken = *arg.NewEditToken
	}
	if arg.NewCollaboratorToken != nil {
		list.CollaboratorToken = *arg.NewCollaboratorToken
	}
	return list, nil
}

func (f *fakeQueries) ListListsOwnedOnlyBy(_ context.Context, userID uuid.UUID) ([]uuid.UUID, error) {
	f.ownedBy = userID
	return f.owned, f.ownedErr
}

func (f *fakeQueries) DeleteListsWithoutOwner(_ context.Context, listIDs []uuid.UUID) error {
	f.unowned = listIDs
	return f.unownedErr
}

func (f *fakeQueries) ListNamesForList(context.Context, uuid.UUID) ([]db.ListNamesForListRow, error) {
	return f.names, nil
}

func (f *fakeQueries) wake() {
	f.wakes++
}

func (f *fakeQueries) JoinListByToken(_ context.Context, arg db.JoinListByTokenParams) (string, error) {
	f.joinParams = arg
	if f.err != nil {
		return "", f.err
	}
	return shareSlug, nil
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

	status, body := do(t, http.MethodPost, srv.URL+"/api/v1/lists", `{"title":"  Baby's wishlist  ","type":"anything"}`)

	if status != http.StatusCreated {
		t.Fatalf("status = %d, want %d (body %s)", status, http.StatusCreated, body)
	}
	if queries.created.UserID != testUser.ID {
		t.Errorf("owner = %s, want %s", queries.created.UserID, testUser.ID)
	}
	if queries.created.Type != db.ListTypeAnything {
		t.Errorf("type = %q, want anything", queries.created.Type)
	}
	if queries.created.Title != "Baby's wishlist" {
		t.Errorf("title = %q, want it trimmed", queries.created.Title)
	}
	if len(queries.created.ShareSlug) != 10 {
		t.Errorf("share slug = %q, want 10 characters", queries.created.ShareSlug)
	}
	if len(queries.created.CollaboratorToken) != 8 || queries.created.CollaboratorToken == queries.created.EditToken {
		t.Errorf("collaborator token = %q, want 8 characters different from the edit token", queries.created.CollaboratorToken)
	}
	if len(queries.created.EditToken) != 8 {
		t.Errorf("edit token = %q, want 8 characters", queries.created.EditToken)
	}

	var got listDetailResponse
	if err := json.Unmarshal([]byte(body), &got); err != nil {
		t.Fatal(err)
	}
	if got.ID != listID || got.ShareSlug != queries.created.ShareSlug || got.Role != db.MemberRoleOwner || got.EditToken == nil || *got.EditToken != queries.created.EditToken {
		t.Errorf("response = %+v", got)
	}
}

func TestCreateListRejectsBadInput(t *testing.T) {
	tests := []struct {
		name    string
		body    string
		wantErr string
	}{
		{"missing title", `{"type":"books"}`, "title is required"},
		{"blank title", `{"title":"   ","type":"books"}`, "title is required"},
		{"missing type", `{"title":"Bedtime books"}`, "type must be books or anything"},
		{"unknown type", `{"title":"Bedtime books","type":"collection"}`, "type must be books or anything"},
		{"title too long", `{"title":"` + strings.Repeat("a", 101) + `","type":"books"}`, "title must be 100 characters or fewer"},
		{"unknown field", `{"title":"Bedtime books","type":"books","kind":"gift"}`, "invalid request body"},
		{"not json", `title=Bedtime+books`, "invalid request body"},
		{"trailing data", `{"title":"Bedtime books"}{"title":"Again"}`, "invalid request body"},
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

	status, body := do(t, http.MethodPost, srv.URL+"/api/v1/lists", `{"title":"`+strings.Repeat("a", maxBodyBytes)+`"}`)

	if status != http.StatusRequestEntityTooLarge || body != `{"error":"request body is too large"}` {
		t.Errorf("got %d %s, want 413 request body is too large", status, body)
	}
}

func TestCreateListRetriesTakenLinks(t *testing.T) {
	taken := &pgconn.PgError{Code: uniqueViolation, ConstraintName: "lists_share_slug_key"}
	tokenTaken := &pgconn.PgError{Code: uniqueViolation, ConstraintName: "lists_edit_token_key"}
	tests := []struct {
		name       string
		errs       []error
		wantStatus int
		wantCalls  int
	}{
		{"one slug clash, then free", []error{taken}, http.StatusCreated, 2},
		{"one edit token clash, then free", []error{tokenTaken}, http.StatusCreated, 2},
		{"clashes every time", []error{taken, tokenTaken, taken}, http.StatusInternalServerError, linkAttempts},
		{"other unique violation", []error{&pgconn.PgError{Code: uniqueViolation, ConstraintName: "lists_pkey"}}, http.StatusInternalServerError, 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			queries := &fakeQueries{createErrs: tt.errs}
			srv := newTestServerWith(t, queries)

			status, _ := do(t, http.MethodPost, srv.URL+"/api/v1/lists", `{"title":"Bedtime books","type":"books"}`)

			if status != tt.wantStatus {
				t.Errorf("status = %d, want %d", status, tt.wantStatus)
			}
			if len(queries.slugs) != tt.wantCalls {
				t.Fatalf("CreateList called %d times, want %d", len(queries.slugs), tt.wantCalls)
			}
			if len(queries.slugs) > 1 && (queries.slugs[0] == queries.slugs[1] || queries.tokens[0] == queries.tokens[1]) {
				t.Error("retry reused a taken slug or edit token")
			}
		})
	}
}

func TestCreateListAllowsMaxLengthTitle(t *testing.T) {
	srv := newTestServerWith(t, &fakeQueries{})
	title := strings.Repeat("é", 100)

	status, body := do(t, http.MethodPost, srv.URL+"/api/v1/lists", `{"title":"`+title+`","type":"books"}`)

	if status != http.StatusCreated {
		t.Fatalf("status = %d, want %d (body %s)", status, http.StatusCreated, body)
	}
}

func TestListLists(t *testing.T) {
	cover := "https://covers.openlibrary.org/b/id/35556-M.jpg"
	otherList := uuid.MustParse("2b3c4d5e-6f7a-4b8c-9d0e-1f2a3b4c5d6e")
	queries := &fakeQueries{
		lists: []db.ListListsForMemberRow{
			{List: db.List{ID: listID, Title: "Bedtime books", Type: db.ListTypeBooks, ShareSlug: "k3x9QaB2cD", CreatedAt: createdAt, UpdatedAt: updatedAt, EditToken: editToken}, ItemCount: 12},
			{List: db.List{ID: otherList, Title: "Empty", Type: db.ListTypeAnything, ShareSlug: "m4y0RbC3dE", CreatedAt: createdAt, UpdatedAt: createdAt}},
		},
		previews: []db.ListPreviewItemsForMemberRow{
			{ListID: listID, ID: itemID, Title: "Goodnight Moon", ImageURL: &cover},
			{ListID: listID, ID: otherList, Title: "Hand-made book"},
		},
	}
	srv := newTestServerWith(t, queries)

	status, body := do(t, http.MethodGet, srv.URL+"/api/v1/lists", "")

	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d", status, http.StatusOK)
	}
	if queries.listsUser != testUser.ID {
		t.Errorf("user = %s, want %s", queries.listsUser, testUser.ID)
	}
	if queries.previewArg != (db.ListPreviewItemsForMemberParams{UserID: testUser.ID, PerList: previewItemsPerList}) {
		t.Errorf("preview params = %+v", queries.previewArg)
	}
	want := `[{"id":"0b9a3f6e-2c1d-4e5f-8a7b-9c0d1e2f3a4b","title":"Bedtime books","type":"books","shareSlug":"k3x9QaB2cD","createdAt":"2026-11-28T09:30:00Z","updatedAt":"2026-11-30T14:05:00Z","itemCount":12,"preview":[{"id":"5d2c8e1a-7b3f-4a6d-9e0c-1f2a3b4c5d6e","title":"Goodnight Moon","imageUrl":"https://covers.openlibrary.org/b/id/35556-M.jpg"},{"id":"2b3c4d5e-6f7a-4b8c-9d0e-1f2a3b4c5d6e","title":"Hand-made book","imageUrl":null}]},` +
		`{"id":"2b3c4d5e-6f7a-4b8c-9d0e-1f2a3b4c5d6e","title":"Empty","type":"anything","shareSlug":"m4y0RbC3dE","createdAt":"2026-11-28T09:30:00Z","updatedAt":"2026-11-28T09:30:00Z","itemCount":0,"preview":[]}]`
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

	status, body := do(t, http.MethodGet, srv.URL+"/api/v1/lists/"+shareSlug, "")

	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d", status, http.StatusOK)
	}
	if queries.getParams != (db.GetListForMemberParams{ShareSlug: shareSlug, UserID: testUser.ID}) {
		t.Errorf("params = %+v, want the list ID and the signed-in user", queries.getParams)
	}
	want := `{"id":"0b9a3f6e-2c1d-4e5f-8a7b-9c0d1e2f3a4b","title":"Bedtime books","type":"books","shareSlug":"k3x9QaB2cD","createdAt":"2026-11-28T09:30:00Z","updatedAt":"2026-11-30T14:05:00Z","role":"owner","editToken":"` + editToken + `","collaboratorToken":"` + collabTok + `","members":[],"names":{},"items":[]}`
	if body != want {
		t.Errorf("body = %s, want %s", body, want)
	}
}

func TestGetListNotFound(t *testing.T) {
	srv := newTestServerWith(t, &fakeQueries{err: pgx.ErrNoRows})

	status, body := do(t, http.MethodGet, srv.URL+"/api/v1/lists/"+shareSlug, "")

	if status != http.StatusNotFound || body != `{"error":"list not found"}` {
		t.Errorf("got %d %s, want 404 list not found", status, body)
	}
}

func TestDatabaseErrorIsHidden(t *testing.T) {
	srv := newTestServerWith(t, &fakeQueries{err: errors.New("connection refused")})

	status, body := do(t, http.MethodGet, srv.URL+"/api/v1/lists", "")

	if status != http.StatusInternalServerError || body != `{"error":"internal server error"}` {
		t.Errorf("got %d %s, want 500 internal server error", status, body)
	}
}

func TestRenameList(t *testing.T) {
	queries := &fakeQueries{}
	srv := newTestServerWith(t, queries)

	status, body := do(t, http.MethodPatch, srv.URL+"/api/v1/lists/"+shareSlug, `{"title":"  Theo's first birthday  "}`)

	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (body %s)", status, http.StatusOK, body)
	}
	want := db.RenameListForOwnerParams{Title: "Theo's first birthday", ShareSlug: shareSlug, UserID: testUser.ID}
	if queries.renameList != want {
		t.Errorf("params = %+v, want %+v", queries.renameList, want)
	}
	var got listResponse
	if err := json.Unmarshal([]byte(body), &got); err != nil {
		t.Fatal(err)
	}
	if got.Title != "Theo's first birthday" {
		t.Errorf("title = %q, want the new title", got.Title)
	}
}

func TestRenameListRejectsBadTitle(t *testing.T) {
	tests := []struct {
		name    string
		body    string
		wantErr string
	}{
		{"missing title", `{}`, "title is required"},
		{"blank title", `{"title":"   "}`, "title is required"},
		{"title too long", `{"title":"` + strings.Repeat("a", 101) + `"}`, "title must be 100 characters or fewer"},
		{"unknown field", `{"title":"Bedtime books","type":"anything"}`, "invalid request body"},
		{"not json", `title=Bedtime+books`, "invalid request body"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			queries := &fakeQueries{}
			srv := newTestServerWith(t, queries)

			status, body := do(t, http.MethodPatch, srv.URL+"/api/v1/lists/"+shareSlug, tt.body)

			if status != http.StatusBadRequest {
				t.Fatalf("status = %d, want %d", status, http.StatusBadRequest)
			}
			if want := `{"error":"` + tt.wantErr + `"}`; body != want {
				t.Errorf("body = %s, want %s", body, want)
			}
			if queries.renameList != (db.RenameListForOwnerParams{}) {
				t.Error("RenameListForOwner was called for bad input")
			}
		})
	}
}

func TestRenameListNotFound(t *testing.T) {
	srv := newTestServerWith(t, &fakeQueries{err: pgx.ErrNoRows})

	status, body := do(t, http.MethodPatch, srv.URL+"/api/v1/lists/"+shareSlug, `{"title":"Bedtime books"}`)

	if status != http.StatusNotFound || body != `{"error":"list not found"}` {
		t.Errorf("got %d %s, want 404 list not found", status, body)
	}
}
