package httpapi

import (
	"log/slog"
	"net/http"
	"net/url"
	"strings"

	"github.com/jameshschuler/pouch/apps/api/internal/httpjson"
	"github.com/jameshschuler/pouch/apps/api/internal/weblink"
)

func (s *Server) previewLink(w http.ResponseWriter, r *http.Request) error {
	var body struct {
		URL string `json:"url"`
	}
	if err := decodeJSON(w, r, &body); err != nil {
		return err
	}
	link, ok := weblink.Clean(strings.TrimSpace(body.URL))
	if !ok {
		return badRequest("url must be a web address starting with http:// or https://")
	}

	preview, err := s.previews.Preview(r.Context(), link)
	if err != nil {
		slog.Info("link preview failed", "host", hostOf(link), "err", err)
		return unprocessable("couldn't load a preview for that link")
	}
	httpjson.Write(w, http.StatusOK, preview)
	return nil
}

func hostOf(link string) string {
	u, err := url.Parse(link)
	if err != nil {
		return ""
	}
	return u.Host
}
