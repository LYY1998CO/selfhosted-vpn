package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/LYY1998CO/selfhosted-vpn/internal/app"
)

func TestAPIEndpoints(t *testing.T) {
	svc, err := app.NewService(filepath.Join(t.TempDir(), "state.json"))
	if err != nil {
		t.Fatalf("NewService failed: %v", err)
	}
	defer svc.Close()

	srv := New(svc)

	// GET /api/status
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/status", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/status expected 200, got %d", rec.Code)
	}

	// POST /api/users
	body, _ := json.Marshal(map[string]string{"name": "win-laptop"})
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/users", bytes.NewReader(body)))
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST /api/users expected 201, got %d: %s", rec.Code, rec.Body.String())
	}

	// GET /api/users/win-laptop/uri
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/users/win-laptop/uri", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET uri expected 200, got %d", rec.Code)
	}

	// GET /api/server-config
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/server-config", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/server-config expected 200, got %d", rec.Code)
	}

	// GET / (embedded desktop UI)
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET / expected 200, got %d", rec.Code)
	}
}
