package ejercicios

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"apirest/internal/auth"
)



var errEjercicioNoCompartido = errors.New("ejercicio no encontrado")




// Busca un ejercicio compartido
func (h *Handler) Shared(w http.ResponseWriter, r *http.Request) {

	// Obtiene ID del usuario
	if _, ok := auth.UserID(r.Context()); !ok {
		http.Error(w, "no autorizado", http.StatusUnauthorized)
		return
	}

	// Busca el ejercicio
	ej, err := h.sharedExercise(r.Context(), r.PathValue("id"))
	if errors.Is(err, errEjercicioNoCompartido) {
		http.Error(w, "ejercicio no encontrado", http.StatusNotFound)
		return
	}
	if err != nil {
		log.Printf("leer ejercicio compartido: %v", err)
		http.Error(w, "no se pudo leer el ejercicio", http.StatusInternalServerError)
		return
	}

	// Responde con el ejercicio
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(ej); err != nil {
		log.Printf("responder ejercicio: %v", err)
	}
}







// Clona el ejercicio compartido
func (h *Handler) Clone(w http.ResponseWriter, r *http.Request) {

	// Obtiene Id del usuario
	ownerID, ok := auth.UserID(r.Context())
	if !ok {
		http.Error(w, "no autorizado", http.StatusUnauthorized)
		return
	}

	// Busca el ejercicio compartido
	source, err := h.sharedExercise(r.Context(), r.PathValue("id"))
	if errors.Is(err, errEjercicioNoCompartido) {
		http.Error(w, "ejercicio no encontrado", http.StatusNotFound)
		return
	}
	if err != nil {
		log.Printf("clonar ejercicio: %v", err)
		http.Error(w, "no se pudo clonar el ejercicio", http.StatusBadGateway)
		return
	}

	// Clona el video del ejercicio
	videoID, err := h.copyVideo(r.Context(), source.VideoID)
	if err != nil {
		log.Printf("clonar ejercicio: %v", err)
		http.Error(w, "no se pudo clonar el ejercicio", http.StatusBadGateway)
		return
	}

	// Crea el nuevo ejercicio
	var ej Ejercicio
	err = h.DB.QueryRowContext(r.Context(), `
		INSERT INTO ejercicios (nombre, videoId, ownerId, compartir)
		VALUES (?, ?, ?, ?)
		RETURNING id, nombre, videoId, ownerId, compartir`,
		source.Nombre, videoID, ownerID, source.Compartir,
	).Scan(&ej.ID, &ej.Nombre, &ej.VideoID, &ej.OwnerID, &ej.Compartir)
	if err != nil {
		h.cancelUpload(videoID)
		log.Printf("clonar ejercicio: %v", err)
		http.Error(w, "no se pudo clonar el ejercicio", http.StatusBadGateway)
		return
	}

	// Responde con el nuevo ejercicio
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(ej); err != nil {
		log.Printf("responder ejercicio: %v", err)
	}
}
















// Busca el ejercicio, si es que se puede compartir
func (h *Handler) sharedExercise(ctx context.Context, id string) (Ejercicio, error) {
	// Declara el ejercicio
	var ej Ejercicio

	// Query para buscar el ejercicio, si es que se puede compartir
	err := h.DB.QueryRowContext(ctx, `
		SELECT id, nombre, videoId, ownerId, compartir
		FROM ejercicios
		WHERE id = ? AND compartir = 1`, id).Scan(
		&ej.ID, &ej.Nombre, &ej.VideoID, &ej.OwnerID, &ej.Compartir,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return Ejercicio{}, errEjercicioNoCompartido
	}
	if err != nil {
		return Ejercicio{}, err
	}

	// Éxito
	return ej, nil
}
