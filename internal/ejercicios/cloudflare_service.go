package ejercicios

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Cloudflare exige un tope de duración al reservar una subida directa.
// 1 hora máximo.
const maxVideoSeconds = 3600

func (h *Handler) reserveUpload(ctx context.Context) (string, string, error) {
	// Prepara endpoint a Cloudflare
	endpoint := h.BaseURL + "/accounts/" + url.PathEscape(h.AccountID) + "/stream/direct_upload"
	
	// Prepara la request
	body := strings.NewReader(fmt.Sprintf(`{"maxDurationSeconds":%d}`, maxVideoSeconds))
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, body)
	if err != nil {
		return "", "", err
	}
	req.Header.Set("Authorization", "Bearer "+h.APIToken)
	req.Header.Set("Content-Type", "application/json")

	// Ejecuta la request
	res, err := h.HTTP.Do(req)
	if err != nil {
		return "", "", err
	}
	defer res.Body.Close()

	var parsed struct {
		Success bool `json:"success"`
		Result  struct {
			UID       string `json:"uid"`
			UploadURL string `json:"uploadURL"`
		} `json:"result"`
		Errors []struct {
			Message string `json:"message"`
		} `json:"errors"`
	}

	// Decodifica la respuesta
	if err := json.NewDecoder(res.Body).Decode(&parsed); err != nil {
		return "", "", err
	}
	
	// Error
	if res.StatusCode < 200 || res.StatusCode >= 300 || !parsed.Success || parsed.Result.UID == "" || parsed.Result.UploadURL == "" {
		msg := res.Status
		if len(parsed.Errors) > 0 && parsed.Errors[0].Message != "" {
			msg = parsed.Errors[0].Message
		}
		return "", "", fmt.Errorf("cloudflare: %s", msg)
	}


	// Éxito
	return parsed.Result.UID, parsed.Result.UploadURL, nil
}







// cancelUpload borra la reserva si la fila no se pudo guardar.
func (h *Handler) cancelUpload(videoID string) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := DeleteVideo(ctx, h.HTTP, h.BaseURL, h.AccountID, h.APIToken, videoID); err != nil {
		log.Printf("cancelar video %s: %v", videoID, err)
	}
}

// DeleteVideo borra un video de Cloudflare Stream.
// Un 404 se trata como éxito: el video ya no existe y se puede continuar.
func DeleteVideo(ctx context.Context, client *http.Client, baseURL, accountID, apiToken, videoID string) error {
	// Endpoint de Cloudflare
	endpoint := baseURL + "/accounts/" + url.PathEscape(accountID) + "/stream/" + url.PathEscape(videoID)
	
	// Prepara la solicitud
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, endpoint, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+apiToken)

	// Ejecuta la solicitud
	res, err := client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()


	// Éxito
	if res.StatusCode == http.StatusNotFound {
		return nil
	}

	// Error
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return fmt.Errorf("cloudflare: %s", res.Status)
	}

	// Éxito
	return nil
}
