package tests

import (
	"database/sql"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"apirest/internal/auth"
	"apirest/internal/db"
	"apirest/internal/ejercicios"
)

func TestUnitario_Shared(t *testing.T) {
	database := openTestDB(t)
	insertEjercicio(t, database, "1", "Plancha", "v", "ana", 1)
	h := &ejercicios.Handler{DB: database}

	ok := pedirShared(h, "otro", "1")
	if ok.Code != http.StatusOK || !strings.Contains(ok.Body.String(), "Plancha") {
		t.Fatalf("compartido: %d %s", ok.Code, ok.Body.String())
	}
	if pedirShared(h, "", "1").Code != http.StatusUnauthorized {
		t.Fatal("sin sesion")
	}
	if pedirShared(h, "otro", "no").Code != http.StatusNotFound {
		t.Fatal("inexistente")
	}
}

func openTestDB(t *testing.T) *sql.DB {
	t.Helper()
	database, err := db.Open(filepath.Join(t.TempDir(), "app.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { database.Close() })
	return database
}

func insertEjercicio(t *testing.T, database *sql.DB, id, nombre, videoID, ownerID string, compartir int) {
	t.Helper()
	_, err := database.Exec(
		`INSERT INTO ejercicios (id, nombre, videoId, ownerId, compartir) VALUES (?, ?, ?, ?, ?)`,
		id, nombre, videoID, ownerID, compartir,
	)
	if err != nil {
		t.Fatal(err)
	}
}

func pedirShared(h *ejercicios.Handler, uid, id string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.SetPathValue("id", id)
	if uid != "" {
		req = req.WithContext(auth.WithUserID(req.Context(), uid))
	}
	rr := httptest.NewRecorder()
	h.Shared(rr, req)
	return rr
}
