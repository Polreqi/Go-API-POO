// Package ejercicios expone el CRUD de la tabla ejercicios.
package ejercicios

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"apirest/internal/auth"
)

// Handler atiende las rutas de ejercicios.
type Handler struct {
	DB        *sql.DB
	HTTP      *http.Client
	BaseURL   string
	AccountID string
	APIToken  string
}

type createRequest struct {
	Nombre    string `json:"nombre"`
	Compartir int    `json:"compartir"`
}

// Cliente debe enviar:
// 1. JWT
// 2. 'nombre'
// 3. 'compartir'
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {

	// Devuelve el UID y si es diferente de vacío.
	ownerID, ok := auth.UserID(r.Context())
	if !ok {
		http.Error(w, "no autorizado", http.StatusUnauthorized)
		return
	}

	var req createRequest
	// Decoder para filtrar el body
	dec := json.NewDecoder(r.Body)
	// Configura que el decoder, al decodificar,
	// ignore los campos que no se incluyan en el argumento.
	dec.DisallowUnknownFields()
	// Se asigna el cuerpo del request a la variable req (respetando los campos)
	if err := dec.Decode(&req); err != nil {
		http.Error(w, "cuerpo inválido", http.StatusBadRequest)
		return
	}

	// Instancia de ejercicio
	ej, err := NewEjercicio(req.Nombre, ownerID, req.Compartir)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Reserva upload en Cloudflare. Devuelve el videoId y el URL de subida.
	videoID, uploadURL, err := h.reserveUpload(r.Context())
	if err != nil {
		log.Printf("cloudflare direct upload: %v", err)
		http.Error(w, "no se pudo reservar el video", http.StatusBadGateway)
		return
	}

	// Guarda en la instancia del ejercicio el videoId.
	ej, err = ej.AsignarVideo(videoID)
	if err != nil {
		h.cancelUpload(videoID)
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}

	// Construye y ejecuta la consulta.
	err = h.DB.QueryRowContext(r.Context(), `
		INSERT INTO ejercicios (nombre, videoId, ownerId, compartir)
		VALUES (?, ?, ?, ?)
		RETURNING id`,
		ej.Nombre, ej.VideoID, ej.OwnerID, ej.Compartir,
	).Scan(&ej.ID)
	if err != nil {
		log.Printf("insertar ejercicio: %v", err)
		h.cancelUpload(ej.VideoID)
		http.Error(w, "no se pudo crear el ejercicio", http.StatusInternalServerError)
		return
	}

	// Preparación de la response.
	w.Header().Set("Content-Type", "application/json")
	// Status code 201.
	w.WriteHeader(http.StatusCreated)
	// Cuerpo de la respuesta.
	if err := json.NewEncoder(w).Encode(struct {
		Ejercicio
		UploadURL string `json:"uploadURL"`
	}{Ejercicio: ej, UploadURL: uploadURL}); err != nil {
		log.Printf("responder ejercicio: %v", err)
	}

	// Finaliza y se retorna la response.
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	ownerID, ok := auth.UserID(r.Context())
	if !ok {
		http.Error(w, "no autorizado", http.StatusUnauthorized)
		return
	}

	rows, err := h.DB.QueryContext(r.Context(), `
		SELECT id, nombre, videoId, ownerId, compartir
		FROM ejercicios
		WHERE ownerId = ?`, ownerID)
	if err != nil {
		log.Printf("listar ejercicios: %v", err)
		http.Error(w, "no se pudieron listar los ejercicios", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	ejercicios := []Ejercicio{}
	for rows.Next() {
		var ej Ejercicio
		if err := rows.Scan(&ej.ID, &ej.Nombre, &ej.VideoID, &ej.OwnerID, &ej.Compartir); err != nil {
			log.Printf("leer ejercicio: %v", err)
			http.Error(w, "no se pudieron listar los ejercicios", http.StatusInternalServerError)
			return
		}
		ejercicios = append(ejercicios, ej)
	}
	if err := rows.Err(); err != nil {
		log.Printf("listar ejercicios: %v", err)
		http.Error(w, "no se pudieron listar los ejercicios", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(ejercicios); err != nil {
		log.Printf("responder ejercicios: %v", err)
	}
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	ownerID, ok := auth.UserID(r.Context())
	if !ok {
		http.Error(w, "no autorizado", http.StatusUnauthorized)
		return
	}

	var req createRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		http.Error(w, "cuerpo inválido", http.StatusBadRequest)
		return
	}

	ej, err := NewEjercicio(req.Nombre, ownerID, req.Compartir)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	err = h.DB.QueryRowContext(r.Context(), `
		UPDATE ejercicios
		SET nombre = ?, compartir = ?
		WHERE id = ? AND ownerId = ?
		RETURNING id, nombre, videoId, ownerId, compartir`,
		ej.Nombre, ej.Compartir, r.PathValue("id"), ownerID,
	).Scan(&ej.ID, &ej.Nombre, &ej.VideoID, &ej.OwnerID, &ej.Compartir)
	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "ejercicio no encontrado", http.StatusNotFound)
		return
	}
	if err != nil {
		log.Printf("actualizar ejercicio: %v", err)
		http.Error(w, "no se pudo actualizar el ejercicio", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(ej); err != nil {
		log.Printf("responder ejercicio: %v", err)
	}
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	ownerID, ok := auth.UserID(r.Context())
	if !ok {
		http.Error(w, "no autorizado", http.StatusUnauthorized)
		return
	}

	id := r.PathValue("id")
	res, err := h.DB.ExecContext(r.Context(), `
		DELETE FROM ejercicios
		WHERE id = ? AND ownerId = ?`, id, ownerID)
	if err != nil {
		log.Printf("eliminar ejercicio: %v", err)
		http.Error(w, "no se pudo eliminar el ejercicio", http.StatusInternalServerError)
		return
	}
	n, err := res.RowsAffected()
	if err != nil {
		log.Printf("eliminar ejercicio: %v", err)
		http.Error(w, "no se pudo eliminar el ejercicio", http.StatusInternalServerError)
		return
	}
	if n == 0 {
		http.Error(w, "ejercicio no encontrado", http.StatusNotFound)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
