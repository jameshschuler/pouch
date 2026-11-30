package httpapi

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jameshschuler/pouch/apps/api/internal/db"
	"github.com/jameshschuler/pouch/apps/api/internal/httpjson"
)

type sharedListResponse struct {
	Title string         `json:"title"`
	Type  db.ListType    `json:"type"`
	Items []itemResponse `json:"items"`
}

func (s *Server) getSharedList(w http.ResponseWriter, r *http.Request) error {
	list, err := s.lists.GetSharedList(r.Context(), chi.URLParam(r, "slug"))
	if errors.Is(err, pgx.ErrNoRows) {
		return notFound("list not found")
	}
	if err != nil {
		return fmt.Errorf("get shared list: %w", err)
	}
	items, err := s.lists.ListItemsForList(r.Context(), list.ID)
	if err != nil {
		return fmt.Errorf("list shared items: %w", err)
	}

	res := sharedListResponse{Title: list.Title, Type: list.Type, Items: make([]itemResponse, 0, len(items))}
	for _, item := range items {
		res.Items = append(res.Items, newItemResponse(item))
	}
	httpjson.Write(w, http.StatusOK, res)
	return nil
}
