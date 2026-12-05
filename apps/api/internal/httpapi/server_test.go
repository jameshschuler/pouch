package httpapi

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jameshschuler/pouch/apps/api/internal/auth"
)

const allowedOrigin = "http://localhost:3000"

type fakeAuthenticator struct {
	user      auth.User
	tokens    map[string]auth.User
	err       error
	deleted   *uuid.UUID
	deleteErr error
}

func (f fakeAuthenticator) DeleteUser(_ context.Context, id uuid.UUID) error {
	if f.deleted != nil {
		*f.deleted = id
	}
	return f.deleteErr
}

func (f fakeAuthenticator) Verify(_ context.Context, token string) (auth.User, error) {
	if f.err != nil {
		return auth.User{}, f.err
	}
	user, ok := f.tokens[token]
	if !ok {
		return auth.User{}, auth.ErrInvalidToken
	}
	return user, nil
}

func (f fakeAuthenticator) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r.WithContext(auth.WithUser(r.Context(), f.user)))
	})
}

var testUser = auth.User{ID: uuid.MustParse("6f1c2a4e-8d3b-4c5a-9e7f-1a2b3c4d5e6f"), Anonymous: true}

func newTestServer(t *testing.T) *httptest.Server {
	t.Helper()
	return newTestServerWith(t, &fakeQueries{})
}

func newTestServerWith(t *testing.T, queries *fakeQueries) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(NewHandler(queries, fakeAuthenticator{user: testUser}, queries.wake, []string{allowedOrigin}))
	t.Cleanup(srv.Close)
	return srv
}

func TestRoutes(t *testing.T) {
	tests := []struct {
		name       string
		method     string
		path       string
		wantStatus int
		wantBody   string
	}{
		{"health", http.MethodGet, "/health", http.StatusOK, `{"status":"ok"}`},
		{"health wrong method", http.MethodPost, "/health", http.StatusMethodNotAllowed, ""},
		{"unknown path", http.MethodGet, "/nope", http.StatusNotFound, ""},
		{"me", http.MethodGet, "/api/v1/me", http.StatusOK, `{"id":"6f1c2a4e-8d3b-4c5a-9e7f-1a2b3c4d5e6f","anonymous":true,"displayName":null}`},
	}

	srv := newTestServer(t)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req, err := http.NewRequest(tt.method, srv.URL+tt.path, nil)
			if err != nil {
				t.Fatal(err)
			}
			res, err := http.DefaultClient.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = res.Body.Close() })

			if res.StatusCode != tt.wantStatus {
				t.Fatalf("status = %d, want %d", res.StatusCode, tt.wantStatus)
			}
			if tt.wantBody == "" {
				return
			}
			body, err := io.ReadAll(res.Body)
			if err != nil {
				t.Fatal(err)
			}
			if got := strings.TrimSpace(string(body)); got != tt.wantBody {
				t.Fatalf("body = %s, want %s", got, tt.wantBody)
			}
		})
	}
}

func TestCORS(t *testing.T) {
	tests := []struct {
		name       string
		origin     string
		wantHeader string
	}{
		{"allowed origin", allowedOrigin, allowedOrigin},
		{"other origin", "https://evil.example", ""},
	}

	srv := newTestServer(t)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req, err := http.NewRequest(http.MethodOptions, srv.URL+"/api/v1/me", nil)
			if err != nil {
				t.Fatal(err)
			}
			req.Header.Set("Origin", tt.origin)
			req.Header.Set("Access-Control-Request-Method", http.MethodGet)
			req.Header.Set("Access-Control-Request-Headers", "Authorization")
			res, err := http.DefaultClient.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = res.Body.Close() })

			if got := res.Header.Get("Access-Control-Allow-Origin"); got != tt.wantHeader {
				t.Errorf("Access-Control-Allow-Origin = %q, want %q", got, tt.wantHeader)
			}
		})
	}
}
