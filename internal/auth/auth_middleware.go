// Package auth valida el ID token de Firebase enviado por el cliente.
package auth

import (
	// crea nuevo contexto
	"context"
	// Para logs internos
	"log"
	// Maneja requests HTTP
	"net/http"
	// Para manipular strings
	"strings"

	// Firebase Auth
	fbauth "firebase.google.com/go/v4/auth"
)

// Struct privado usado como clave para el UID
type userIDKey struct{}

// Función pública.
// devuelve el uid guardado.
func UserID(ctx context.Context) (string, bool) {
	// Obtiene el UID desde el contexto
	uid, _ := ctx.Value(userIDKey{}).(string) // devuelve valor y un bool indicando que la conversión salió bien
	return uid, uid != ""
}

// WithUserID guarda el uid en el contexto para las pruebas.
func WithUserID(ctx context.Context, uid string) context.Context {
	return context.WithValue(ctx, userIDKey{}, uid)
}

// Require exige "Authorization: Bearer <jwt>".
// Si es válido, el handler siguiente lee el uid con UserID.
func Require(client *fbauth.Client) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		// 'next' es la función asociada a la ruta que se está ejecutando. Es 'h' en main.go.
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

			// Obtiene el JWT
			idToken := bearerToken(r.Header.Get("Authorization"))
			if idToken == "" {
				http.Error(w, "se requiere un token Bearer", http.StatusUnauthorized)
				return
			}
			// Valida el JWT
			token, err := client.VerifyIDToken(r.Context(), idToken)
			if err != nil || token == nil || token.UID == "" {
				log.Printf("token rechazado: %v", err)
				http.Error(w, "token inválido", http.StatusUnauthorized)
				return
			}

			// Nuevo contexto con el UID
			ctx := context.WithValue(r.Context(), userIDKey{}, token.UID)
			// Manda al siguiente handler la request con el nuevo contexto.
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func bearerToken(header string) string {
	scheme, token, ok := strings.Cut(strings.TrimSpace(header), " ")
	if !ok || !strings.EqualFold(scheme, "Bearer") {
		return ""
	}
	return strings.TrimSpace(token)
}
