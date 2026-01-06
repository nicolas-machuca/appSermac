package middleware

import (
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

// Obtener la clave secreta del JWT (debe ser la misma que en auth.go)
func getJWTSecret() []byte {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		secret = "carniceria-secret-key-change-in-production"
	}
	return []byte(secret)
}

// AuthMiddleware - Middleware para verificar el JWT token
// Verifica que el usuario esté autenticado
// Guarda los datos del usuario en el contexto de Gin para que estén disponibles en los controllers
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Obtener el header Authorization
		authHeader := c.GetHeader("Authorization")

		// Verificar que exista el header
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header required"})
			c.Abort()
			return
		}

		// Verificar formato: "Bearer <token>"
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid authorization header format. Use: Bearer <token>"})
			c.Abort()
			return
		}

		tokenString := parts[1]

		// Parsear y validar el token
		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			// Verificar que el método de firma sea HMAC
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, jwt.ErrSignatureInvalid
			}
			return getJWTSecret(), nil
		})

		// Error al parsear el token
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
			c.Abort()
			return
		}

		// Verificar que el token sea válido
		if !token.Valid {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
			c.Abort()
			return
		}

		// Extraer los claims
		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token claims"})
			c.Abort()
			return
		}

		// Guardar los datos del usuario en el contexto
		// Estos datos estarán disponibles en los controllers usando c.Get()
		if idUsuario, ok := claims["id_usuario"].(float64); ok {
			c.Set("usuario_id", int(idUsuario))
		}
		if username, ok := claims["username"].(string); ok {
			c.Set("usuario_username", username)
		}
		if rol, ok := claims["rol"].(string); ok {
			c.Set("usuario_rol", rol)
		}
		if idSucursal, ok := claims["id_sucursal"].(float64); ok {
			c.Set("usuario_sucursal", int(idSucursal))
		}

		// Continuar con el siguiente handler
		c.Next()
	}
}

// RequireRole - Middleware para verificar que el usuario tenga un rol específico
// Uso: router.GET("/admin-only", middleware.RequireRole("ADMIN"), controller.Function)
func RequireRole(allowedRoles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Obtener el rol del usuario desde el contexto (lo puso AuthMiddleware)
		userRol, exists := c.Get("usuario_rol")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			c.Abort()
			return
		}

		// Verificar si el rol del usuario está en la lista de roles permitidos
		rolStr, ok := userRol.(string)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid role"})
			c.Abort()
			return
		}

		// Verificar si el rol está permitido
		for _, allowedRole := range allowedRoles {
			if rolStr == allowedRole {
				// Rol permitido, continuar
				c.Next()
				return
			}
		}

		// Rol no permitido
		c.JSON(http.StatusForbidden, gin.H{"error": "Access forbidden. Required role: " + strings.Join(allowedRoles, " or ")})
		c.Abort()
	}
}

// RequireSameSucursal - Middleware para verificar que el usuario pertenezca a la misma sucursal
// Útil para operaciones que solo deben permitirse en la propia sucursal
func RequireSameSucursal() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Obtener la sucursal del usuario desde el contexto
		userSucursal, exists := c.Get("usuario_sucursal")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			c.Abort()
			return
		}

		// Obtener la sucursal del recurso desde los parámetros o query
		// Esto se puede adaptar según la lógica de negocio
		// Por ejemplo, obtener id_sucursal desde el query param
		sucursalParam := c.Query("id_sucursal")
		if sucursalParam != "" {
			// Comparar sucursales
			userSucursalInt, ok := userSucursal.(int)
			if !ok || sucursalParam != string(rune(userSucursalInt)) {
				c.JSON(http.StatusForbidden, gin.H{"error": "Access forbidden. You can only access data from your own sucursal"})
				c.Abort()
				return
			}
		}

		// Continuar
		c.Next()
	}
}
