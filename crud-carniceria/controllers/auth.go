package controllers

import (
	"crud-carniceria/config"
	"crud-carniceria/models"
	"database/sql"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

// Obtener la clave secreta del JWT desde variable de entorno
// Si no existe, usar una clave por defecto (SOLO PARA DESARROLLO)
func getJWTSecret() []byte {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		// ADVERTENCIA: En producción SIEMPRE usa una variable de entorno
		secret = "carniceria-secret-key-change-in-production"
	}
	return []byte(secret)
}

// Login - Autenticar usuario y generar JWT token
// POST /auth/login
// Body: {"username": "admin.matriz", "password": "admin123"}
func Login(c *gin.Context) {

	var loginReq models.LoginRequest

	// Parsear request
	if err := c.ShouldBindJSON(&loginReq); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Validaciones básicas
	if loginReq.Username == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Username is required"})
		return
	}
	if loginReq.Password == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Password is required"})
		return
	}

	// ========================================
	// 1. BUSCAR USUARIO EN LA BASE DE DATOS
	// ========================================
	var usuario models.Usuario
	query := `
		SELECT id_usuario, id_sucursal, username, password_hash, nombre, rol, activo
		FROM usuarios
		WHERE username = $1
	`

	err := config.DB.QueryRow(query, loginReq.Username).Scan(
		&usuario.IDUsuario,
		&usuario.IDSucursal,
		&usuario.Username,
		&usuario.PasswordHash,
		&usuario.Nombre,
		&usuario.Rol,
		&usuario.Activo,
	)

	// Usuario no encontrado
	if err == sql.ErrNoRows {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
		return
	}

	// Error de base de datos
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to authenticate"})
		return
	}

	// Verificar que el usuario esté activo
	if usuario.Activo != nil && !*usuario.Activo {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User account is inactive"})
		return
	}

	// ========================================
	// 2. VERIFICAR CONTRASEÑA CON BCRYPT
	// ========================================
	err = bcrypt.CompareHashAndPassword([]byte(usuario.PasswordHash), []byte(loginReq.Password))
	if err != nil {
		// Contraseña incorrecta
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
		return
	}

	// ========================================
	// 3. GENERAR JWT TOKEN
	// ========================================
	// Tiempo de expiración: 24 horas
	expirationTime := time.Now().Add(24 * time.Hour)

	// Obtener rol (con valor por defecto si es NULL)
	rol := "VENDEDOR"
	if usuario.Rol != nil {
		rol = *usuario.Rol
	}

	// Claims del token
	claims := jwt.MapClaims{
		"id_usuario":  usuario.IDUsuario,
		"username":    usuario.Username,
		"rol":         rol,
		"id_sucursal": usuario.IDSucursal,
		"exp":         expirationTime.Unix(), // Expiración
		"iat":         time.Now().Unix(),      // Issued at
	}

	// Crear token
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// Firmar token con la clave secreta
	tokenString, err := token.SignedString(getJWTSecret())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate token"})
		return
	}

	// ========================================
	// 4. RETORNAR TOKEN Y DATOS DEL USUARIO
	// ========================================
	response := models.LoginResponse{
		Token: tokenString,
		Usuario: models.UsuarioInfo{
			IDUsuario:  usuario.IDUsuario,
			Username:   usuario.Username,
			Nombre:     usuario.Nombre,
			Rol:        rol,
			IDSucursal: usuario.IDSucursal,
		},
		Message:   "Login successful",
		ExpiresAt: expirationTime.Unix(),
	}

	c.JSON(http.StatusOK, response)
}

// GetCurrentUser - Obtener información del usuario autenticado
// GET /auth/me
// Requiere token JWT en el header Authorization: Bearer <token>
func GetCurrentUser(c *gin.Context) {

	// Obtener datos del usuario desde el contexto (lo pone el middleware)
	usuarioID, exists := c.Get("usuario_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	// Buscar usuario en la base de datos
	var usuario models.Usuario
	query := `
		SELECT id_usuario, id_sucursal, username, nombre, rol, activo
		FROM usuarios
		WHERE id_usuario = $1
	`

	err := config.DB.QueryRow(query, usuarioID).Scan(
		&usuario.IDUsuario,
		&usuario.IDSucursal,
		&usuario.Username,
		&usuario.Nombre,
		&usuario.Rol,
		&usuario.Activo,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch user"})
		return
	}

	// Obtener rol
	rol := "VENDEDOR"
	if usuario.Rol != nil {
		rol = *usuario.Rol
	}

	// Retornar info del usuario (sin password)
	response := models.UsuarioInfo{
		IDUsuario:  usuario.IDUsuario,
		Username:   usuario.Username,
		Nombre:     usuario.Nombre,
		Rol:        rol,
		IDSucursal: usuario.IDSucursal,
	}

	c.JSON(http.StatusOK, response)
}
