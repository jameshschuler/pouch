package httpapi

import (
	"context"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/google/uuid"
	"github.com/jameshschuler/pouch/apps/api/internal/db"
	"github.com/jameshschuler/pouch/apps/api/internal/httpjson"
	"github.com/jameshschuler/pouch/apps/api/internal/linkpreview"
)

type Authenticator interface {
	Middleware(http.Handler) http.Handler
}

type ListStore interface {
	CreateList(ctx context.Context, arg db.CreateListParams) (db.CreateListRow, error)
	ListListsForMember(ctx context.Context, userID uuid.UUID) ([]db.ListListsForMemberRow, error)
	GetListForMember(ctx context.Context, arg db.GetListForMemberParams) (db.List, error)
	JoinListByEditToken(ctx context.Context, arg db.JoinListByEditTokenParams) (string, error)
	DeleteListForMember(ctx context.Context, arg db.DeleteListForMemberParams) (uuid.UUID, error)
	ListItemsForList(ctx context.Context, listID uuid.UUID) ([]db.Item, error)
	CreateItem(ctx context.Context, arg db.CreateItemParams) (db.Item, error)
	DeleteItemForMember(ctx context.Context, arg db.DeleteItemForMemberParams) (uuid.UUID, error)
}

type LinkPreviewer interface {
	Preview(ctx context.Context, link string) (linkpreview.Preview, error)
}

type Server struct {
	lists    ListStore
	previews LinkPreviewer
}

func NewHandler(lists ListStore, previews LinkPreviewer, authenticator Authenticator, allowedOrigins []string) http.Handler {
	s := &Server{lists: lists, previews: previews}
	router := chi.NewRouter()
	router.Use(middleware.RequestID, middleware.Recoverer)
	router.Use(cors.Handler(cors.Options{
		AllowedOrigins: allowedOrigins,
		AllowedMethods: []string{"GET", "POST", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders: []string{"Authorization", "Content-Type"},
		MaxAge:         300,
	}))

	router.Get("/health", health)

	router.Route("/api/v1", func(r chi.Router) {
		r.Use(authenticator.Middleware)
		r.Get("/me", getMe)
		r.Get("/lists", handle(s.listLists))
		r.Post("/lists", handle(s.createList))
		r.Get("/lists/{slug}", handle(s.getList))
		r.Delete("/lists/{slug}", handle(s.deleteList))
		r.Post("/lists/{slug}/items", handle(s.createItem))
		r.Delete("/lists/{slug}/items/{itemID}", handle(s.deleteItem))
		r.Post("/edit-links/open", handle(s.openEditLink))
		r.Post("/link-previews", handle(s.previewLink))
	})

	return router
}

func health(w http.ResponseWriter, _ *http.Request) {
	httpjson.Write(w, http.StatusOK, map[string]string{"status": "ok"})
}
