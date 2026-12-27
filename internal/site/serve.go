package site

import (
	"net"
	"net/http"
)

// Handler answers with the sketchbook's pages, drawn again on each request.
// It checks no one's identity: whoever mounts it decides who may see it.
func (s *Site) Handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.Error(w, "This page only reads.", http.StatusMethodNotAllowed)
			return
		}
		f, ok := s.files(s.load())[clean(r.URL.Path)]
		if !ok {
			http.Error(w, "No page by that name. The front page lists any problems.", http.StatusNotFound)
			return
		}
		data, err := f.draw()
		if err != nil {
			http.Error(w, "This page could not be drawn: "+err.Error(), http.StatusInternalServerError)
			return
		}
		h := w.Header()
		h.Set("Content-Type", f.kind)
		h.Set("Content-Security-Policy", "default-src 'none'; style-src 'self' 'unsafe-inline'; script-src 'self'; img-src 'self' data:; frame-ancestors 'none'")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Cache-Control", "no-store")
		_, _ = w.Write(data) //nolint:gosec // Drawn by html/template, or plain text with nosniff.
	})
}

// LocalOnly refuses a request that reached this computer under another name.
// Without it, a web page elsewhere could point its own name at 127.0.0.1 and read private scores.
func LocalOnly(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host := r.Host
		if h, _, err := net.SplitHostPort(host); err == nil {
			host = h
		}
		if host != "localhost" && host != "127.0.0.1" {
			http.Error(w, "The preview answers only on this computer.", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}
