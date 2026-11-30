package httpapi

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/jameshschuler/pouch/apps/api/internal/linkpreview"
)

type fakePreviewer struct {
	link    string
	preview linkpreview.Preview
	err     error
}

func (f *fakePreviewer) Preview(_ context.Context, link string) (linkpreview.Preview, error) {
	f.link = link
	return f.preview, f.err
}

func TestPreviewLink(t *testing.T) {
	previews := &fakePreviewer{preview: linkpreview.Preview{Title: "Wooden stacking rings", Description: "Seven rings", ImageURL: "https://cdn.example.com/rings.jpg"}}
	srv := newTestServerWithPreviews(t, &fakeQueries{}, previews)

	status, body := do(t, http.MethodPost, srv.URL+"/api/v1/link-previews", `{"url":" HTTPS://example.com/rings "}`)

	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d (body %s)", status, http.StatusOK, body)
	}
	if previews.link != "https://example.com/rings" {
		t.Errorf("fetched %q, want the cleaned link", previews.link)
	}
	if want := `{"title":"Wooden stacking rings","description":"Seven rings","imageUrl":"https://cdn.example.com/rings.jpg"}`; body != want {
		t.Errorf("body = %s, want %s", body, want)
	}
}

func TestPreviewLinkErrors(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		err        error
		wantStatus int
		wantBody   string
	}{
		{"not a web link", `{"url":"file:///etc/passwd"}`, nil, http.StatusBadRequest, `{"error":"url must be a web address starting with http:// or https://"}`},
		{"missing url", `{}`, nil, http.StatusBadRequest, `{"error":"url must be a web address starting with http:// or https://"}`},
		{"page can't be read", `{"url":"https://example.com"}`, errors.New("page returned 403"), http.StatusUnprocessableEntity, `{"error":"couldn't load a preview for that link"}`},
		{"private address", `{"url":"http://169.254.169.254/"}`, linkpreview.ErrBlockedAddress, http.StatusUnprocessableEntity, `{"error":"couldn't load a preview for that link"}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := newTestServerWithPreviews(t, &fakeQueries{}, &fakePreviewer{err: tt.err})

			status, body := do(t, http.MethodPost, srv.URL+"/api/v1/link-previews", tt.body)

			if status != tt.wantStatus || body != tt.wantBody {
				t.Errorf("got %d %s, want %d %s", status, body, tt.wantStatus, tt.wantBody)
			}
		})
	}
}
