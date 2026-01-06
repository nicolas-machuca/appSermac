package main

import (
	"crud-carniceria/config"
	"crud-carniceria/middleware"
	"crud-carniceria/routes"
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// ========================================
	// 1. CARGAR VARIABLES DE ENTORNO
	// ========================================
	// Cargar archivo .env (solo en desarrollo)
	// En producción, las variables de entorno se configuran directamente en el servidor
	err := godotenv.Load()
	if err != nil {
		log.Println("Warning: .env file not found. Using default/system environment variables")
	}

	// ========================================
	// 2. CONECTAR BASE DE DATOS
	// ========================================
	config.ConnectDatabase()

	// ========================================
	// 3. CONFIGURAR GIN
	// ========================================
	// Establecer modo (development/release)
	// En producción, configurar GIN_MODE=release en las variables de entorno
	mode := os.Getenv("GIN_MODE")
	if mode == "release" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.Default()

	// ========================================
	// 4. APLICAR MIDDLEWARES DE SEGURIDAD
	// ========================================
	// CORS - Permitir peticiones desde Angular
	r.Use(middleware.SetupCORS())

	// Security Headers
	r.Use(middleware.SecurityHeaders())

	// Request Size Limit (protección DoS)
	r.Use(middleware.RequestSizeLimit())

	// Rate Limiting General (100 peticiones/minuto por IP)
	r.Use(middleware.RateLimitAPI())

	// ========================================
	// 5. CONFIGURAR RUTAS
	// ========================================
	routes.SetupRoutes(r)

	// ========================================
	// 6. INICIAR SERVIDOR
	// ========================================
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Starting server on port %s...\n", port)
	r.Run(":" + port)
}
