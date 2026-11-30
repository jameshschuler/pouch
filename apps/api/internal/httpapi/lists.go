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
	Title     string      `json:"title"`
	Type      db.ListType `json:"type"`
	ShareSlug string      `json:"shareSlug"`
	CreatedAt time.Time   `json:"createdAt"`
}

type listSummaryResponse struct {
	listResponse
	ItemCount int64 `json:"itemCount"`
}

type listDetailResponse struct {
	listResponse
	EditToken string `json:"editToken"`
}

func newListResponse(list db.List) listResponse {
	return listResponse{ID: list.ID, Title: list.Title, Type: list.Type, ShareSlug: list.ShareSlug, CreatedAt: list.CreatedAt}
}

func newListDetailResponse(list db.List) listDetailResponse {
	return listDetailResponse{listResponse: newListResponse(list), EditToken: list.EditToken}
}

func (s *Server) listLists(w http.ResponseWriter, r *http.Request) error {
	rows, err := s.lists.ListListsForMember(r.Context(), auth.FromContext(r.Context()).ID)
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
		Title string      `json:"title"`
		Type  db.ListType `json:"type"`
	}
	if err := decodeJSON(w, r, &body); err != nil {
		return err
	}
	title := strings.TrimSpace(body.Title)
	if title == "" {
		return badRequest("title is required")
	}
	if utf8.RuneCountInString(title) > maxTitleLength {
		return badRequest("title must be 100 characters or fewer")
	}
	if !body.Type.Valid() {
		return badRequest("type must be books or anything")
	}

	params := db.CreateListParams{UserID: auth.FromContext(r.Context()).ID, Title: title, Type: body.Type}
	list, err := s.createListWithUniqueLinks(r.Context(), params)
	if err != nil {
		return fmt.Errorf("create list: %w", err)
	}
	httpjson.Write(w, http.StatusCreated, newListDetailResponse(list))
	return nil
}

const linkAttempts = 3

func (s *Server) createListWithUniqueLinks(ctx context.Context, params db.CreateListParams) (db.List, error) {
	var err error
	for range linkAttempts {
		params.ShareSlug = sharelink.NewSlug()
		params.EditToken = sharelink.NewEditToken()
		var row db.CreateListRow
		row, err = s.lists.CreateList(ctx, params)
		if !isUniqueViolation(err, "lists_share_slug_key") && !isUniqueViolation(err, "lists_edit_token_key") {
			return db.List(row), err
		}
	}
	return db.List{}, err
}

func (s *Server) getList(w http.ResponseWriter, r *http.Request) error {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		return notFound("list not found")
	}
	list, err := s.lists.GetListForMember(r.Context(), db.GetListForMemberParams{ID: id, UserID: auth.FromContext(r.Context()).ID})
	if errors.Is(err, pgx.ErrNoRows) {
		return notFound("list not found")
	}
	if err != nil {
		return fmt.Errorf("get list: %w", err)
	}
	httpjson.Write(w, http.StatusOK, newListDetailResponse(list))
	return nil
}
