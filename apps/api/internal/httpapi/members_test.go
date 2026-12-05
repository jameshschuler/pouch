package httpapi

import (
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jameshschuler/pouch/apps/api/internal/db"
)

var (
	memberID = uuid.MustParse("7e6d5c4b-3a29-4f18-b7c6-d5e4f3a2b1c0")
	formerID = uuid.MustParse("8f7e6d5c-4b3a-4291-a8b7-c6d5e4f3a2b1")
)

func TestGetMeWithName(t *testing.T) {
	srv := newTestServerWith(t, &fakeQueries{name: "Sam"})

	status, body := do(t, http.MethodGet, srv.URL+"/api/v1/me", "")

	if status != http.StatusOK || body != `{"id":"6f1c2a4e-8d3b-4c5a-9e7f-1a2b3c4d5e6f","anonymous":true,"displayName":"Sam"}` {
		t.Errorf("got %d %s, want the saved name", status, body)
	}
}

func TestSetName(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		wantStatus int
		wantSaved  string
	}{
		{"saves the name", `{"displayName":"Sam"}`, http.StatusOK, "Sam"},
		{"tidies spaces", `{"displayName":"  Sam   Rivera \n"}`, http.StatusOK, "Sam Rivera"},
		{"50 characters", `{"displayName":"` + strings.Repeat("é", 50) + `"}`, http.StatusOK, strings.Repeat("é", 50)},
		{"blank", `{"displayName":"   "}`, http.StatusBadRequest, ""},
		{"too long", `{"displayName":"` + strings.Repeat("a", 51) + `"}`, http.StatusBadRequest, ""},
		{"not json", `Sam`, http.StatusBadRequest, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			queries := &fakeQueries{}
			srv := newTestServerWith(t, queries)

			status, body := do(t, http.MethodPut, srv.URL+"/api/v1/me/name", tt.body)

			if status != tt.wantStatus {
				t.Fatalf("status = %d, want %d (body %s)", status, tt.wantStatus, body)
			}
			if tt.wantSaved == "" {
				if queries.savedName != nil {
					t.Errorf("saved %+v, want nothing saved", queries.savedName)
				}
				return
			}
			if queries.savedName == nil || *queries.savedName != (db.SetDisplayNameParams{UserID: testUser.ID, DisplayName: tt.wantSaved}) {
				t.Errorf("saved %+v, want %q for the signed-in user", queries.savedName, tt.wantSaved)
			}
		})
	}
}

func TestGetListShowsMembersAndWhoAddedItems(t *testing.T) {
	sam := "Sam"
	queries := &fakeQueries{
		members: []db.ListMembersForListRow{
			{UserID: testUser.ID, Role: db.MemberRoleOwner},
			{UserID: memberID, Role: db.MemberRoleEditor},
		},
		names: []db.ListNamesForListRow{{UserID: memberID, DisplayName: sam}, {UserID: formerID, DisplayName: "Alex"}},
		items: []db.Item{{ID: itemID, Source: db.ItemSourceManual, Title: "Play silks", Authors: []string{}, AddedBy: &memberID, CreatedAt: createdAt}},
	}
	srv := newTestServerWith(t, queries)

	status, body := do(t, http.MethodGet, srv.URL+"/api/v1/lists/"+shareSlug, "")

	if status != http.StatusOK {
		t.Fatalf("status = %d, want 200", status)
	}
	wantMembers := `"members":[{"userId":"` + testUser.ID.String() + `","name":null,"role":"owner","you":true},{"userId":"` + memberID.String() + `","name":"Sam","role":"editor","you":false}]`
	if !strings.Contains(body, wantMembers) {
		t.Errorf("body = %s, want it to contain %s", body, wantMembers)
	}
	wantNames := `"names":{"` + memberID.String() + `":"Sam","` + formerID.String() + `":"Alex"}`
	if !strings.Contains(body, wantNames) {
		t.Errorf("body = %s, want it to contain %s", body, wantNames)
	}
	if want := `"addedBy":"` + memberID.String() + `","addedByYou":false`; !strings.Contains(body, want) {
		t.Errorf("body = %s, want it to contain %s", body, want)
	}
}

func TestSharedListHidesWhoAddedItems(t *testing.T) {
	queries := &fakeQueries{items: []db.Item{{ID: itemID, Source: db.ItemSourceManual, Title: "Play silks", Authors: []string{}, AddedBy: &memberID, CreatedAt: createdAt}}}
	srv := newTestServerWith(t, queries)

	status, body := do(t, http.MethodGet, srv.URL+"/api/v1/shared-lists/"+shareSlug, "")

	if status != http.StatusOK || !strings.Contains(body, `"addedBy":null`) || strings.Contains(body, memberID.String()) {
		t.Errorf("got %d %s, want no member IDs for givers", status, body)
	}
}

func TestRemoveMember(t *testing.T) {
	queries := &fakeQueries{}
	srv := newTestServerWith(t, queries)

	status, body := do(t, http.MethodDelete, srv.URL+"/api/v1/lists/"+shareSlug+"/members/"+memberID.String(), "")

	if status != http.StatusNoContent {
		t.Fatalf("got %d %s, want 204", status, body)
	}
	want := db.RemoveMemberForOwnerParams{MemberID: memberID, UserID: testUser.ID, ShareSlug: shareSlug}
	if queries.removed == nil || *queries.removed != want {
		t.Errorf("params = %+v, want %+v", queries.removed, want)
	}
}

func TestRemoveMemberRefuses(t *testing.T) {
	tests := []struct {
		name       string
		queries    *fakeQueries
		slug       string
		member     string
		wantStatus int
		wantBody   string
	}{
		{"collaborator", &fakeQueries{role: db.MemberRoleEditor}, shareSlug, memberID.String(), http.StatusForbidden, `{"error":"only owners can remove members"}`},
		{"yourself", &fakeQueries{}, shareSlug, testUser.ID.String(), http.StatusBadRequest, `{"error":"you can't remove yourself"}`},
		{"bad member ID", &fakeQueries{}, shareSlug, "nope", http.StatusNotFound, `{"error":"member not found"}`},
		{"not a member", &fakeQueries{removeErr: pgx.ErrNoRows}, shareSlug, memberID.String(), http.StatusNotFound, `{"error":"member not found"}`},
		{"list not found", &fakeQueries{}, missingSlug, memberID.String(), http.StatusNotFound, `{"error":"list not found"}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := newTestServerWith(t, tt.queries)

			status, body := do(t, http.MethodDelete, srv.URL+"/api/v1/lists/"+tt.slug+"/members/"+tt.member, "")

			if status != tt.wantStatus || body != tt.wantBody {
				t.Errorf("got %d %s, want %d %s", status, body, tt.wantStatus, tt.wantBody)
			}
		})
	}
}
