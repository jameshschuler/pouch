package httpapi

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jameshschuler/pouch/apps/api/internal/auth"
	"github.com/jameshschuler/pouch/apps/api/internal/db"
	"github.com/jameshschuler/pouch/apps/api/internal/httpjson"
	"github.com/jameshschuler/pouch/apps/api/internal/sharelink"
)

const maxTitleLength = 100

type listResponse struct {
	ID        uuid.UUID   `json:"id"`
	Kind      db.ListKind `json:"kind"`
	Title     string      `json:"title"`
	ShareSlug string      `json:"shareSlug"`
	CreatedAt time.Time   `json:"createdAt"`
}

type listSummaryResponse struct {
	listResponse
	ItemCount int64 `json:"itemCount"`
}

func newListResponse(list db.List) listResponse {
	return listResponse{ID: list.ID, Kind: list.Kind, Title: list.Title, ShareSlug: list.ShareSlug, CreatedAt: list.CreatedAt}
}

func (s *Server) listLists(w http.ResponseWriter, r *http.Request) error {
	rows, err := s.lists.ListListsForOwner(r.Context(), auth.FromContext(r.Context()).ID)
	if err != nil {
		return fmt.Errorf("list lists: %w", err)
	}
	lists := make([]listSummaryResponse, 0, len(rows))
	for _, row := range rows {
		lists = append(lists, listSummaryResponse{listResponse: newListResponse(row.List), ItemCount: row.ItemCount})
	}
	httpjson.Write(w, http.StatusOK, lists)
	return nil
}

func (s *Server) createList(w http.ResponseWriter, r *http.Request) error {
	var body struct {
		Kind  db.ListKind `json:"kind"`
		Title string      `json:"title"`
	}
	if err := decodeJSON(w, r, &body); err != nil {
		return err
	}
	if body.Kind != db.ListKindGift && body.Kind != db.ListKindCollection {
		return badRequest("kind must be gift or collection")
	}
	title := strings.TrimSpace(body.Title)
	if title == "" {
		return badRequest("title is required")
	}
	if utf8.RuneCountInString(title) > maxTitleLength {
		return badRequest("title must be 100 characters or fewer")
	}

	params := db.CreateListParams{OwnerID: auth.FromContext(r.Context()).ID, Kind: body.Kind, Title: title}
	list, err := s.createListWithUniqueSlug(r.Context(), params)
	if err != nil {
		return fmt.Errorf("create list: %w", err)
	}
	httpjson.Write(w, http.StatusCreated, newListResponse(list))
	return nil
}

const slugAttempts = 3

func (s *Server) createListWithUniqueSlug(ctx context.Context, params db.CreateListParams) (db.List, error) {
	var err error
	for range slugAttempts {
		params.ShareSlug = sharelink.NewSlug()
		var list db.List
		list, err = s.lists.CreateList(ctx, params)
		if !isUniqueViolation(err, "lists_share_slug_key") {
			return list, err
		}
	}
	return db.List{}, err
}

func (s *Server) getList(w http.ResponseWriter, r *http.Request) error {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		return notFound("list not found")
	}
	list, err := s.lists.GetListForOwner(r.Context(), db.GetListForOwnerParams{ID: id, OwnerID: auth.FromContext(r.Context()).ID})
	if errors.Is(err, pgx.ErrNoRows) {
		return notFound("list not found")
	}
	if err != nil {
		return fmt.Errorf("get list: %w", err)
	}
	httpjson.Write(w, http.StatusOK, newListResponse(list))
	return nil
}
