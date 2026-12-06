// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/web/publication.go

package web

import (
	"net/http"
	"strconv"
	"time"
)

func (s *site) publicationRoute(w http.ResponseWriter, r *http.Request, work, edition, version string) {
	f, doc, err := s.store.OriginalPublication(r.Context(), work, edition, version)
	if err != nil {
		s.error(w, r, 404, "Original publication is unavailable or its byte-delivery permission is not granted.")
		return
	}
	defer f.Close()
	if page := r.URL.Query().Get("page"); page != "" {
		n, err := strconv.Atoi(page)
		if err != nil || n < 1 || n > doc.Pages {
			s.error(w, r, 400, "Choose an actual file page within this publication.")
			return
		}
		q := r.URL.Query()
		q.Del("page")
		http.Redirect(w, r, r.URL.Path+"?"+q.Encode()+"#page="+strconv.Itoa(n), http.StatusSeeOther)
		return
	}
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", `inline; filename="publication.pdf"`)
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; sandbox; frame-ancestors 'none'; base-uri 'none'")
	http.ServeContent(w, r, "publication.pdf", time.Time{}, f)
}
