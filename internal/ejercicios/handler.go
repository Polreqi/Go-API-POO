package ejercicios

import (
	"database/sql"
	"net/http"
)



// Handler atiende las rutas de ejercicios
type Handler struct {
	DB *sql.DB
}




func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {}
