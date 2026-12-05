package httpapi

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jameshschuler/pouch/apps/api/internal/auth"
	"github.com/jameshschuler/pouch/apps/api/internal/db"
	"github.com/jameshschuler/pouch/apps/api/internal/httpjson"
)

const maxDisplayNameLength = 50

type meResponse struct {
	ID          string  `json:"id"`
	Anonymous   bool    `json:"anonymous"`
	DisplayName *string `json:"displayName"`
}

func newMeResponse(user auth.User, displayName *string) meResponse {
	return meResponse{ID: user.ID.String(), Anonymous: user.Anonymous, DisplayName: displayName}
}

func (s *Server) getMe(w http.ResponseWriter, r *http.Request) error {
	user := auth.FromContext(r.Context())
	name, err := s.lists.GetDisplayName(r.Context(), user.ID)
	if errors.Is(err, pgx.ErrNoRows) {
		httpjson.Write(w, http.StatusOK, newMeResponse(user, nil))
		return nil
	}
	if err != nil {
		return fmt.Errorf("get display name: %w", err)
	}
	httpjson.Write(w, http.StatusOK, newMeResponse(user, &name))
	return nil
}

func (s *Server) setName(w http.ResponseWriter, r *http.Request) error {
	var body struct {
		DisplayName string `json:"displayName"`
	}
	if err := decodeJSON(w, r, &body); err != nil {
		return err
	}
	name := strings.Join(strings.Fields(body.DisplayName), " ")
	if name == "" {
		return badRequest("name is required")
	}
	if utf8.RuneCountInString(name) > maxDisplayNameLength {
		return badRequest("name must be 50 characters or fewer")
	}
	user := auth.FromContext(r.Context())
	saved, err := s.lists.SetDisplayName(r.Context(), db.SetDisplayNameParams{UserID: user.ID, DisplayName: name})
	if err != nil {
		return fmt.Errorf("set display name: %w", err)
	}
	httpjson.Write(w, http.StatusOK, newMeResponse(user, &saved))
	return nil
}

// mergeUser moves an anonymous session's lists into the signed-in account. Holding the anonymous
// session's live token is the proof that the caller controls it.
func (s *Server) mergeUser(w http.ResponseWriter, r *http.Request) error {
	var body struct {
		AnonymousToken string `json:"anonymousToken"`
	}
	if err := decodeJSON(w, r, &body); err != nil {
		return err
	}
	if body.AnonymousToken == "" {
		return badRequest("anonymousToken is required")
	}
	user := auth.FromContext(r.Context())
	if user.Anonymous {
		return forbidden("log in before moving lists")
	}

	from, err := s.auth.Verify(r.Context(), body.AnonymousToken)
	if errors.Is(err, auth.ErrInvalidToken) {
		return badRequest("anonymous session is not valid")
	}
	if err != nil {
		return fmt.Errorf("verify anonymous session: %w", err)
	}
	if !from.Anonymous {
		return badRequest("session is not anonymous")
	}

	if err := s.lists.MergeUser(r.Context(), from.ID, user.ID); err != nil {
		return fmt.Errorf("merge user: %w", err)
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

// deleteAccount deletes the Supabase user first, so a failure there leaves everything in place.
// Deleting the user removes their memberships and name and clears "added by" on their items, which
// leaves the lists only they owned without an owner. Those are deleted last.
func (s *Server) deleteAccount(w http.ResponseWriter, r *http.Request) error {
	user := auth.FromContext(r.Context())
	owned, err := s.lists.ListListsOwnedOnlyBy(r.Context(), user.ID)
	if err != nil {
		return fmt.Errorf("list owned lists: %w", err)
	}
	if err := s.auth.DeleteUser(r.Context(), user.ID); err != nil {
		return fmt.Errorf("delete user: %w", err)
	}
	if err := s.lists.DeleteListsWithoutOwner(r.Context(), owned); err != nil {
		return fmt.Errorf("delete owned lists: %w", err)
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}
