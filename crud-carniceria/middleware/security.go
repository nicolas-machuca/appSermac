package middleware

import (
	"net/http"
	"os"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/ulule/limiter/v3"
	mgin "github.com/ulule/limiter/v3/drivers/middleware/gin"
	"github.com/ulule/limiter/v3/drivers/store/memory"
)

// SetupCORS - Configura CORS para permitir peticiones desde Angular
func SetupCORS() gin.HandlerFunc {
	// Obtener origen permitido desde variable de entorno
	// Por defecto permite localhost:4200 (Angular dev server)
	allowedOrigin := os.Getenv("CORS_ORIGIN")
	if allowedOrigin == "" {
		allowedOrigin = "http://localhost:4200"
	}

	config := cors.Config{
		AllowOrigins:     []string{allowedOrigin},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization", "Accept"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}

	return cors.New(config)
}

// SecurityHeaders - Agrega headers de seguridad HTTP
func SecurityHeaders() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Prevenir clickjacking
		c.Header("X-Frame-Options", "DENY")

		// Prevenir MIME-sniffing
		c.Header("X-Content-Type-Options", "nosniff")

		// Habilitar protección XSS en navegadores antiguos
		c.Header("X-XSS-Protection", "1; mode=block")

		// Política de referrer
		c.Header("Referrer-Policy", "strict-origin-when-cross-origin")

		// Content Security Policy básico
		c.Header("Content-Security-Policy", "default-src 'self'")

		// HSTS - Solo si estás usando HTTPS en producción
		// Descomenta la siguiente línea cuando estés en producción con HTTPS
		// c.Header("Strict-Transport-Security", "max-age=31536000; includeSubDomains")

		c.Next()
	}
}

// RateLimitLogin - Rate limiting específico para login (protección anti brute force)
// Límite: 5 intentos por minuto por IP
func RateLimitLogin() gin.HandlerFunc {
	// Configurar store en memoria
	store := memory.NewStore()

	// Límite: 5 peticiones por minuto
	rate := limiter.Rate{
		Period: 1 * time.Minute,
		Limit:  5,
	}

	// Crear instancia del limiter
	instance := limiter.New(store, rate)

	// Retornar middleware de Gin
	middleware := mgin.NewMiddleware(instance)

	return middleware
}

// RateLimitAPI - Rate limiting general para la API
// Límite: 100 peticiones por minuto por IP
func RateLimitAPI() gin.HandlerFunc {
	store := memory.NewStore()

	// Límite: 100 peticiones por minuto
	rate := limiter.Rate{
		Period: 1 * time.Minute,
		Limit:  100,
	}

	instance := limiter.New(store, rate)
	middleware := mgin.NewMiddleware(instance)

	return middleware
}

// RequestSizeLimit - Limita el tamaño de las peticiones (protección DoS)
// Por defecto: 10MB
func RequestSizeLimit() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Límite de 10MB (10 * 1024 * 1024 bytes)
		maxSize := int64(10 * 1024 * 1024)

		// Si hay Content-Length header, verificar tamaño
		if c.Request.ContentLength > maxSize {
			c.JSON(http.StatusRequestEntityTooLarge, gin.H{
				"error": "Request body too large. Maximum size is 10MB",
			})
			c.Abort()
			return
		}

		// Limitar el tamaño del body
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxSize)

		c.Next()
	}
}
