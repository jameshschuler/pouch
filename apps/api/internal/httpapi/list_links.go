package httpapi

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jameshschuler/pouch/apps/api/internal/auth"
	"github.com/jameshschuler/pouch/apps/api/internal/db"
	"github.com/jameshschuler/pouch/apps/api/internal/httpjson"
)

type openLinkResponse struct {
	ShareSlug string `json:"shareSlug"`
}

func (s *Server) openLink(role db.MemberRole, notFoundMessage string) handlerFunc {
	return func(w http.ResponseWriter, r *http.Request) error {
		var body struct {
			Token string `json:"token"`
		}
		if err := decodeJSON(w, r, &body); err != nil {
			return err
		}
		if body.Token == "" {
			return badRequest("token is required")
		}

		params := db.JoinListByTokenParams{Role: role, Token: body.Token, UserID: auth.FromContext(r.Context()).ID}
		slug, err := s.lists.JoinListByToken(r.Context(), params)
		if errors.Is(err, pgx.ErrNoRows) {
			return notFound(notFoundMessage)
		}
		if err != nil {
			return fmt.Errorf("open %s link: %w", role, err)
		}
		httpjson.Write(w, http.StatusOK, openLinkResponse{ShareSlug: slug})
		return nil
	}
}
