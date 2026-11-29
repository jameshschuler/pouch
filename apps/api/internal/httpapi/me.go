package httpapi

import (
	"net/http"

	"github.com/jameshschuler/pouch/apps/api/internal/auth"
	"github.com/jameshschuler/pouch/apps/api/internal/httpjson"
)

type meResponse struct {
	ID        string `json:"id"`
	Anonymous bool   `json:"anonymous"`
}

func getMe(w http.ResponseWriter, r *http.Request) {
	user := auth.FromContext(r.Context())
	httpjson.Write(w, http.StatusOK, meResponse{ID: user.ID.String(), Anonymous: user.Anonymous})
}
