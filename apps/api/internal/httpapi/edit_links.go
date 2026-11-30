package httpapi

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jameshschuler/pouch/apps/api/internal/auth"
	"github.com/jameshschuler/pouch/apps/api/internal/db"
	"github.com/jameshschuler/pouch/apps/api/internal/httpjson"
)

type openEditLinkResponse struct {
	ListID uuid.UUID `json:"listId"`
}

func (s *Server) openEditLink(w http.ResponseWriter, r *http.Request) error {
	var body struct {
		Token string `json:"token"`
	}
	if err := decodeJSON(w, r, &body); err != nil {
		return err
	}
	if body.Token == "" {
		return badRequest("token is required")
	}

	params := db.JoinListByEditTokenParams{EditToken: body.Token, UserID: auth.FromContext(r.Context()).ID}
	listID, err := s.lists.JoinListByEditToken(r.Context(), params)
	if errors.Is(err, pgx.ErrNoRows) {
		return notFound("edit link not found")
	}
	if err != nil {
		return fmt.Errorf("open edit link: %w", err)
	}
	httpjson.Write(w, http.StatusOK, openEditLinkResponse{ListID: listID})
	return nil
}
