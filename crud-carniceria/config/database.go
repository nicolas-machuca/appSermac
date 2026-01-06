package config

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "github.com/jackc/pgx/v5/stdlib"
)

var DB *sql.DB

// ConnectDatabase - Conecta a la base de datos PostgreSQL usando variables de entorno
func ConnectDatabase() {
	var err error

	// Construir DSN desde variables de entorno
	dbHost := getEnv("DB_HOST", "localhost")
	dbPort := getEnv("DB_PORT", "5432")
	dbUser := getEnv("DB_USER", "postgres")
	dbPassword := getEnv("DB_PASSWORD", "1234")
	dbName := getEnv("DB_NAME", "TEST1")

	// Formato: postgres://usuario:password@host:puerto/database
	dsn := fmt.Sprintf("postgres://%s:%s@%s:%s/%s",
		dbUser, dbPassword, dbHost, dbPort, dbName)

	DB, err = sql.Open("pgx", dsn)
	if err != nil {
		log.Fatalf("Could not connect to the database: %v", err)
	}

	// Verificar que la conexión funcione
	err = DB.Ping()
	if err != nil {
		log.Fatalf("Could not ping database: %v", err)
	}

	// Configurar pool de conexiones
	DB.SetMaxOpenConns(25)                 // Máximo 25 conexiones abiertas
	DB.SetMaxIdleConns(5)                  // Máximo 5 conexiones idle
	DB.SetConnMaxLifetime(5 * 60 * 1000)   // 5 minutos de vida máxima

	fmt.Printf("Database connected successfully! (Host: %s, DB: %s)\n", dbHost, dbName)
}

// getEnv - Helper para obtener variable de entorno con valor por defecto
func getEnv(key string, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}
