package demo

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"apirest/internal/auth"
)

func Paralelo(w http.ResponseWriter, r *http.Request) {
	
	// Id del usuario
	if _, ok := auth.UserID(r.Context()); !ok {
		http.Error(w, "no autorizado", http.StatusUnauthorized)
		return
	}


	// Cuerpo de la solicitud
	var req struct {
		Paralelo bool `json:"paralelo"`
	}
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		http.Error(w, "cuerpo inválido", http.StatusBadRequest)
		return
	}


	// Ejecución de las tareas
	nombres := []string{"tarea 1", "tarea 2"}
	esperas := []time.Duration{2 * time.Second, time.Second}
	inicio := time.Now()
	resultados := make([]string, 0, len(nombres))
	if req.Paralelo {
		ch := make(chan string)
		for i, nombre := range nombres {
			go func(nombre string, espera time.Duration) {
				time.Sleep(espera)
				ch <- nombre
			}(nombre, esperas[i])
		}
		for range nombres {
			resultados = append(resultados, <-ch)
		}
	} else {
		for i, nombre := range nombres {
			time.Sleep(esperas[i])
			resultados = append(resultados, nombre)
		}
	}

	// Respuesta al cliente
	w.Header().Set("Content-Type", "application/json")
	err := json.NewEncoder(w).Encode(struct {
		Paralelo   bool     `json:"paralelo"`
		DuracionMs int64    `json:"duracionMs"`
		Resultados []string `json:"resultados"`
	}{req.Paralelo, time.Since(inicio).Milliseconds(), resultados})
	if err != nil {
		log.Printf("responder demo: %v", err)
	}
}
