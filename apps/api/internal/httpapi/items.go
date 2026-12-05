package httpapi

import (
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jameshschuler/pouch/apps/api/internal/auth"
	"github.com/jameshschuler/pouch/apps/api/internal/db"
	"github.com/jameshschuler/pouch/apps/api/internal/httpjson"
	"github.com/jameshschuler/pouch/apps/api/internal/isbn"
	"github.com/jameshschuler/pouch/apps/api/internal/weblink"
)

const (
	maxItemTitleLength = db.MaxItemTitleLength
	maxNotesLength     = 1000
	maxAuthors         = 20
	maxAuthorLength    = 200
	maxYear            = 9999
)

var currencyPattern = regexp.MustCompile(`^[A-Z]{3}$`)

var workIDPattern = regexp.MustCompile(`^OL[0-9]+W$`)

type itemRequest struct {
	Title         string   `json:"title"`
	WorkID        string   `json:"workId"`
	Authors       []string `json:"authors"`
	PublishedYear *int32   `json:"publishedYear"`
	ISBN          string   `json:"isbn"`
	CoverID       *int     `json:"coverId"`
	URL           string   `json:"url"`
	Notes         string   `json:"notes"`
	TitleFromLink bool     `json:"titleFromLink"`
	PriceCents    *int64   `json:"priceCents"`
	Currency      string   `json:"currency"`
}

type itemResponse struct {
	ID             uuid.UUID     `json:"id"`
	Source         db.ItemSource `json:"source"`
	WorkID         *string       `json:"workId"`
	Title          string        `json:"title"`
	Authors        []string      `json:"authors"`
	PublishedYear  *int32        `json:"publishedYear"`
	ISBN           *string       `json:"isbn"`
	ImageURL       *string       `json:"imageUrl"`
	URL            *string       `json:"url"`
	Store          *string       `json:"store"`
	PriceCents     *int64        `json:"priceCents"`
	Currency       *string       `json:"currency"`
	PreviewPending bool          `json:"previewPending"`
	PinnedAt       *time.Time    `json:"pinnedAt"`
	Notes          *string       `json:"notes"`
	BoughtAt       *time.Time    `json:"boughtAt"`
	AddedBy        *uuid.UUID    `json:"addedBy"`
	AddedByYou     bool          `json:"addedByYou"`
	CreatedAt      time.Time     `json:"createdAt"`
}

// newItemResponse shows who added the item only to members. Givers pass uuid.Nil as the viewer.
func newItemResponse(item db.Item, viewer uuid.UUID) itemResponse {
	var store *string
	if item.URL != nil {
		store = optional(weblink.Store(*item.URL, deref(item.SiteName)))
	}
	var addedBy *uuid.UUID
	if viewer != uuid.Nil {
		addedBy = item.AddedBy
	}
	return itemResponse{
		ID:            item.ID,
		Source:        item.Source,
		WorkID:        item.ExternalID,
		Title:         item.Title,
		Authors:       item.Authors,
		PublishedYear: item.PublishedYear,
		ISBN:          item.ISBN,
		ImageURL:      item.ImageURL,
		URL:           item.URL,
		Store:         store,
		PriceCents:    item.PriceCents,
		Currency:      item.Currency,
		PinnedAt:      item.PinnedAt,
		Notes:         item.Notes,
		BoughtAt:      item.BoughtAt,
		AddedBy:       addedBy,
		AddedByYou:    viewer != uuid.Nil && item.AddedBy != nil && *item.AddedBy == viewer,
		CreatedAt:     item.CreatedAt,
	}
}

func (s *Server) createItem(w http.ResponseWriter, r *http.Request) error {
	member, err := s.listForMember(r)
	if err != nil {
		return err
	}
	var body itemRequest
	if err := decodeJSON(w, r, &body); err != nil {
		return err
	}
	params, err := newItemParams(member.List, body)
	if err != nil {
		return err
	}
	userID := auth.FromContext(r.Context()).ID
	params.AddedBy = &userID

	item, err := s.lists.AddItem(r.Context(), params)
	if isUniqueViolation(err, "items_list_external_key") {
		return conflict("this book is already on the list")
	}
	if err != nil {
		return fmt.Errorf("create item: %w", err)
	}
	if item.URL != nil {
		s.wakePreviews()
	}
	res := newItemResponse(item, userID)
	res.PreviewPending = item.URL != nil
	httpjson.Write(w, http.StatusCreated, res)
	return nil
}

func (s *Server) setPinned(w http.ResponseWriter, r *http.Request) error {
	itemID, err := uuid.Parse(chi.URLParam(r, "itemID"))
	if err != nil {
		return notFound("item not found")
	}
	userID := auth.FromContext(r.Context()).ID
	params := db.SetItemPinnedForMemberParams{Pinned: r.Method == http.MethodPut, ID: itemID, ShareSlug: chi.URLParam(r, "slug"), UserID: userID}
	item, err := s.lists.SetItemPinnedForMember(r.Context(), params)
	if errors.Is(err, pgx.ErrNoRows) {
		return notFound("item not found")
	}
	if err != nil {
		return fmt.Errorf("set item pinned: %w", err)
	}
	httpjson.Write(w, http.StatusOK, newItemResponse(item, userID))
	return nil
}

func (s *Server) deleteItem(w http.ResponseWriter, r *http.Request) error {
	itemID, err := uuid.Parse(chi.URLParam(r, "itemID"))
	if err != nil {
		return notFound("item not found")
	}
	params := db.DeleteItemForMemberParams{ID: itemID, ShareSlug: chi.URLParam(r, "slug"), UserID: auth.FromContext(r.Context()).ID}
	_, err = s.lists.DeleteItemForMember(r.Context(), params)
	if errors.Is(err, pgx.ErrNoRows) {
		return notFound("item not found")
	}
	if err != nil {
		return fmt.Errorf("delete item: %w", err)
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (s *Server) updateItem(w http.ResponseWriter, r *http.Request) error {
	itemID, err := uuid.Parse(chi.URLParam(r, "itemID"))
	if err != nil {
		return notFound("item not found")
	}
	member, err := s.listForMember(r)
	if err != nil {
		return err
	}
	var body itemRequest
	if err := decodeJSON(w, r, &body); err != nil {
		return err
	}
	params, err := newItemParams(member.List, body)
	if err != nil {
		return err
	}
	if params.Source != db.ItemSourceManual {
		return badRequest("only items added by hand can be edited")
	}
	userID := auth.FromContext(r.Context()).ID
	item, err := s.lists.EditItem(r.Context(), db.UpdateItemForMemberParams{
		Title:         params.Title,
		Authors:       params.Authors,
		PublishedYear: params.PublishedYear,
		ISBN:          params.ISBN,
		URL:           params.URL,
		Notes:         params.Notes,
		TitleFromLink: params.TitleFromLink,
		PriceCents:    params.PriceCents,
		Currency:      params.Currency,
		ID:            itemID,
		ShareSlug:     member.List.ShareSlug,
		UserID:        userID,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return notFound("item not found")
	}
	if err != nil {
		return fmt.Errorf("update item: %w", err)
	}
	if item.URL != nil {
		s.wakePreviews()
	}
	res := newItemResponse(item, userID)
	res.PreviewPending = item.URL != nil
	httpjson.Write(w, http.StatusOK, res)
	return nil
}

func newItemParams(list db.List, body itemRequest) (db.CreateItemParams, error) {
	title := strings.TrimSpace(body.Title)
	if title == "" {
		return db.CreateItemParams{}, badRequest("title is required")
	}
	if list.Type == db.ListTypeBooks {
		title = clip(title, maxItemTitleLength)
	}
	if utf8.RuneCountInString(title) > maxItemTitleLength {
		return db.CreateItemParams{}, badRequest("title must be 500 characters or fewer")
	}
	notes := strings.TrimSpace(body.Notes)
	if utf8.RuneCountInString(notes) > maxNotesLength {
		return db.CreateItemParams{}, badRequest("notes must be 1000 characters or fewer")
	}

	params := db.CreateItemParams{ListID: list.ID, Title: title, Authors: []string{}, Notes: optional(notes)}
	if list.Type == db.ListTypeBooks {
		return bookParams(params, body)
	}
	return manualParams(params, body)
}

func bookParams(params db.CreateItemParams, body itemRequest) (db.CreateItemParams, error) {
	if body.URL != "" {
		return db.CreateItemParams{}, badRequest("books can't have a link")
	}
	if body.PriceCents != nil {
		return db.CreateItemParams{}, badRequest("books can't have a price")
	}
	for _, author := range body.Authors {
		if author = strings.TrimSpace(author); author != "" && len(params.Authors) < maxAuthors {
			params.Authors = append(params.Authors, clip(author, maxAuthorLength))
		}
	}
	if year := body.PublishedYear; year != nil && (*year < -maxYear || *year > maxYear) {
		return db.CreateItemParams{}, badRequest("publishedYear must have at most 4 digits")
	}
	if raw := strings.TrimSpace(body.ISBN); raw != "" {
		normalized, ok := isbn.Normalize(raw)
		if !ok {
			return db.CreateItemParams{}, badRequest("isbn must be a valid ISBN-10 or ISBN-13")
		}
		params.ISBN = &normalized
	}
	params.PublishedYear = body.PublishedYear

	if body.WorkID == "" {
		if body.CoverID != nil {
			return db.CreateItemParams{}, badRequest("only books from Open Library have a cover")
		}
		params.Source = db.ItemSourceManual
		return params, nil
	}
	if !workIDPattern.MatchString(body.WorkID) {
		return db.CreateItemParams{}, badRequest("workId must be an Open Library work like OL151798W")
	}
	if body.CoverID != nil {
		if *body.CoverID <= 0 {
			return db.CreateItemParams{}, badRequest("coverId must be positive")
		}
		params.ImageURL = optional(fmt.Sprintf("https://covers.openlibrary.org/b/id/%d-M.jpg", *body.CoverID))
	}
	params.Source = db.ItemSourceOpenLibrary
	params.ExternalID = &body.WorkID
	return params, nil
}

func manualParams(params db.CreateItemParams, body itemRequest) (db.CreateItemParams, error) {
	if body.WorkID != "" || len(body.Authors) > 0 || body.PublishedYear != nil || strings.TrimSpace(body.ISBN) != "" || body.CoverID != nil {
		return db.CreateItemParams{}, badRequest("only book lists take book details")
	}
	params.Source = db.ItemSourceManual
	if link := strings.TrimSpace(body.URL); link != "" {
		web, ok := weblink.Clean(link)
		if !ok {
			return db.CreateItemParams{}, badRequest("link must be a web address starting with http:// or https://")
		}
		params.URL = &web
		params.TitleFromLink = body.TitleFromLink
	}
	if body.PriceCents != nil {
		if *body.PriceCents < 0 || *body.PriceCents > db.MaxPriceCents {
			return db.CreateItemParams{}, badRequest("price must be between 0 and 1,000,000")
		}
		if !currencyPattern.MatchString(body.Currency) {
			return db.CreateItemParams{}, badRequest("currency must be a 3-letter code like USD")
		}
		params.PriceCents = body.PriceCents
		params.Currency = &body.Currency
	}
	return params, nil
}

func clip(s string, maxRunes int) string {
	if utf8.RuneCountInString(s) <= maxRunes {
		return s
	}
	return strings.TrimSpace(string([]rune(s)[:maxRunes-1])) + "…"
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func optional(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
