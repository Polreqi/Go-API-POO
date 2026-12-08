// Package 'cuenta' elimina cuentas de usuarios.
package cuenta

import (
	"database/sql"
	"log"
	"net/http"

	fbauth "firebase.google.com/go/v4/auth"

	"apirest/internal/auth"
	"apirest/internal/ejercicios"
)

// Handler atiende las rutas de la cuenta.
type Handler struct {
	DB        *sql.DB
	Auth      *fbauth.Client
	HTTP      *http.Client
	BaseURL   string
	AccountID string
	APIToken  string
}








// Delete borra los videos y ejercicios del usuario, y después su cuenta de Firebase.
func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	
	// Obtiene el id del usuario
	uid, ok := auth.UserID(r.Context())
	if !ok {
		http.Error(w, "no autorizado", http.StatusUnauthorized)
		return
	}


	// Selecciona todos los videoId
	rows, err := h.DB.QueryContext(r.Context(), `
		SELECT videoId FROM ejercicios
		WHERE ownerId = ?`, uid)
	if err != nil {
		log.Printf("listar videos: %v", err)
		http.Error(w, "no se pudieron eliminar los ejercicios", http.StatusInternalServerError)
		return
	}
	defer rows.Close()


	// Formatea los videoId
	var videoIDs []string
	for rows.Next() {
		var videoID string
		if err := rows.Scan(&videoID); err != nil {
			log.Printf("leer video: %v", err)
			http.Error(w, "no se pudieron eliminar los ejercicios", http.StatusInternalServerError)
			return
		}
		videoIDs = append(videoIDs, videoID)
	}
	if err := rows.Err(); err != nil {
		log.Printf("listar videos: %v", err)
		http.Error(w, "no se pudieron eliminar los ejercicios", http.StatusInternalServerError)
		return
	}
	rows.Close()




	// Elimina los videos
	for _, videoID := range videoIDs {
		err := ejercicios.DeleteVideo(r.Context(), h.HTTP, h.BaseURL, h.AccountID, h.APIToken, videoID)
		if err != nil {
			log.Printf("eliminar video: %v", err)
			http.Error(w, "no se pudo eliminar el video", http.StatusBadGateway)
			return
		}
	}


	// Elimina los ejercicios
	_, err = h.DB.ExecContext(r.Context(), `
		DELETE FROM ejercicios
		WHERE ownerId = ?`, uid)
	if err != nil {
		log.Printf("eliminar ejercicios: %v", err)
		http.Error(w, "no se pudieron eliminar los ejercicios", http.StatusInternalServerError)
		return
	}


	// Elimina el usuario de Firebase Auth
	if err := h.Auth.DeleteUser(r.Context(), uid); err != nil {
		log.Printf("eliminar cuenta: %v", err)
		http.Error(w, "no se pudo eliminar la cuenta", http.StatusInternalServerError)
		return
	}

	
	// Éxito
	w.WriteHeader(http.StatusNoContent)
}
