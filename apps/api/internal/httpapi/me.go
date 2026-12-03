package httpapi

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/jameshschuler/pouch/apps/api/internal/auth"
	"github.com/jameshschuler/pouch/apps/api/internal/httpjson"
)

type meResponse struct {
	ID        string `json:"id"`
	Anonymous bool   `json:"anonymous"`
}

func getMe(w http.ResponseWriter, r *http.Request) {
	user := auth.FromContext(r.Context())
	httpjson.Write(w, http.StatusOK, meResponse{ID: user.ID.String(), Anonymous: user.Anonymous})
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
