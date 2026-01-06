package models

import "time"

// Customer - Representa un cliente en la base de datos
// Los clientes son las personas o negocios que compran en la carnicería
// Pueden comprar al contado o a crédito (sistema de fiado/cuenta corriente)
type Customer struct {
	// IDCliente - ID único autogenerado por PostgreSQL con sequence
	// Es la clave primaria de la tabla clientes
	// Se mapea al campo "id_cliente" del JSON
	IDCliente int `json:"id_cliente"`

	// RUT - RUT/DNI/RFC del cliente (nullable)
	// varchar(12), NULLABLE
	// Ejemplo: "12.345.678-9" (Chile), "CURP" (México)
	// Útil para facturación y control tributario
	// Se mapea al campo "rut" del JSON
	RUT *string `json:"rut"` // nullable con puntero

	// Nombre - Nombre completo del cliente o nombre del negocio
	// varchar(200), NOT NULL
	// Ejemplo: "Juan Pérez" o "Restaurante El Buen Sabor"
	// Se mapea al campo "nombre" del JSON
	Nombre string `json:"nombre"`

	// Telefono - Número de teléfono de contacto (nullable)
	// varchar(20), NULLABLE
	// Ejemplo: "555-1234" o "+52 55 1234 5678"
	// Útil para confirmar pedidos o avisar sobre promociones
	// Se mapea al campo "telefono" del JSON
	Telefono *string `json:"telefono"` // nullable con puntero

	// Email - Correo electrónico del cliente (nullable)
	// varchar(100), NULLABLE
	// Ejemplo: "juan@example.com"
	// Útil para enviar facturas electrónicas o promociones
	// Se mapea al campo "email" del JSON
	Email *string `json:"email"` // nullable con puntero

	// TieneCredito - Indica si el cliente puede comprar a crédito/fiado
	// boolean, NULLABLE, DEFAULT false
	// true = puede comprar a crédito, false = solo efectivo
	// Se mapea al campo "tiene_credito" del JSON
	TieneCredito *bool `json:"tiene_credito"` // nullable con puntero

	// LimiteCredito - Monto máximo que puede deber el cliente
	// numeric(12,2), NULLABLE, DEFAULT 0
	// Ejemplo: 5000.00 pesos
	// Si saldo_pendiente alcanza este límite, no puede comprar más a crédito
	// Se mapea al campo "limite_credito" del JSON
	LimiteCredito *float64 `json:"limite_credito"` // nullable con puntero

	// SaldoPendiente - Cuánto dinero debe actualmente el cliente
	// numeric(12,2), NULLABLE, DEFAULT 0
	// Ejemplo: 1250.50 pesos
	// Se incrementa con ventas a crédito, se decrementa con abonos
	// Se mapea al campo "saldo_pendiente" del JSON
	SaldoPendiente *float64 `json:"saldo_pendiente"` // nullable con puntero

	// Activo - Indica si el cliente está activo o ha sido eliminado (soft delete)
	// boolean, NULLABLE, DEFAULT true
	// true = cliente activo, false = cliente "eliminado"
	// Permite hacer soft delete: no borramos físicamente, solo marcamos como inactivo
	// Se mapea al campo "activo" del JSON
	Activo *bool `json:"activo"` // nullable con puntero

	// CreatedAt - Fecha y hora de creación del registro
	// timestamp, NULLABLE, DEFAULT CURRENT_TIMESTAMP
	// PostgreSQL lo genera automáticamente
	// Se mapea al campo "created_at" del JSON
	CreatedAt *time.Time `json:"created_at"` // nullable con puntero
}
