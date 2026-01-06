package models

import "time"

// Sucursal - Representa una sucursal/tienda en la base de datos
// Las sucursales son las diferentes ubicaciones físicas donde opera la carnicería
// Ejemplo: "Sucursal Centro", "Sucursal Norte", "Casa Matriz"
// Cada sucursal tiene su propio inventario, usuarios y ventas
type Sucursal struct {
	// IDSucursal - ID único autogenerado por PostgreSQL con sequence
	// Es la clave primaria de la tabla sucursales
	// Se mapea al campo "id_sucursal" del JSON
	IDSucursal int `json:"id_sucursal"`

	// Codigo - Código único identificador de la sucursal
	// varchar(20), NOT NULL
	// Ejemplo: "SUC-01", "CENTRO", "NORTE"
	// Útil para referencias rápidas y reportes
	// Se mapea al campo "codigo" del JSON
	Codigo string `json:"codigo"`

	// Nombre - Nombre descriptivo de la sucursal
	// varchar(100), NOT NULL
	// Ejemplo: "Carnicería El Buen Corte - Centro", "Sucursal Norte"
	// Se mapea al campo "nombre" del JSON
	Nombre string `json:"nombre"`

	// Direccion - Dirección física de la sucursal (nullable)
	// varchar(200), NULLABLE
	// Ejemplo: "Av. Revolución 123, Col. Centro, C.P. 01000"
	// Se mapea al campo "direccion" del JSON
	Direccion *string `json:"direccion"` // nullable con puntero

	// Telefono - Número de teléfono de contacto de la sucursal (nullable)
	// varchar(20), NULLABLE
	// Ejemplo: "555-1234" o "+52 55 1234 5678"
	// Se mapea al campo "telefono" del JSON
	Telefono *string `json:"telefono"` // nullable con puntero

	// Activa - Indica si la sucursal está operando o ha cerrado (soft delete)
	// boolean, NULLABLE, DEFAULT true
	// true = sucursal activa/abierta, false = sucursal cerrada/eliminada
	// Permite hacer soft delete y mantener historial de sucursales antiguas
	// Se mapea al campo "activa" del JSON
	Activa *bool `json:"activa"` // nullable con puntero

	// CreatedAt - Fecha y hora de creación del registro
	// timestamp, NULLABLE, DEFAULT CURRENT_TIMESTAMP
	// PostgreSQL lo genera automáticamente
	// Se mapea al campo "created_at" del JSON
	CreatedAt *time.Time `json:"created_at"` // nullable con puntero
}
