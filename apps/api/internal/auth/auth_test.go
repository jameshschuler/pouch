package auth

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
)

const (
	testKey    = "sb_publishable_test"
	testSecret = "sb_secret_test"
	goodToken  = "good-token"
)

var (
	testUserID    = uuid.MustParse("6f1c2a4e-8d3b-4c5a-9e7f-1a2b3c4d5e6f")
	anonymousUser = map[string]any{"id": testUserID, "is_anonymous": true}
)

func fakeSupabase(t *testing.T, status int, user map[string]any) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/auth/v1/user" || r.Header.Get("apikey") != testKey {
			http.Error(w, "bad request to fake supabase", http.StatusTeapot)
			return
		}
		if status != http.StatusOK {
			w.WriteHeader(status)
			return
		}
		if r.Header.Get("Authorization") != "Bearer "+goodToken {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		_ = json.NewEncoder(w).Encode(user)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestMiddleware(t *testing.T) {
	tests := []struct {
		name           string
		supabaseStatus int
		supabaseUser   map[string]any
		authorization  string
		wantStatus     int
	}{
		{"valid token", http.StatusOK, anonymousUser, "Bearer " + goodToken, http.StatusOK},
		{"no header", http.StatusOK, anonymousUser, "", http.StatusUnauthorized},
		{"wrong scheme", http.StatusOK, anonymousUser, "Basic " + goodToken, http.StatusUnauthorized},
		{"empty token", http.StatusOK, anonymousUser, "Bearer ", http.StatusUnauthorized},
		{"rejected token", http.StatusOK, anonymousUser, "Bearer expired-token", http.StatusUnauthorized},
		{"supabase forbids", http.StatusForbidden, anonymousUser, "Bearer " + goodToken, http.StatusUnauthorized},
		{"supabase down", http.StatusServiceUnavailable, anonymousUser, "Bearer " + goodToken, http.StatusBadGateway},
		{"supabase user without id", http.StatusOK, map[string]any{}, "Bearer " + goodToken, http.StatusBadGateway},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			supabase := NewSupabase(fakeSupabase(t, tt.supabaseStatus, tt.supabaseUser).URL+"/", testKey, testSecret)

			var got User
			next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				got = FromContext(r.Context())
			})

			req := httptest.NewRequest(http.MethodGet, "/api/v1/me", nil)
			if tt.authorization != "" {
				req.Header.Set("Authorization", tt.authorization)
			}
			rec := httptest.NewRecorder()
			supabase.Middleware(next).ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			if tt.wantStatus != http.StatusOK {
				return
			}
			if want := (User{ID: testUserID, Anonymous: true}); got != want {
				t.Errorf("user = %+v, want %+v", got, want)
			}
		})
	}
}

func TestMiddlewareClientCanceled(t *testing.T) {
	supabase := NewSupabase(fakeSupabase(t, http.StatusOK, anonymousUser).URL, testKey, testSecret)
	next := http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Error("next handler called for a canceled request")
	})

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/me", nil).WithContext(ctx)
	req.Header.Set("Authorization", "Bearer "+goodToken)
	rec := httptest.NewRecorder()
	supabase.Middleware(next).ServeHTTP(rec, req)

	if rec.Body.Len() != 0 {
		t.Errorf("body = %q, want no response for a canceled request", rec.Body.String())
	}
}

func TestDeleteUser(t *testing.T) {
	tests := []struct {
		name           string
		supabaseStatus int
		wantErr        bool
	}{
		{"deleted", http.StatusOK, false},
		{"already gone", http.StatusNotFound, false},
		{"rejected key", http.StatusUnauthorized, true},
		{"supabase down", http.StatusServiceUnavailable, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var gotPath, gotMethod, gotKey string
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				gotPath, gotMethod, gotKey = r.URL.Path, r.Method, r.Header.Get("apikey")
				w.WriteHeader(tt.supabaseStatus)
			}))
			t.Cleanup(srv.Close)

			err := NewSupabase(srv.URL, testKey, testSecret).DeleteUser(context.Background(), testUserID)

			if (err != nil) != tt.wantErr {
				t.Errorf("err = %v, want error %v", err, tt.wantErr)
			}
			if gotMethod != http.MethodDelete || gotPath != "/auth/v1/admin/users/"+testUserID.String() || gotKey != testSecret {
				t.Errorf("request = %s %s with apikey %q, want DELETE of the user with the secret key", gotMethod, gotPath, gotKey)
			}
		})
	}
}
