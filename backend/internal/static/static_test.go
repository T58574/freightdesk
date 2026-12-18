package static

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
)

func TestMountSPAHandler(t *testing.T) {
	r := chi.NewRouter()

	// Пример API маршрута
	r.Get("/api/v1/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})

	// Монтируем статический обработчик
	MountSPAHandler(r)

	// Тест 1: Root / должен отдавать index.html
	reqRoot := httptest.NewRequest(http.MethodGet, "/", nil)
	recRoot := httptest.NewRecorder()
	r.ServeHTTP(recRoot, reqRoot)

	if recRoot.Code != http.StatusOK {
		t.Fatalf("expected status 200 for root, got %d", recRoot.Code)
	}
	if !strings.Contains(recRoot.Body.String(), `<div id="root">`) {
		t.Fatalf("expected index.html with root div, got: %s", recRoot.Body.String())
	}

	// Тест 2: Клиентский SPA маршрут (напр. /orders или /wizard) должен отдавать index.html
	reqSPA := httptest.NewRequest(http.MethodGet, "/wizard", nil)
	recSPA := httptest.NewRecorder()
	r.ServeHTTP(recSPA, reqSPA)

	if recSPA.Code != http.StatusOK {
		t.Fatalf("expected status 200 for SPA route, got %d", recSPA.Code)
	}
	if !strings.Contains(recSPA.Body.String(), `<div id="root">`) {
		t.Fatalf("expected index.html fallback for SPA route, got: %s", recSPA.Body.String())
	}

	// Тест 3: API маршрут не должен перехватываться статикой
	reqAPI := httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)
	recAPI := httptest.NewRecorder()
	r.ServeHTTP(recAPI, reqAPI)

	if recAPI.Code != http.StatusOK {
		t.Fatalf("expected status 200 for API health, got %d", recAPI.Code)
	}
	if !strings.Contains(recAPI.Body.String(), `{"status":"ok"}`) {
		t.Fatalf("expected API response, got: %s", recAPI.Body.String())
	}
}
