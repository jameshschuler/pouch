package httpapi

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/jameshschuler/pouch/apps/api/internal/auth"
	"github.com/jameshschuler/pouch/apps/api/internal/db"
	"github.com/jameshschuler/pouch/apps/api/internal/httpjson"
)

const maxTransferItems = 500

func (s *Server) importList(w http.ResponseWriter, r *http.Request) error {
	var body struct {
		Title string        `json:"title"`
		Type  db.ListType   `json:"type"`
		Items []itemRequest `json:"items"`
	}
	if err := decodeJSON(w, r, &body); err != nil {
		return err
	}
	title, err := validListInput(body.Title, body.Type)
	if err != nil {
		return err
	}
	if len(body.Items) > maxTransferItems {
		return badRequest("a list can import at most 500 items")
	}

	userID := auth.FromContext(r.Context()).ID
	items, err := importedItems(body.Type, body.Items, userID)
	if err != nil {
		return err
	}
	params := db.CreateListParams{UserID: userID, Title: title, Type: body.Type}
	create := func(ctx context.Context, params db.CreateListParams) (db.CreateListRow, error) {
		return s.lists.ImportList(ctx, params, items)
	}
	list, err := createWithUniqueLinks(r.Context(), params, create)
	if err != nil {
		return fmt.Errorf("import list: %w", err)
	}
	s.wakePreviews()
	owner := db.GetListForMemberRow{List: list, Role: db.MemberRoleOwner}
	httpjson.Write(w, http.StatusCreated, newListDetailResponse(owner, listContents{}, userID))
	return nil
}

func importedItems(listType db.ListType, rows []itemRequest, userID uuid.UUID) ([]db.CreateItemParams, error) {
	items := make([]db.CreateItemParams, 0, len(rows))
	seenWorks := make(map[string]bool)
	for i, row := range rows {
		params, err := newItemParams(db.List{Type: listType}, row)
		if apiErr, ok := errors.AsType[apiError](err); ok {
			return nil, badRequest(fmt.Sprintf("%s: %s", rowName(i, row), apiErr.message))
		}
		if err != nil {
			return nil, err
		}
		if params.ExternalID != nil {
			if seenWorks[*params.ExternalID] {
				continue
			}
			seenWorks[*params.ExternalID] = true
		}
		params.AddedBy = &userID
		items = append(items, params)
	}
	return items, nil
}

func rowName(i int, row itemRequest) string {
	if title := strings.TrimSpace(row.Title); title != "" {
		return fmt.Sprintf("%q", clip(title, 40))
	}
	return fmt.Sprintf("item %d", i+1)
}

type copyItemsResponse struct {
	Copied int `json:"copied"`
}

func (s *Server) copyItems(w http.ResponseWriter, r *http.Request) error {
	source, err := s.listForMember(r)
	if err != nil {
		return err
	}
	var body struct {
		ItemIDs []uuid.UUID `json:"itemIds"`
		ToList  string      `json:"toList"`
	}
	if err := decodeJSON(w, r, &body); err != nil {
		return err
	}
	if len(body.ItemIDs) == 0 || len(body.ItemIDs) > maxTransferItems {
		return badRequest("pick between 1 and 500 items to copy")
	}
	if body.ToList == source.List.ShareSlug {
		return badRequest("pick a different list")
	}

	target, err := s.memberOf(r, body.ToList, "target list not found")
	if err != nil {
		return err
	}
	if target.List.Type != source.List.Type {
		return badRequest("items can only be copied to a list of the same type")
	}

	userID := auth.FromContext(r.Context()).ID
	copied, err := s.lists.CopyItems(r.Context(), db.CopyItemsParams{
		TargetListID: target.List.ID,
		UserID:       &userID,
		SourceListID: source.List.ID,
		ItemIds:      body.ItemIDs,
	})
	if err != nil {
		return fmt.Errorf("copy items: %w", err)
	}
	httpjson.Write(w, http.StatusOK, copyItemsResponse{Copied: len(copied)})
	return nil
}
