package httpapi

import (
	"context"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/google/uuid"
	"github.com/jameshschuler/pouch/apps/api/internal/auth"
	"github.com/jameshschuler/pouch/apps/api/internal/db"
	"github.com/jameshschuler/pouch/apps/api/internal/httpjson"
)

type Authenticator interface {
	Middleware(http.Handler) http.Handler
	Verify(ctx context.Context, token string) (auth.User, error)
	DeleteUser(ctx context.Context, id uuid.UUID) error
}

type ListStore interface {
	CreateList(ctx context.Context, arg db.CreateListParams) (db.CreateListRow, error)
	ListListsForMember(ctx context.Context, userID uuid.UUID) ([]db.ListListsForMemberRow, error)
	ListPreviewItemsForMember(ctx context.Context, arg db.ListPreviewItemsForMemberParams) ([]db.ListPreviewItemsForMemberRow, error)
	GetListForMember(ctx context.Context, arg db.GetListForMemberParams) (db.GetListForMemberRow, error)
	GetSharedList(ctx context.Context, shareSlug string) (db.List, error)
	JoinListByToken(ctx context.Context, arg db.JoinListByTokenParams) (string, error)
	RenameListForOwner(ctx context.Context, arg db.RenameListForOwnerParams) (db.List, error)
	ResetListLinksForOwner(ctx context.Context, arg db.ResetListLinksForOwnerParams) (db.List, error)
	ListListsOwnedOnlyBy(ctx context.Context, userID uuid.UUID) ([]uuid.UUID, error)
	DeleteListsWithoutOwner(ctx context.Context, listIDs []uuid.UUID) error
	DeleteListForOwner(ctx context.Context, arg db.DeleteListForOwnerParams) (uuid.UUID, error)
	ListMembersForList(ctx context.Context, listID uuid.UUID) ([]db.ListMembersForListRow, error)
	RemoveMemberForOwner(ctx context.Context, arg db.RemoveMemberForOwnerParams) (uuid.UUID, error)
	ListItemsForList(ctx context.Context, listID uuid.UUID) ([]db.Item, error)
	ListNamesForList(ctx context.Context, listID uuid.UUID) ([]db.ListNamesForListRow, error)
	AddItem(ctx context.Context, arg db.CreateItemParams) (db.Item, error)
	DeleteItemForMember(ctx context.Context, arg db.DeleteItemForMemberParams) (uuid.UUID, error)
	EditItem(ctx context.Context, arg db.UpdateItemForMemberParams) (db.Item, error)
	SetItemPinnedForMember(ctx context.Context, arg db.SetItemPinnedForMemberParams) (db.Item, error)
	SetItemBought(ctx context.Context, arg db.SetItemBoughtParams) (db.Item, error)
	CopyItems(ctx context.Context, arg db.CopyItemsParams) ([]uuid.UUID, error)
	ListPendingPreviews(ctx context.Context, listID uuid.UUID) ([]uuid.UUID, error)
	ImportList(ctx context.Context, list db.CreateListParams, items []db.CreateItemParams) (db.CreateListRow, error)
	MergeUser(ctx context.Context, from, to uuid.UUID) error
	GetDisplayName(ctx context.Context, userID uuid.UUID) (string, error)
	SetDisplayName(ctx context.Context, arg db.SetDisplayNameParams) (string, error)
}

type Server struct {
	lists        ListStore
	auth         Authenticator
	wakePreviews func()
}

func NewHandler(lists ListStore, authenticator Authenticator, wakePreviews func(), allowedOrigins []string) http.Handler {
	s := &Server{lists: lists, auth: authenticator, wakePreviews: wakePreviews}
	router := chi.NewRouter()
	router.Use(middleware.RequestID, middleware.Recoverer)
	router.Use(cors.Handler(cors.Options{
		AllowedOrigins: allowedOrigins,
		AllowedMethods: []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders: []string{"Authorization", "Content-Type"},
		MaxAge:         300,
	}))

	router.Get("/health", health)

	router.Route("/api/v1", func(r chi.Router) {
		r.Get("/shared-lists/{slug}", handle(s.getSharedList))
		r.Put("/shared-lists/{slug}/items/{itemID}/bought", handle(s.setBought))
		r.Delete("/shared-lists/{slug}/items/{itemID}/bought", handle(s.setBought))

		r.Group(func(r chi.Router) {
			r.Use(authenticator.Middleware)
			r.Get("/me", handle(s.getMe))
			r.Put("/me/name", handle(s.setName))
			r.Delete("/me", handle(s.deleteAccount))
			r.Post("/me/merge", handle(s.mergeUser))
			r.Get("/lists", handle(s.listLists))
			r.Post("/lists", handle(s.createList))
			r.Post("/lists/import", handle(s.importList))
			r.Get("/lists/{slug}", handle(s.getList))
			r.Patch("/lists/{slug}", handle(s.renameList))
			r.Delete("/lists/{slug}", handle(s.deleteList))
			r.Post("/lists/{slug}/links/reset", handle(s.resetLink))
			r.Delete("/lists/{slug}/members/{userID}", handle(s.removeMember))
			r.Post("/lists/{slug}/items", handle(s.createItem))
			r.Post("/lists/{slug}/items/copy", handle(s.copyItems))
			r.Patch("/lists/{slug}/items/{itemID}", handle(s.updateItem))
			r.Put("/lists/{slug}/items/{itemID}/pin", handle(s.setPinned))
			r.Delete("/lists/{slug}/items/{itemID}/pin", handle(s.setPinned))
			r.Delete("/lists/{slug}/items/{itemID}", handle(s.deleteItem))
			r.Post("/edit-links/open", handle(s.openLink(db.MemberRoleOwner, "edit link not found")))
			r.Post("/collaborator-links/open", handle(s.openLink(db.MemberRoleEditor, "collaborator link not found")))
		})
	})

	return router
}

func health(w http.ResponseWriter, _ *http.Request) {
	httpjson.Write(w, http.StatusOK, map[string]string{"status": "ok"})
}
