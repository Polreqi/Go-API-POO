package ejercicios

import (
	"errors"
	"strings"
	"unicode/utf8"
)

// Ejercicio es una fila de la tabla ejercicios.
// ID y VideoID se completan después: el id lo genera SQLite y el videoId Cloudflare.
type Ejercicio struct {
	ID        string `json:"id"`
	Nombre    string `json:"nombre"`
	VideoID   string `json:"videoId"`
	OwnerID   string `json:"ownerId"`
	Compartir int    `json:"compartir"`
}

// NewEjercicio valida los campos que ya se conocen al recibir el POST.
func NewEjercicio(nombre, ownerID string, compartir int) (Ejercicio, error) {
	ej := Ejercicio{
		Nombre:    strings.TrimSpace(nombre),
		OwnerID:   ownerID,
		Compartir: compartir,
	}
	if err := ej.validate(); err != nil {
		return Ejercicio{}, err
	}
	return ej, nil
}

// AsignarVideo guarda el uid devuelto por Cloudflare.
func (e Ejercicio) AsignarVideo(videoID string) (Ejercicio, error) {
	if videoID == "" {
		return Ejercicio{}, errors.New("videoId es obligatorio")
	}
	e.VideoID = videoID
	return e, nil
}

func (e Ejercicio) validate() error {
	if e.Nombre == "" {
		return errors.New("nombre es obligatorio")
	}
	if utf8.RuneCountInString(e.Nombre) > 35 {
		return errors.New("nombre admite hasta 35 caracteres")
	}
	if e.OwnerID == "" {
		return errors.New("ownerId es obligatorio")
	}
	if e.Compartir != 0 && e.Compartir != 1 {
		return errors.New("compartir debe ser 0 o 1")
	}
	return nil
}
