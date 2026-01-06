package models

import "time"

// Usuario - Representa un usuario del sistema en la base de datos
// Los usuarios son las personas que trabajan en la carnicería y usan el sistema
// Ejemplo: vendedores, cajeros, administradores, gerentes
// Cada usuario pertenece a UNA sucursal y tiene un rol específico
type Usuario struct {
	// IDUsuario - ID único autogenerado por PostgreSQL con sequence
	// Es la clave primaria de la tabla usuarios
	// Se mapea al campo "id_usuario" del JSON
	IDUsuario int `json:"id_usuario"`

	// IDSucursal - Referencia a la sucursal donde trabaja este usuario
	// FOREIGN KEY → sucursales.id_sucursal, NOT NULL
	// Un usuario pertenece a UNA sucursal específica
	// Se mapea al campo "id_sucursal" del JSON
	IDSucursal int `json:"id_sucursal"`

	// Username - Nombre de usuario para login (único)
	// varchar(50), NOT NULL
	// Ejemplo: "juan.perez", "admin", "vendedor01"
	// Se usa para iniciar sesión en el sistema
	// Se mapea al campo "username" del JSON
	Username string `json:"username"`

	// PasswordHash - Contraseña hasheada (NUNCA se guarda en texto plano)
	// varchar(255), NOT NULL
	// Es el hash de la contraseña usando bcrypt, SHA256, etc.
	// Ejemplo: "$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy"
	// IMPORTANTE: NUNCA devolver este campo en las respuestas JSON
	// Se mapea al campo "password_hash" del JSON
	PasswordHash string `json:"password_hash,omitempty"` // omitempty oculta si está vacío

	// Nombre - Nombre real/completo del usuario
	// varchar(100), NOT NULL
	// Ejemplo: "Juan Pérez Gómez", "María López"
	// Se muestra en la interfaz y reportes
	// Se mapea al campo "nombre" del JSON
	Nombre string `json:"nombre"`

	// Rol - Rol/puesto del usuario en el sistema (nullable)
	// varchar(20), NULLABLE, DEFAULT 'VENDEDOR'
	// Ejemplo: "VENDEDOR", "CAJERO", "ADMIN", "GERENTE"
	// Define qué permisos tiene el usuario
	// Se mapea al campo "rol" del JSON
	Rol *string `json:"rol"` // nullable con puntero

	// Activo - Indica si el usuario está activo o dado de baja (soft delete)
	// boolean, NULLABLE, DEFAULT true
	// true = usuario activo/puede usar el sistema
	// false = usuario desactivado/no puede iniciar sesión
	// Se mapea al campo "activo" del JSON
	Activo *bool `json:"activo"` // nullable con puntero

	// CreatedAt - Fecha y hora de creación del registro
	// timestamp, NULLABLE, DEFAULT CURRENT_TIMESTAMP
	// PostgreSQL lo genera automáticamente
	// Se mapea al campo "created_at" del JSON
	CreatedAt *time.Time `json:"created_at"` // nullable con puntero
}
