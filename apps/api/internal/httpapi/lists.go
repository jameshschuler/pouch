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
	Role              db.MemberRole        `json:"role"`
	EditToken         *string              `json:"editToken"`
	CollaboratorToken *string              `json:"collaboratorToken"`
	Members           []memberResponse     `json:"members"`
	Names             map[uuid.UUID]string `json:"names"`
	Items             []itemResponse       `json:"items"`
}

type memberResponse struct {
	UserID uuid.UUID     `json:"userId"`
	Name   *string       `json:"name"`
	Role   db.MemberRole `json:"role"`
	You    bool          `json:"you"`
}

func newListResponse(list db.List) listResponse {
	return listResponse{ID: list.ID, Title: list.Title, Type: list.Type, ShareSlug: list.ShareSlug, CreatedAt: list.CreatedAt, UpdatedAt: list.UpdatedAt}
}

type listContents struct {
	members []db.ListMembersForListRow
	names   []db.ListNamesForListRow
	items   []db.Item
	pending []uuid.UUID
}

func newListDetailResponse(member db.GetListForMemberRow, contents listContents, viewer uuid.UUID) listDetailResponse {
	res := listDetailResponse{
		listResponse: newListResponse(member.List),
		Role:         member.Role,
		Members:      make([]memberResponse, 0, len(contents.members)),
		Names:        make(map[uuid.UUID]string, len(contents.names)),
		Items:        make([]itemResponse, 0, len(contents.items)),
	}
	if member.Role == db.MemberRoleOwner {
		res.EditToken = &member.List.EditToken
		res.CollaboratorToken = &member.List.CollaboratorToken
	}
	for _, n := range contents.names {
		res.Names[n.UserID] = n.DisplayName
	}
	for _, m := range contents.members {
		member := memberResponse{UserID: m.UserID, Role: m.Role, You: m.UserID == viewer}
		if name, ok := res.Names[m.UserID]; ok {
			member.Name = &name
		}
		res.Members = append(res.Members, member)
	}
	for _, item := range contents.items {
		itemRes := newItemResponse(item, viewer)
		itemRes.PreviewPending = slices.Contains(contents.pending, item.ID)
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
	httpjson.Write(w, http.StatusCreated, newListDetailResponse(owner, listContents{}, userID))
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
		if !isLinkTaken(err) {
			return db.List(row), err
		}
	}
	return db.List{}, err
}

func isLinkTaken(err error) bool {
	return isUniqueViolation(err, "lists_share_slug_key") || isUniqueViolation(err, "lists_edit_token_key") || isUniqueViolation(err, "lists_collaborator_token_key")
}

type listLinksResponse struct {
	ShareSlug         string `json:"shareSlug"`
	EditToken         string `json:"editToken"`
	CollaboratorToken string `json:"collaboratorToken"`
}

func (s *Server) resetLink(w http.ResponseWriter, r *http.Request) error {
	var body struct {
		Link string `json:"link"`
	}
	if err := decodeJSON(w, r, &body); err != nil {
		return err
	}
	if !slices.Contains([]string{"share", "edit", "collaborator"}, body.Link) {
		return badRequest("link must be share, edit or collaborator")
	}
	member, err := s.listForMember(r)
	if err != nil {
		return err
	}
	if member.Role != db.MemberRoleOwner {
		return forbidden("only owners can reset links")
	}

	var list db.List
	for range linkAttempts {
		params := withNewLink(body.Link, db.ResetListLinksForOwnerParams{ShareSlug: member.List.ShareSlug, UserID: auth.FromContext(r.Context()).ID})
		list, err = s.lists.ResetListLinksForOwner(r.Context(), params)
		if !isLinkTaken(err) {
			break
		}
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return notFound("list not found")
	}
	if err != nil {
		return fmt.Errorf("reset link: %w", err)
	}
	httpjson.Write(w, http.StatusOK, listLinksResponse{ShareSlug: list.ShareSlug, EditToken: list.EditToken, CollaboratorToken: list.CollaboratorToken})
	return nil
}

func withNewLink(link string, params db.ResetListLinksForOwnerParams) db.ResetListLinksForOwnerParams {
	switch link {
	case "share":
		params.NewShareSlug = new(sharelink.NewSlug())
	case "edit":
		params.NewEditToken = new(sharelink.NewToken())
	case "collaborator":
		params.NewCollaboratorToken = new(sharelink.NewToken())
	}
	return params
}

func (s *Server) getList(w http.ResponseWriter, r *http.Request) error {
	member, err := s.listForMember(r)
	if err != nil {
		return err
	}
	members, err := s.lists.ListMembersForList(r.Context(), member.List.ID)
	if err != nil {
		return fmt.Errorf("list members: %w", err)
	}
	names, err := s.lists.ListNamesForList(r.Context(), member.List.ID)
	if err != nil {
		return fmt.Errorf("list names: %w", err)
	}
	items, err := s.lists.ListItemsForList(r.Context(), member.List.ID)
	if err != nil {
		return fmt.Errorf("list items: %w", err)
	}
	pending, err := s.lists.ListPendingPreviews(r.Context(), member.List.ID)
	if err != nil {
		return fmt.Errorf("list pending previews: %w", err)
	}
	contents := listContents{members: members, names: names, items: items, pending: pending}
	httpjson.Write(w, http.StatusOK, newListDetailResponse(member, contents, auth.FromContext(r.Context()).ID))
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

func (s *Server) removeMember(w http.ResponseWriter, r *http.Request) error {
	memberID, err := uuid.Parse(chi.URLParam(r, "userID"))
	if err != nil {
		return notFound("member not found")
	}
	userID := auth.FromContext(r.Context()).ID
	if memberID == userID {
		return badRequest("you can't remove yourself")
	}
	member, err := s.listForMember(r)
	if err != nil {
		return err
	}
	if member.Role != db.MemberRoleOwner {
		return forbidden("only owners can remove members")
	}
	params := db.RemoveMemberForOwnerParams{MemberID: memberID, UserID: userID, ShareSlug: member.List.ShareSlug}
	_, err = s.lists.RemoveMemberForOwner(r.Context(), params)
	if errors.Is(err, pgx.ErrNoRows) {
		return notFound("member not found")
	}
	if err != nil {
		return fmt.Errorf("remove member: %w", err)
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
