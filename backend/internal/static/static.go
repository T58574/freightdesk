package static

import (
	"embed"
	"io/fs"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
)

//go:embed all:dist
var distFS embed.FS

// MountSPAHandler регистрирует отдачу вшитого React SPA в роутер Chi с поддержкой fallback для client-side routing
func MountSPAHandler(r chi.Router) {
	sub, err := fs.Sub(distFS, "dist")
	if err != nil {
		return
	}

	fileServer := http.FileServer(http.FS(sub))
	indexBytes, _ := fs.ReadFile(sub, "index.html")

	r.Get("/*", func(w http.ResponseWriter, r *http.Request) {
		// Защита: API эндпоинты не должны обслуживаться как SPA HTML
		if strings.HasPrefix(r.URL.Path, "/api") {
			http.NotFound(w, r)
			return
		}

		path := strings.TrimPrefix(r.URL.Path, "/")
		if path == "" {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write(indexBytes)
			return
		}

		// Если файл существует физически в dist (напр. assets/index-*.js, favicon.svg)
		if f, err := sub.Open(path); err == nil {
			_ = f.Close()
			fileServer.ServeHTTP(w, r)
			return
		}

		// SPA fallback: отдаем index.html для любых клиентских маршрутов React
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(indexBytes)
	})
}
