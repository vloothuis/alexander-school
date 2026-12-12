package ui

import (
	"embed"
	"io/fs"
	"net/http"
	"strings"
)

// webDist is de gebouwde webclient (`just web`). Git bevat alleen
// dist/.gitkeep; zonder client toont / een melding.
//
//go:embed all:web/dist
var webDist embed.FS

// webRoot serveert de client: de bestanden onder /assets/ en de shell voor
// elk ander pad, omdat de client het pad van de pagina in de adresbalk zet.
func webRoot() http.Handler {
	dist, _ := fs.Sub(webDist, "web/dist")
	shell, err := fs.ReadFile(dist, "index.html")
	if err != nil {
		return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			http.Error(w, "Deze build heeft geen webclient. Draai `just web` en bouw opnieuw.", http.StatusNotFound)
		})
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		naam := strings.TrimPrefix(r.URL.Path, "/")
		w.Header().Set("Referrer-Policy", "same-origin")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		switch {
		case r.Method != http.MethodGet && r.Method != http.MethodHead:
			http.Error(w, "alleen GET", http.StatusMethodNotAllowed)
		case strings.HasPrefix(naam, "assets/"):
			if _, err := fs.Stat(dist, naam); err != nil {
				http.NotFound(w, r)
				return
			}
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
			http.ServeFileFS(w, r, dist, naam)
		case naam == "api" || strings.HasPrefix(naam, "api/"):
			http.NotFound(w, r)
		default:
			w.Header().Set("Cache-Control", "no-cache")
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Header().Set("Content-Security-Policy", "default-src 'self'; img-src 'self' blob:; style-src 'self' 'unsafe-inline'; object-src 'none'; base-uri 'none'; frame-ancestors 'none'")
			_, _ = w.Write(shell)
		}
	})
}
