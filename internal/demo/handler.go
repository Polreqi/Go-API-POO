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
	// Se definen 2 tareas
	nombres := []string{"tarea 1", "tarea 2"}
	// Se definen 2 tiempos de espera, para cada tarea
	esperas := []time.Duration{2 * time.Second, time.Second}
	// Cronómetro: para medir el tiempo que tardan las tareas
	inicio := time.Now()
	// Array para guardar las tareas terminadas
	resultados := make([]string, 0, len(nombres))
	
	// Probar GoRoutines
	if req.Paralelo {
		// Se crea un canal
		ch := make(chan string)
		// Se iteran las tareas
		for i, nombre := range nombres {
			// GoRoutine para ejecutar cada tarea
			go func(nombre string, espera time.Duration) {
				time.Sleep(espera)
				// Se envía el nombre de la tarea al canal
				ch <- nombre
			}(nombre, esperas[i])
		}
		// Se guardan los nombres del canal en 'resultados'
		for range nombres {
			resultados = append(resultados, <-ch)
		}
	} else { // Ejecución secuencial
		// Itera las tareas. Ejecuta la lógica secuencialmente.
		for i, nombre := range nombres {
			time.Sleep(esperas[i])
			resultados = append(resultados, nombre)
		}
	}

	// Respuesta al cliente
	w.Header().Set("Content-Type", "application/json")
	err := json.NewEncoder(w).Encode(struct {
		Concurrencia   bool     `json:"concurrencia"`
		DuracionMs int64    `json:"duracionMs"`
		Resultados []string `json:"resultados"`
	}{req.Paralelo, time.Since(inicio).Milliseconds(), resultados})
	if err != nil {
		log.Printf("responder demo: %v", err)
	}
}
