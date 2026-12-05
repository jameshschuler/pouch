package httpapi

import (
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jameshschuler/pouch/apps/api/internal/db"
)

func itemsURL(base string) string {
	return base + "/api/v1/lists/" + shareSlug + "/items"
}

func TestGetListIncludesItems(t *testing.T) {
	workID := "OL151798W"
	cover := "https://covers.openlibrary.org/b/id/35556-M.jpg"
	year := int32(1947)
	queries := &fakeQueries{items: []db.Item{{
		ID: itemID, Source: db.ItemSourceOpenLibrary, ExternalID: &workID, Title: "Goodnight Moon",
		Authors: []string{"Margaret Wise Brown"}, PublishedYear: &year, ImageURL: &cover, CreatedAt: createdAt,
	}}}
	srv := newTestServerWith(t, queries)

	status, body := do(t, http.MethodGet, srv.URL+"/api/v1/lists/"+shareSlug, "")

	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d", status, http.StatusOK)
	}
	if queries.itemsList != listID {
		t.Errorf("items list = %s, want %s", queries.itemsList, listID)
	}
	want := `"items":[{"id":"5d2c8e1a-7b3f-4a6d-9e0c-1f2a3b4c5d6e","source":"openlibrary","workId":"OL151798W","title":"Goodnight Moon","authors":["Margaret Wise Brown"],"publishedYear":1947,"isbn":null,"imageUrl":"https://covers.openlibrary.org/b/id/35556-M.jpg","url":null,"store":null,"priceCents":null,"currency":null,"previewPending":false,"pinnedAt":null,"notes":null,"boughtAt":null,"addedBy":null,"addedByYou":false,"createdAt":"2026-11-28T09:30:00Z"}]`
	if !strings.Contains(body, want) {
		t.Errorf("body = %s, want it to contain %s", body, want)
	}
}

func TestCreateBook(t *testing.T) {
	queries := &fakeQueries{}
	srv := newTestServerWith(t, queries)

	status, body := do(t, http.MethodPost, itemsURL(srv.URL), `{"title":" Goodnight Moon ","workId":"OL151798W","authors":["Margaret Wise Brown"," "],"publishedYear":1947,"coverId":35556,"notes":"Board book please"}`)

	if status != http.StatusCreated {
		t.Fatalf("status = %d, want %d (body %s)", status, http.StatusCreated, body)
	}
	got := queries.newItem
	if got.ListID != listID || got.Source != db.ItemSourceOpenLibrary || got.Title != "Goodnight Moon" {
		t.Errorf("params = %+v", got)
	}
	if *got.ExternalID != "OL151798W" || *got.PublishedYear != 1947 || *got.Notes != "Board book please" {
		t.Errorf("params = %+v", got)
	}
	if len(got.Authors) != 1 || got.Authors[0] != "Margaret Wise Brown" {
		t.Errorf("authors = %q, want blanks dropped", got.Authors)
	}
	if *got.ImageURL != "https://covers.openlibrary.org/b/id/35556-M.jpg" {
		t.Errorf("image = %s", *got.ImageURL)
	}
}

func TestCreateManualItem(t *testing.T) {
	queries := &fakeQueries{listType: db.ListTypeAnything}
	srv := newTestServerWith(t, queries)

	status, body := do(t, http.MethodPost, itemsURL(srv.URL), `{"title":"Wooden stacking rings","url":" https://example.com/rings ","notes":""}`)

	if status != http.StatusCreated {
		t.Fatalf("status = %d, want %d (body %s)", status, http.StatusCreated, body)
	}
	got := queries.newItem
	if got.Source != db.ItemSourceManual || got.ExternalID != nil || got.ImageURL != nil || got.Notes != nil {
		t.Errorf("params = %+v", got)
	}
	if got.URL == nil || *got.URL != "https://example.com/rings" {
		t.Errorf("url = %v, want it trimmed", got.URL)
	}
	if !strings.Contains(body, `"store":"example"`) || !strings.Contains(body, `"previewPending":true`) {
		t.Errorf("body = %s, want the store and a pending preview", body)
	}
	if queries.wakes != 1 {
		t.Errorf("woke the preview worker %d times, want 1", queries.wakes)
	}
}

func TestItemPrices(t *testing.T) {
	tests := []struct {
		name      string
		listType  db.ListType
		body      string
		wantErr   string
		wantCents int64
	}{
		{"price with a currency", db.ListTypeAnything, `{"title":"Rings","priceCents":4500,"currency":"USD"}`, "", 4500},
		{"free", db.ListTypeAnything, `{"title":"Rings","priceCents":0,"currency":"USD"}`, "", 0},
		{"negative", db.ListTypeAnything, `{"title":"Rings","priceCents":-1,"currency":"USD"}`, "price must be between 0 and 1,000,000", 0},
		{"too big", db.ListTypeAnything, `{"title":"Rings","priceCents":100000001,"currency":"USD"}`, "price must be between 0 and 1,000,000", 0},
		{"no currency", db.ListTypeAnything, `{"title":"Rings","priceCents":4500}`, "currency must be a 3-letter code like USD", 0},
		{"lowercase currency", db.ListTypeAnything, `{"title":"Rings","priceCents":4500,"currency":"usd"}`, "currency must be a 3-letter code like USD", 0},
		{"book", db.ListTypeBooks, `{"title":"Goodnight Moon","priceCents":899,"currency":"USD"}`, "books can't have a price", 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			queries := &fakeQueries{listType: tt.listType}
			srv := newTestServerWith(t, queries)

			for _, method := range []string{http.MethodPost, http.MethodPatch} {
				path := itemsURL(srv.URL)
				if method == http.MethodPatch {
					path += "/" + itemID.String()
				}
				status, body := do(t, method, path, tt.body)

				if tt.wantErr != "" {
					if status != http.StatusBadRequest || body != `{"error":"`+tt.wantErr+`"}` {
						t.Errorf("%s: got %d %s, want %s", method, status, body, tt.wantErr)
					}
					continue
				}
				if status >= 300 {
					t.Fatalf("%s: status = %d (body %s)", method, status, body)
				}
			}
			if tt.wantErr == "" && (queries.newItem.PriceCents == nil || *queries.newItem.PriceCents != tt.wantCents || *queries.updateItem.PriceCents != tt.wantCents) {
				t.Errorf("saved %+v / %+v, want %d cents", queries.newItem.PriceCents, queries.updateItem.PriceCents, tt.wantCents)
			}
		})
	}
}

func TestCreateManualItemRemembersANameFromTheLink(t *testing.T) {
	tests := []struct {
		name string
		body string
		want bool
	}{
		{"name from the link", `{"title":"Wooden stacking rings","url":"https://example.com/wooden-stacking-rings","titleFromLink":true}`, true},
		{"typed name", `{"title":"Rings for Theo","url":"https://example.com/wooden-stacking-rings"}`, false},
		{"no link", `{"title":"Rings","titleFromLink":true}`, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			queries := &fakeQueries{listType: db.ListTypeAnything}
			srv := newTestServerWith(t, queries)

			status, body := do(t, http.MethodPost, itemsURL(srv.URL), tt.body)

			if status != http.StatusCreated {
				t.Fatalf("status = %d (body %s)", status, body)
			}
			if queries.newItem.TitleFromLink != tt.want {
				t.Errorf("titleFromLink = %v, want %v", queries.newItem.TitleFromLink, tt.want)
			}
		})
	}
}

func TestGetListShowsPricesStoresAndPendingPreviews(t *testing.T) {
	link, site, price, currency := "https://kinderplanetcompany.com/products/bib", "Kinder Planet Company", int64(1800), "USD"
	queries := &fakeQueries{
		items:   []db.Item{{ID: itemID, Source: db.ItemSourceManual, Title: "Cat print bib", Authors: []string{}, URL: &link, SiteName: &site, PriceCents: &price, Currency: &currency, CreatedAt: createdAt}},
		pending: []uuid.UUID{itemID},
	}
	srv := newTestServerWith(t, queries)

	_, body := do(t, http.MethodGet, srv.URL+"/api/v1/lists/"+shareSlug, "")

	want := `"store":"Kinder Planet Company","priceCents":1800,"currency":"USD","previewPending":true`
	if !strings.Contains(body, want) {
		t.Errorf("body = %s, want it to contain %s", body, want)
	}
}

func TestCreateBookTrimsOpenLibraryDetails(t *testing.T) {
	queries := &fakeQueries{}
	srv := newTestServerWith(t, queries)
	longName := strings.Repeat("a", 300)
	body := `{"title":"` + strings.Repeat("t", 600) + `","workId":"OL1W","authors":["` + longName + `",` + strings.Repeat(`"B",`, 25) + `"C"]}`

	status, res := do(t, http.MethodPost, itemsURL(srv.URL), body)

	if status != http.StatusCreated {
		t.Fatalf("status = %d, want %d (body %s)", status, http.StatusCreated, res)
	}
	got := queries.newItem
	if n := len([]rune(got.Title)); n != maxItemTitleLength {
		t.Errorf("title has %d runes, want %d", n, maxItemTitleLength)
	}
	if len(got.Authors) != maxAuthors {
		t.Errorf("kept %d authors, want %d", len(got.Authors), maxAuthors)
	}
	if n := len([]rune(got.Authors[0])); n != maxAuthorLength {
		t.Errorf("first author has %d runes, want %d", n, maxAuthorLength)
	}
}

func TestCreateManualItemCleansLink(t *testing.T) {
	tests := []struct {
		name string
		url  string
		want string
	}{
		{"uppercase scheme", "HTTPS://Example.com/Rings", "https://Example.com/Rings"},
		{"port", "http://localhost:8080/toys", "http://localhost:8080/toys"},
		{"amazon tracking", "https://www.amazon.com/Rings/dp/B08KY2WFGP/ref=pd_sbs?pd_rd_w=4MURz&psc=1", "https://www.amazon.com/dp/B08KY2WFGP"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			queries := &fakeQueries{listType: db.ListTypeAnything}
			srv := newTestServerWith(t, queries)

			status, body := do(t, http.MethodPost, itemsURL(srv.URL), `{"title":"Rings","url":"`+tt.url+`"}`)

			if status != http.StatusCreated {
				t.Fatalf("status = %d, want %d (body %s)", status, http.StatusCreated, body)
			}
			if *queries.newItem.URL != tt.want {
				t.Errorf("url = %s, want %s", *queries.newItem.URL, tt.want)
			}
		})
	}
}

func TestCreateItemRejectsBadInput(t *testing.T) {
	tests := []struct {
		name     string
		listType db.ListType
		body     string
		wantErr  string
	}{
		{"missing title", db.ListTypeBooks, `{"workId":"OL1W"}`, "title is required"},
		{"title too long", db.ListTypeAnything, `{"title":"` + strings.Repeat("a", 501) + `"}`, "title must be 500 characters or fewer"},
		{"year too big", db.ListTypeBooks, `{"title":"Anthology","workId":"OL1W","publishedYear":20240}`, "publishedYear must have at most 4 digits"},
		{"manual with port out of range", db.ListTypeAnything, `{"title":"Rings","url":"http://example.com:99999/rings"}`, "link must be a web address starting with http:// or https://"},
		{"notes too long", db.ListTypeAnything, `{"title":"Rings","notes":"` + strings.Repeat("a", 1001) + `"}`, "notes must be 1000 characters or fewer"},
		{"book with edition id", db.ListTypeBooks, `{"title":"Goodnight Moon","workId":"OL7353617M"}`, "workId must be an Open Library work like OL151798W"},
		{"book with link", db.ListTypeBooks, `{"title":"Goodnight Moon","workId":"OL1W","url":"https://example.com"}`, "books can't have a link"},
		{"book with bad isbn", db.ListTypeBooks, `{"title":"Goodnight Moon","isbn":"9780064430174"}`, "isbn must be a valid ISBN-10 or ISBN-13"},
		{"hand-added book with cover", db.ListTypeBooks, `{"title":"Grandma's recipes","coverId":1}`, "only books from Open Library have a cover"},
		{"manual with isbn", db.ListTypeAnything, `{"title":"Rings","isbn":"9780064430173"}`, "only book lists take book details"},
		{"book with bad cover", db.ListTypeBooks, `{"title":"Goodnight Moon","workId":"OL1W","coverId":-1}`, "coverId must be positive"},
		{"manual with book details", db.ListTypeAnything, `{"title":"Rings","workId":"OL1W"}`, "only book lists take book details"},
		{"manual with non-web link", db.ListTypeAnything, `{"title":"Rings","url":"javascript:alert(1)"}`, "link must be a web address starting with http:// or https://"},
		{"manual with link missing host", db.ListTypeAnything, `{"title":"Rings","url":"https://"}`, "link must be a web address starting with http:// or https://"},
		{"manual with huge link", db.ListTypeAnything, `{"title":"Rings","url":"https://example.com/` + strings.Repeat("a", 2000) + `"}`, "link must be a web address starting with http:// or https://"},
		{"unknown field", db.ListTypeAnything, `{"title":"Rings","price":10}`, "invalid request body"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			queries := &fakeQueries{listType: tt.listType}
			srv := newTestServerWith(t, queries)

			status, body := do(t, http.MethodPost, itemsURL(srv.URL), tt.body)

			if status != http.StatusBadRequest || body != `{"error":"`+tt.wantErr+`"}` {
				t.Errorf("got %d %s, want 400 %s", status, body, tt.wantErr)
			}
			if queries.newItem != nil {
				t.Error("CreateItem was called for invalid input")
			}
		})
	}
}

func TestCreateItemErrors(t *testing.T) {
	tests := []struct {
		name       string
		queries    *fakeQueries
		wantStatus int
		wantBody   string
	}{
		{"book already on the list", &fakeQueries{createErr: &pgconn.PgError{Code: uniqueViolation, ConstraintName: "items_list_external_key"}}, http.StatusConflict, `{"error":"this book is already on the list"}`},
		{"someone else's list", &fakeQueries{err: pgx.ErrNoRows}, http.StatusNotFound, `{"error":"list not found"}`},
		{"database error", &fakeQueries{createErr: errors.New("connection refused")}, http.StatusInternalServerError, `{"error":"internal server error"}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := newTestServerWith(t, tt.queries)

			status, body := do(t, http.MethodPost, itemsURL(srv.URL), `{"title":"Goodnight Moon","workId":"OL151798W"}`)

			if status != tt.wantStatus || body != tt.wantBody {
				t.Errorf("got %d %s, want %d %s", status, body, tt.wantStatus, tt.wantBody)
			}
		})
	}
}

func TestUpdateItem(t *testing.T) {
	queries := &fakeQueries{listType: db.ListTypeAnything}
	srv := newTestServerWith(t, queries)

	status, body := do(t, http.MethodPatch, itemsURL(srv.URL)+"/"+itemID.String(), `{"title":" Gaming headset ","url":"https://www.amazon.com/Headset/dp/B08KY2WFGP/ref=x?psc=1","notes":" Black "}`)

	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (body %s)", status, http.StatusOK, body)
	}
	link, notes := "https://www.amazon.com/dp/B08KY2WFGP", "Black"
	want := db.UpdateItemForMemberParams{Title: "Gaming headset", Authors: []string{}, URL: &link, Notes: &notes, ID: itemID, ShareSlug: shareSlug, UserID: testUser.ID}
	got := queries.updateItem
	if got == nil || got.Title != want.Title || len(got.Authors) != 0 || *got.URL != *want.URL || *got.Notes != *want.Notes || got.ID != want.ID || got.ShareSlug != want.ShareSlug || got.UserID != want.UserID {
		t.Errorf("params = %+v, want %+v", got, want)
	}
	if !strings.Contains(body, `"store":"Amazon"`) || !strings.Contains(body, `"addedByYou":true`) {
		t.Errorf("body = %s, want the store and addedByYou", body)
	}
}

func TestUpdateHandAddedBook(t *testing.T) {
	queries := &fakeQueries{}
	srv := newTestServerWith(t, queries)

	status, body := do(t, http.MethodPatch, itemsURL(srv.URL)+"/"+itemID.String(), `{"title":"Goodnight Moon","authors":["Margaret Wise Brown"],"isbn":"978-0-06-443017-3"}`)

	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (body %s)", status, http.StatusOK, body)
	}
	got := queries.updateItem
	if got == nil || got.ISBN == nil || *got.ISBN != "9780064430173" || len(got.Authors) != 1 || got.URL != nil {
		t.Errorf("params = %+v, want the cleaned ISBN and author", got)
	}
}

func TestUpdateItemRejects(t *testing.T) {
	tests := []struct {
		name       string
		listType   db.ListType
		path       string
		body       string
		err        error
		wantStatus int
		wantBody   string
	}{
		{"open library book", db.ListTypeBooks, itemID.String(), `{"title":"Goodnight Moon","workId":"OL151798W"}`, nil, http.StatusBadRequest, `{"error":"only items added by hand can be edited"}`},
		{"blank title", db.ListTypeAnything, itemID.String(), `{"title":"  "}`, nil, http.StatusBadRequest, `{"error":"title is required"}`},
		{"bad link", db.ListTypeAnything, itemID.String(), `{"title":"Rings","url":"javascript:alert(1)"}`, nil, http.StatusBadRequest, `{"error":"link must be a web address starting with http:// or https://"}`},
		{"missing, someone else's or from Open Library", db.ListTypeAnything, itemID.String(), `{"title":"Rings"}`, pgx.ErrNoRows, http.StatusNotFound, `{"error":"item not found"}`},
		{"bad item id", db.ListTypeAnything, "not-an-id", `{"title":"Rings"}`, nil, http.StatusNotFound, `{"error":"item not found"}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			queries := &fakeQueries{listType: tt.listType, updateErr: tt.err}
			srv := newTestServerWith(t, queries)

			status, body := do(t, http.MethodPatch, itemsURL(srv.URL)+"/"+tt.path, tt.body)

			if status != tt.wantStatus || body != tt.wantBody {
				t.Errorf("got %d %s, want %d %s", status, body, tt.wantStatus, tt.wantBody)
			}
		})
	}
}

func TestSetPinned(t *testing.T) {
	tests := []struct {
		method     string
		wantPinned bool
		wantBody   string
	}{
		{http.MethodPut, true, `"pinnedAt":"2026-11-28T09:30:00Z"`},
		{http.MethodDelete, false, `"pinnedAt":null`},
	}

	for _, tt := range tests {
		t.Run(tt.method, func(t *testing.T) {
			queries := &fakeQueries{}
			srv := newTestServerWith(t, queries)

			status, body := do(t, tt.method, itemsURL(srv.URL)+"/"+itemID.String()+"/pin", "")

			if status != http.StatusOK || !strings.Contains(body, tt.wantBody) {
				t.Fatalf("got %d %s, want 200 with %s", status, body, tt.wantBody)
			}
			want := db.SetItemPinnedForMemberParams{Pinned: tt.wantPinned, ID: itemID, ShareSlug: shareSlug, UserID: testUser.ID}
			if *queries.pinArgs != want {
				t.Errorf("params = %+v, want %+v", *queries.pinArgs, want)
			}
		})
	}
}

func TestSetPinnedNotFound(t *testing.T) {
	tests := []struct {
		name string
		path string
		err  error
	}{
		{"missing or someone else's", itemID.String(), pgx.ErrNoRows},
		{"bad item id", "not-an-id", nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := newTestServerWith(t, &fakeQueries{updateErr: tt.err})

			status, body := do(t, http.MethodPut, itemsURL(srv.URL)+"/"+tt.path+"/pin", "")

			if status != http.StatusNotFound || body != `{"error":"item not found"}` {
				t.Errorf("got %d %s, want 404", status, body)
			}
		})
	}
}

func TestDeleteItem(t *testing.T) {
	queries := &fakeQueries{}
	srv := newTestServerWith(t, queries)

	status, _ := do(t, http.MethodDelete, itemsURL(srv.URL)+"/"+itemID.String(), "")

	if status != http.StatusNoContent {
		t.Fatalf("status = %d, want %d", status, http.StatusNoContent)
	}
	if queries.deleteItem != (db.DeleteItemForMemberParams{ID: itemID, ShareSlug: shareSlug, UserID: testUser.ID}) {
		t.Errorf("params = %+v, want the item, its list and the signed-in user", queries.deleteItem)
	}
}

func TestDeleteItemNotFound(t *testing.T) {
	tests := []struct {
		name string
		path string
		err  error
	}{
		{"missing or someone else's", "/" + itemID.String(), pgx.ErrNoRows},
		{"not a uuid", "/rings", nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := newTestServerWith(t, &fakeQueries{err: tt.err})

			status, body := do(t, http.MethodDelete, itemsURL(srv.URL)+tt.path, "")

			if status != http.StatusNotFound || body != `{"error":"item not found"}` {
				t.Errorf("got %d %s, want 404 item not found", status, body)
			}
		})
	}
}

func TestDeleteList(t *testing.T) {
	queries := &fakeQueries{}
	srv := newTestServerWith(t, queries)

	status, _ := do(t, http.MethodDelete, srv.URL+"/api/v1/lists/"+shareSlug, "")

	if status != http.StatusNoContent {
		t.Fatalf("status = %d, want %d", status, http.StatusNoContent)
	}
	if queries.deleteList != (db.DeleteListForOwnerParams{ShareSlug: shareSlug, UserID: testUser.ID}) {
		t.Errorf("params = %+v, want the list and the signed-in user", queries.deleteList)
	}
}

func TestDeleteListNotFound(t *testing.T) {
	srv := newTestServerWith(t, &fakeQueries{err: pgx.ErrNoRows})

	status, body := do(t, http.MethodDelete, srv.URL+"/api/v1/lists/"+shareSlug, "")

	if status != http.StatusNotFound || body != `{"error":"list not found"}` {
		t.Errorf("got %d %s, want 404 list not found", status, body)
	}
}

func TestCreateBookByHand(t *testing.T) {
	queries := &fakeQueries{}
	srv := newTestServerWith(t, queries)

	status, body := do(t, http.MethodPost, itemsURL(srv.URL), `{"title":"Grandma's lullabies","authors":["Ruth Ellis"],"isbn":"978-0-06-443017-3"}`)

	if status != http.StatusCreated {
		t.Fatalf("status = %d, want %d (body %s)", status, http.StatusCreated, body)
	}
	got := queries.newItem
	if got.Source != db.ItemSourceManual || got.ExternalID != nil || got.ImageURL != nil {
		t.Errorf("params = %+v, want a hand-added book with no Open Library details", got)
	}
	if len(got.Authors) != 1 || got.Authors[0] != "Ruth Ellis" {
		t.Errorf("authors = %q", got.Authors)
	}
	if got.ISBN == nil || *got.ISBN != "9780064430173" {
		t.Errorf("isbn = %v, want it without hyphens", got.ISBN)
	}
}

func TestCreateBookKeepsISBN(t *testing.T) {
	queries := &fakeQueries{}
	srv := newTestServerWith(t, queries)

	status, body := do(t, http.MethodPost, itemsURL(srv.URL), `{"title":"Goodnight Moon","workId":"OL151798W","isbn":"9780064430173"}`)

	if status != http.StatusCreated {
		t.Fatalf("status = %d, want %d (body %s)", status, http.StatusCreated, body)
	}
	if queries.newItem.Source != db.ItemSourceOpenLibrary || queries.newItem.ISBN == nil || *queries.newItem.ISBN != "9780064430173" {
		t.Errorf("params = %+v", queries.newItem)
	}
	if !strings.Contains(body, `"isbn":"9780064430173"`) {
		t.Errorf("body = %s, want the isbn", body)
	}
}
