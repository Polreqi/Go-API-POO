package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	firebase "firebase.google.com/go/v4"
	fbauth "firebase.google.com/go/v4/auth"
	"google.golang.org/api/option"

	"apirest/internal/auth"
	"apirest/internal/cuenta"
	"apirest/internal/db"
	"apirest/internal/demo"
	"apirest/internal/ejercicios"
)

const (
	cloudflareAPI = "https://api.cloudflare.com/client/v4"
	dbPath        = "data/app.db"
)

// api guarda los clientes base. Las rutas se agregan en handler.
type api struct {
	auth      *fbauth.Client
	http      *http.Client
	db        *sql.DB
	baseURL   string
	accountID string
	apiToken  string
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	cred := os.Getenv("FIREBASE_CREDENTIALS_FILE")
	accountID := os.Getenv("CLOUDFLARE_ACCOUNT_ID")
	apiToken := os.Getenv("CLOUDFLARE_API_TOKEN")
	if cred == "" || accountID == "" || apiToken == "" {
		return fmt.Errorf("define FIREBASE_CREDENTIALS_FILE, CLOUDFLARE_ACCOUNT_ID y CLOUDFLARE_API_TOKEN")
	}

	ctx := context.Background()
	// Inicializa Firebase Auth.
	app, err := firebase.NewApp(ctx, nil, option.WithCredentialsFile(cred))
	if err != nil {
		return fmt.Errorf("firebase: %w", err)
	}
	authClient, err := app.Auth(ctx)
	if err != nil {
		return fmt.Errorf("firebase auth: %w", err)
	}

	// Abre la DB ubicada en ese path.
	database, err := db.Open(dbPath)
	if err != nil {
		return fmt.Errorf("sqlite: %w", err)
	}
	// Cierra la DB al detener la API.
	defer database.Close()

	api := &api{
		auth:      authClient,
		http:      &http.Client{Timeout: 30 * time.Second},
		db:        database,
		baseURL:   cloudflareAPI,
		accountID: accountID,
		apiToken:  apiToken,
	}

	log.Printf("escuchando en :%s", port)

	// Inicia el servidor HTTP y sirve las request al multiplexor de rutas.
	return http.ListenAndServe(":"+port, api.handler())
}



// Armado de las rutas. Se ejecuta 1 vez al iniciar la API.
func (a *api) handler() http.Handler {
	// Multiplexor de rutas
	mux := http.NewServeMux()


	// Instancia del handler de ejercicios.
	ej := &ejercicios.Handler{
		DB:        a.db,
		HTTP:      a.http,
		BaseURL:   a.baseURL,
		AccountID: a.accountID,
		APIToken:  a.apiToken,
	}
	// Rutas de ejercicios
	mux.Handle("POST /ejercicios", a.protect(http.HandlerFunc(ej.Create)))
	mux.Handle("GET /ejercicios", a.protect(http.HandlerFunc(ej.List)))
	mux.Handle("PUT /ejercicios/{id}", a.protect(http.HandlerFunc(ej.Update)))
	mux.Handle("DELETE /ejercicios/{id}", a.protect(http.HandlerFunc(ej.Delete)))

	// Ejercicios compartidos
	mux.Handle("GET /ejercicios/compartidos/{id}", a.protect(http.HandlerFunc(ej.Shared)))
	mux.Handle("POST /ejercicios/compartidos/{id}/clonar", a.protect(http.HandlerFunc(ej.Clone)))

	
	// Ruta para probar GoRoutines y Channels
	mux.Handle("POST /demo/paralelo", a.protect(http.HandlerFunc(demo.Paralelo)))

	// Rutas de 'cuenta'
	ct := &cuenta.Handler{
		DB:        a.db,
		Auth:      a.auth,
		HTTP:      a.http,
		BaseURL:   a.baseURL,
		AccountID: a.accountID,
		APIToken:  a.apiToken,
	}
	mux.Handle("DELETE /cuenta", a.protect(http.HandlerFunc(ct.Delete)))





	return withCORS(mux)
}

// withCORS responde el preflight OPTIONS y permite que el navegador lea la API desde otro origen.
func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}





// protect exige el ID token de Firebase antes de ejecutar h.
func (a *api) protect(h http.Handler) http.Handler {
	return auth.Require(a.auth)(h)
}
