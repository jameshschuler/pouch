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
)

type Authenticator interface {
	Middleware(http.Handler) http.Handler
}

type ListStore interface {
	CreateList(ctx context.Context, arg db.CreateListParams) (db.CreateListRow, error)
	ListListsForMember(ctx context.Context, userID uuid.UUID) ([]db.ListListsForMemberRow, error)
	GetListForMember(ctx context.Context, arg db.GetListForMemberParams) (db.List, error)
	JoinListByEditToken(ctx context.Context, arg db.JoinListByEditTokenParams) (uuid.UUID, error)
}

type Server struct {
	lists ListStore
}

func NewHandler(lists ListStore, authenticator Authenticator, allowedOrigins []string) http.Handler {
	s := &Server{lists: lists}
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
		r.Get("/lists/{id}", handle(s.getList))
		r.Post("/edit-links/open", handle(s.openEditLink))
	})

	return router
}

func health(w http.ResponseWriter, _ *http.Request) {
	httpjson.Write(w, http.StatusOK, map[string]string{"status": "ok"})
}
