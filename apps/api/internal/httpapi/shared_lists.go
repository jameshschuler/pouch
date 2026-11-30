package httpapi

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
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
		res.Items = append(res.Items, newItemResponse(item, uuid.Nil))
	}
	httpjson.Write(w, http.StatusOK, res)
	return nil
}

func (s *Server) setBought(w http.ResponseWriter, r *http.Request) error {
	itemID, err := uuid.Parse(chi.URLParam(r, "itemID"))
	if err != nil {
		return notFound("item not found")
	}
	params := db.SetItemBoughtParams{ID: itemID, ShareSlug: chi.URLParam(r, "slug"), Bought: r.Method == http.MethodPut}
	item, err := s.lists.SetItemBought(r.Context(), params)
	if errors.Is(err, pgx.ErrNoRows) {
		return notFound("item not found")
	}
	if err != nil {
		return fmt.Errorf("set item bought: %w", err)
	}
	httpjson.Write(w, http.StatusOK, newItemResponse(item, uuid.Nil))
	return nil
}
