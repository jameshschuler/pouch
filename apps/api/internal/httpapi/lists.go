package httpapi

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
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
	UpdatedAt time.Time   `json:"updatedAt"`
}

const previewItemsPerList = 4

type listSummaryResponse struct {
	listResponse
	ItemCount int64             `json:"itemCount"`
	Preview   []previewResponse `json:"preview"`
}

type previewResponse struct {
	ID       uuid.UUID `json:"id"`
	Title    string    `json:"title"`
	ImageURL *string   `json:"imageUrl"`
}

type listDetailResponse struct {
	listResponse
	Role              db.MemberRole  `json:"role"`
	EditToken         *string        `json:"editToken"`
	CollaboratorToken *string        `json:"collaboratorToken"`
	Items             []itemResponse `json:"items"`
}

func newListResponse(list db.List) listResponse {
	return listResponse{ID: list.ID, Title: list.Title, Type: list.Type, ShareSlug: list.ShareSlug, CreatedAt: list.CreatedAt, UpdatedAt: list.UpdatedAt}
}

func newListDetailResponse(member db.GetListForMemberRow, items []db.Item, pending []uuid.UUID, viewer uuid.UUID) listDetailResponse {
	res := listDetailResponse{listResponse: newListResponse(member.List), Role: member.Role, Items: make([]itemResponse, 0, len(items))}
	if member.Role == db.MemberRoleOwner {
		res.EditToken = &member.List.EditToken
		res.CollaboratorToken = &member.List.CollaboratorToken
	}
	for _, item := range items {
		itemRes := newItemResponse(item, viewer)
		itemRes.PreviewPending = slices.Contains(pending, item.ID)
		res.Items = append(res.Items, itemRes)
	}
	return res
}

func (s *Server) listLists(w http.ResponseWriter, r *http.Request) error {
	userID := auth.FromContext(r.Context()).ID
	rows, err := s.lists.ListListsForMember(r.Context(), userID)
	if err != nil {
		return fmt.Errorf("list lists: %w", err)
	}
	previewRows, err := s.lists.ListPreviewItemsForMember(r.Context(), db.ListPreviewItemsForMemberParams{UserID: userID, PerList: previewItemsPerList})
	if err != nil {
		return fmt.Errorf("list preview items: %w", err)
	}
	previews := map[uuid.UUID][]previewResponse{}
	for _, row := range previewRows {
		previews[row.ListID] = append(previews[row.ListID], previewResponse{ID: row.ID, Title: row.Title, ImageURL: row.ImageURL})
	}
	lists := make([]listSummaryResponse, 0, len(rows))
	for _, row := range rows {
		preview := previews[row.List.ID]
		if preview == nil {
			preview = []previewResponse{}
		}
		lists = append(lists, listSummaryResponse{listResponse: newListResponse(row.List), ItemCount: row.ItemCount, Preview: preview})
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
	title, err := validListInput(body.Title, body.Type)
	if err != nil {
		return err
	}

	userID := auth.FromContext(r.Context()).ID
	params := db.CreateListParams{UserID: userID, Title: title, Type: body.Type}
	list, err := createWithUniqueLinks(r.Context(), params, s.lists.CreateList)
	if err != nil {
		return fmt.Errorf("create list: %w", err)
	}
	owner := db.GetListForMemberRow{List: list, Role: db.MemberRoleOwner}
	httpjson.Write(w, http.StatusCreated, newListDetailResponse(owner, nil, nil, userID))
	return nil
}

func validListInput(rawTitle string, listType db.ListType) (string, error) {
	title, err := validTitle(rawTitle)
	if err != nil {
		return "", err
	}
	if !listType.Valid() {
		return "", badRequest("type must be books or anything")
	}
	return title, nil
}

func validTitle(rawTitle string) (string, error) {
	title := strings.TrimSpace(rawTitle)
	if title == "" {
		return "", badRequest("title is required")
	}
	if utf8.RuneCountInString(title) > maxTitleLength {
		return "", badRequest("title must be 100 characters or fewer")
	}
	return title, nil
}

const linkAttempts = 3

func createWithUniqueLinks(ctx context.Context, params db.CreateListParams, create func(context.Context, db.CreateListParams) (db.CreateListRow, error)) (db.List, error) {
	var err error
	for range linkAttempts {
		params.ShareSlug = sharelink.NewSlug()
		params.EditToken = sharelink.NewToken()
		params.CollaboratorToken = sharelink.NewToken()
		var row db.CreateListRow
		row, err = create(ctx, params)
		if !isUniqueViolation(err, "lists_share_slug_key") && !isUniqueViolation(err, "lists_edit_token_key") && !isUniqueViolation(err, "lists_collaborator_token_key") {
			return db.List(row), err
		}
	}
	return db.List{}, err
}

func (s *Server) getList(w http.ResponseWriter, r *http.Request) error {
	member, err := s.listForMember(r)
	if err != nil {
		return err
	}
	items, err := s.lists.ListItemsForList(r.Context(), member.List.ID)
	if err != nil {
		return fmt.Errorf("list items: %w", err)
	}
	pending, err := s.lists.ListPendingPreviews(r.Context(), member.List.ID)
	if err != nil {
		return fmt.Errorf("list pending previews: %w", err)
	}
	httpjson.Write(w, http.StatusOK, newListDetailResponse(member, items, pending, auth.FromContext(r.Context()).ID))
	return nil
}

func (s *Server) renameList(w http.ResponseWriter, r *http.Request) error {
	var body struct {
		Title string `json:"title"`
	}
	if err := decodeJSON(w, r, &body); err != nil {
		return err
	}
	title, err := validTitle(body.Title)
	if err != nil {
		return err
	}
	member, err := s.listForMember(r)
	if err != nil {
		return err
	}
	if member.Role != db.MemberRoleOwner {
		return forbidden("only owners can rename a list")
	}
	params := db.RenameListForOwnerParams{Title: title, ShareSlug: member.List.ShareSlug, UserID: auth.FromContext(r.Context()).ID}
	list, err := s.lists.RenameListForOwner(r.Context(), params)
	if errors.Is(err, pgx.ErrNoRows) {
		return notFound("list not found")
	}
	if err != nil {
		return fmt.Errorf("rename list: %w", err)
	}
	httpjson.Write(w, http.StatusOK, newListResponse(list))
	return nil
}

func (s *Server) deleteList(w http.ResponseWriter, r *http.Request) error {
	member, err := s.listForMember(r)
	if err != nil {
		return err
	}
	if member.Role != db.MemberRoleOwner {
		return forbidden("only owners can delete a list")
	}
	params := db.DeleteListForOwnerParams{ShareSlug: member.List.ShareSlug, UserID: auth.FromContext(r.Context()).ID}
	_, err = s.lists.DeleteListForOwner(r.Context(), params)
	if errors.Is(err, pgx.ErrNoRows) {
		return notFound("list not found")
	}
	if err != nil {
		return fmt.Errorf("delete list: %w", err)
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (s *Server) listForMember(r *http.Request) (db.GetListForMemberRow, error) {
	return s.memberOf(r, chi.URLParam(r, "slug"), "list not found")
}

func (s *Server) memberOf(r *http.Request, slug, notFoundMessage string) (db.GetListForMemberRow, error) {
	params := db.GetListForMemberParams{ShareSlug: slug, UserID: auth.FromContext(r.Context()).ID}
	member, err := s.lists.GetListForMember(r.Context(), params)
	if errors.Is(err, pgx.ErrNoRows) {
		return db.GetListForMemberRow{}, notFound(notFoundMessage)
	}
	if err != nil {
		return db.GetListForMemberRow{}, fmt.Errorf("get list: %w", err)
	}
	return member, nil
}
