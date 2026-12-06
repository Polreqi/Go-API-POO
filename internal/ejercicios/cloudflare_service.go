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
const maxVideoSeconds = 3600

func (h *Handler) reserveUpload(ctx context.Context) (string, string, error) {
	endpoint := h.BaseURL + "/accounts/" + url.PathEscape(h.AccountID) + "/stream/direct_upload"
	body := strings.NewReader(fmt.Sprintf(`{"maxDurationSeconds":%d}`, maxVideoSeconds))
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, body)
	if err != nil {
		return "", "", err
	}
	req.Header.Set("Authorization", "Bearer "+h.APIToken)
	req.Header.Set("Content-Type", "application/json")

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
	if err := json.NewDecoder(res.Body).Decode(&parsed); err != nil {
		return "", "", err
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 || !parsed.Success || parsed.Result.UID == "" || parsed.Result.UploadURL == "" {
		msg := res.Status
		if len(parsed.Errors) > 0 && parsed.Errors[0].Message != "" {
			msg = parsed.Errors[0].Message
		}
		return "", "", fmt.Errorf("cloudflare: %s", msg)
	}
	return parsed.Result.UID, parsed.Result.UploadURL, nil
}

// cancelUpload borra la reserva si la fila no se pudo guardar.
func (h *Handler) cancelUpload(videoID string) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	endpoint := h.BaseURL + "/accounts/" + url.PathEscape(h.AccountID) + "/stream/" + url.PathEscape(videoID)
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, endpoint, nil)
	if err != nil {
		log.Printf("cancelar video %s: %v", videoID, err)
		return
	}
	req.Header.Set("Authorization", "Bearer "+h.APIToken)
	res, err := h.HTTP.Do(req)
	if err != nil {
		log.Printf("cancelar video %s: %v", videoID, err)
		return
	}
	res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		log.Printf("cancelar video %s: %s", videoID, res.Status)
	}
}
