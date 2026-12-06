// Package db abre SQLite y aplica el esquema al arrancar la API.
package db

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	// Driver para SQLite
	_ "modernc.org/sqlite"
)

// Open crea el archivo si no existe, comprueba la conexión y aplica schemaSQL.
func Open(path string) (*sql.DB, error) {

	// Crea el directorio donde se creará la BD.
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, fmt.Errorf("crear directorio: %w", err)
	}

	// Configuración de conexión a la BD (ejecuta PRAGMAs de SQLite para configurar la BD)
	dsn := "file:" + filepath.ToSlash(path) + "?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)"
	// Se conecta a BD con el Data Source Name previo. 'database' es un pool de conexiones.
	database, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("abrir: %w", err)
	}

	// Se limita el número de conexiones al mismo tiempo.
	database.SetMaxOpenConns(4)

	// Se conecta a BD para probar que funcione.
	if err := database.Ping(); err != nil {
		database.Close()
		return nil, fmt.Errorf("conectar: %w", err)
	}
	// Aplica el schema de la BD.
	if err := migrate(database); err != nil {
		database.Close()
		return nil, err
	}
	return database, nil
}

func migrate(database *sql.DB) error {
	schema := strings.TrimSpace(schemaSQL)
	if schema == "" {
		return nil
	}
	if _, err := database.Exec(schema); err != nil {
		return fmt.Errorf("esquema: %w", err)
	}
	return nil
}

// schemaSQL define las entidades de la BD.
// id: 32 caracteres hex aleatorios

/*
	Viene del cliente
	- ownerId (del JWT)

	Para creación:  'nombre' y 'compartir'
	Para actualización: 'nombre' y 'compartir' (no se actualiza video)
	Para eliminar: 'id'

	Para leer: JWT
*/
const schemaSQL = `
CREATE TABLE IF NOT EXISTS ejercicios (
	id TEXT PRIMARY KEY DEFAULT (lower(hex(randomblob(16)))) NOT NULL,
	nombre TEXT NOT NULL CHECK (length(nombre) <= 35),
	videoId TEXT NOT NULL,
	ownerId TEXT NOT NULL,
	compartir INTEGER NOT NULL DEFAULT 0 CHECK (compartir IN (0, 1))
);`
