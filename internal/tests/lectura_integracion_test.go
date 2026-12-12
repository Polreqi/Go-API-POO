package tests

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"apirest/internal/auth"
	"apirest/internal/ejercicios"
)

func TestIntegracion_LeerEjercicios(t *testing.T) {
	database := openTestDB(t)
	insertEjercicio(t, database, "1", "Sentadilla", "v1", "u1", 0)
	insertEjercicio(t, database, "2", "Ajeno", "v2", "u2", 1)

	h := &ejercicios.Handler{DB: database}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /ejercicios", h.List)

	req := httptest.NewRequest(http.MethodGet, "/ejercicios", nil)
	req = req.WithContext(auth.WithUserID(req.Context(), "u1"))
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)

	body := rr.Body.String()
	if rr.Code != http.StatusOK || !strings.Contains(body, "Sentadilla") || strings.Contains(body, "Ajeno") {
		t.Fatalf("%d %s", rr.Code, body)
	}
}
