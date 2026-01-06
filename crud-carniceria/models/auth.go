package models

// LoginRequest - Request para autenticación
type LoginRequest struct {
	Username string `json:"username"` // Username del usuario
	Password string `json:"password"` // Contraseña en texto plano
}

// LoginResponse - Response del login exitoso
type LoginResponse struct {
	Token     string       `json:"token"`      // JWT token
	Usuario   UsuarioInfo  `json:"usuario"`    // Información del usuario (sin password)
	Message   string       `json:"message"`    // Mensaje de éxito
	ExpiresAt int64        `json:"expires_at"` // Timestamp de expiración del token
}

// UsuarioInfo ya está definido en enriched_responses.go
// No necesitamos redefinirlo aquí

// JWTClaims - Claims personalizados para el JWT
type JWTClaims struct {
	IDUsuario  int    `json:"id_usuario"`
	Username   string `json:"username"`
	Rol        string `json:"rol"`
	IDSucursal int    `json:"id_sucursal"`
}
