package httpapi

import (
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jameshschuler/pouch/apps/api/internal/db"
)

func TestImportList(t *testing.T) {
	queries := &fakeQueries{}
	srv := newTestServerWith(t, queries)

	body := `{"title":" Bedtime books ","type":"books","items":[
		{"title":"Goodnight Moon","workId":"OL151798W","authors":["Margaret Wise Brown"],"isbn":"978-0-06-443017-3","coverId":35556},
		{"title":"Goodnight Moon again","workId":"OL151798W"},
		{"title":"Grandma's lullabies","authors":["Ruth Ellis"]}
	]}`
	status, res := do(t, http.MethodPost, srv.URL+"/api/v1/lists/import", body)

	if status != http.StatusCreated {
		t.Fatalf("status = %d, want %d (body %s)", status, http.StatusCreated, res)
	}
	if queries.importList.Title != "Bedtime books" || queries.importList.Type != db.ListTypeBooks || queries.importList.UserID != testUser.ID {
		t.Errorf("list = %+v", queries.importList)
	}
	if len(queries.importList.ShareSlug) != 10 || len(queries.importList.EditToken) != 8 {
		t.Errorf("list links = %+v, want generated share slug and tokens", queries.importList)
	}
	if len(queries.imported) != 2 {
		t.Fatalf("imported %d items, want 2 with the repeated work skipped", len(queries.imported))
	}
	book, byHand := queries.imported[0], queries.imported[1]
	if book.Source != db.ItemSourceOpenLibrary || *book.ISBN != "9780064430173" || book.ImageURL == nil {
		t.Errorf("book = %+v", book)
	}
	if byHand.Source != db.ItemSourceManual || byHand.Authors[0] != "Ruth Ellis" {
		t.Errorf("hand-added book = %+v", byHand)
	}
	for _, item := range queries.imported {
		if item.AddedBy == nil || *item.AddedBy != testUser.ID {
			t.Errorf("added by = %v, want the importer", item.AddedBy)
		}
	}
}

func TestImportListRejectsBadInput(t *testing.T) {
	tests := []struct {
		name    string
		body    string
		wantErr string
	}{
		{"missing title", `{"type":"books","items":[]}`, "title is required"},
		{"bad type", `{"title":"L","type":"collection","items":[]}`, "type must be books or anything"},
		{"row without a title", `{"title":"L","type":"anything","items":[{"title":"Rings"},{"title":" "}]}`, "item 2: title is required"},
		{"book row on anything list", `{"title":"L","type":"anything","items":[{"title":"Moon","workId":"OL1W"}]}`, `\"Moon\": only book lists take book details`},
		{"too many rows", `{"title":"L","type":"anything","items":[` + strings.Repeat(`{"title":"x"},`, 500) + `{"title":"x"}]}`, "a list can import at most 500 items"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			queries := &fakeQueries{}
			srv := newTestServerWith(t, queries)

			status, body := do(t, http.MethodPost, srv.URL+"/api/v1/lists/import", tt.body)

			if status != http.StatusBadRequest || body != `{"error":"`+tt.wantErr+`"}` {
				t.Errorf("got %d %s, want 400 %s", status, body, tt.wantErr)
			}
			if queries.imported != nil {
				t.Error("ImportList was called for invalid input")
			}
		})
	}
}

func copyURL(base string) string {
	return base + "/api/v1/lists/" + shareSlug + "/items/copy"
}

func TestCopyItems(t *testing.T) {
	queries := &fakeQueries{}
	srv := newTestServerWith(t, queries)
	other := uuid.MustParse("2b3c4d5e-6f7a-4b8c-9d0e-1f2a3b4c5d6e")

	status, body := do(t, http.MethodPost, copyURL(srv.URL), `{"itemIds":["`+itemID.String()+`","`+other.String()+`"],"toList":"`+targetSlug+`"}`)

	if status != http.StatusOK || body != `{"copied":1}` {
		t.Fatalf("got %d %s, want 200 with the copied count", status, body)
	}
	got := queries.copyArgs
	if got.SourceListID != listID || got.TargetListID != targetListID || *got.UserID != testUser.ID || len(got.ItemIds) != 2 {
		t.Errorf("params = %+v", got)
	}
}

func TestCopyItemsErrors(t *testing.T) {
	tests := []struct {
		name       string
		targetType db.ListType
		body       string
		wantStatus int
		wantErr    string
	}{
		{"no items", "", `{"itemIds":[],"toList":"` + targetSlug + `"}`, http.StatusBadRequest, "pick between 1 and 500 items to copy"},
		{"same list", "", `{"itemIds":["` + itemID.String() + `"],"toList":"` + shareSlug + `"}`, http.StatusBadRequest, "pick a different list"},
		{"not a member of the target", "", `{"itemIds":["` + itemID.String() + `"],"toList":"` + missingSlug + `"}`, http.StatusNotFound, "target list not found"},
		{"different list type", db.ListTypeAnything, `{"itemIds":["` + itemID.String() + `"],"toList":"` + targetSlug + `"}`, http.StatusBadRequest, "items can only be copied to a list of the same type"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			queries := &fakeQueries{targetType: tt.targetType}
			srv := newTestServerWith(t, queries)

			status, body := do(t, http.MethodPost, copyURL(srv.URL), tt.body)

			if status != tt.wantStatus || body != `{"error":"`+tt.wantErr+`"}` {
				t.Errorf("got %d %s, want %d %s", status, body, tt.wantStatus, tt.wantErr)
			}
			if queries.copyArgs != nil {
				t.Error("CopyItems was called")
			}
		})
	}
}
