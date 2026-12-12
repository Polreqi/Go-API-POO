package tests

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"apirest/internal/auth"
	"apirest/internal/ejercicios"
)

func TestAceptacion_EliminarEjercicio(t *testing.T) {
	database := openTestDB(t)
	insertEjercicio(t, database, "1", "Burpee", "video-1", "u1", 1)

	cloudflare := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer cloudflare.Close()

	h := &ejercicios.Handler{
		DB: database, HTTP: cloudflare.Client(),
		BaseURL: cloudflare.URL, AccountID: "acc", APIToken: "token",
	}
	req := httptest.NewRequest(http.MethodDelete, "/ejercicios/1", nil)
	req.SetPathValue("id", "1")
	req = req.WithContext(auth.WithUserID(req.Context(), "u1"))
	rr := httptest.NewRecorder()
	h.Delete(rr, req)

	if rr.Code != http.StatusNoContent {
		t.Fatalf("%d %s", rr.Code, rr.Body.String())
	}
	var n int
	if err := database.QueryRow(`SELECT COUNT(*) FROM ejercicios`).Scan(&n); err != nil || n != 0 {
		t.Fatal("no se eliminó")
	}
}
