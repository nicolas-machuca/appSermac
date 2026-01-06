package models

// MedioPago - Representa un medio/forma de pago en la base de datos
// Define las diferentes formas en que los clientes pueden pagar
// Ejemplo: "Efectivo", "Tarjeta de Débito", "Tarjeta de Crédito", "Transferencia"
// Se usa en ventas y abonos para registrar cómo pagó el cliente
type MedioPago struct {
	// IDMedioPago - ID único autogenerado por PostgreSQL con sequence
	// Es la clave primaria de la tabla medios_pago
	// Se mapea al campo "id_medio_pago" del JSON
	IDMedioPago int `json:"id_medio_pago"`

	// Codigo - Código corto único del medio de pago
	// varchar(20), NOT NULL
	// Ejemplo: "EFECTIVO", "TARJ-DEB", "TARJ-CRED", "TRANSF"
	// Útil para referencias rápidas en código
	// Se mapea al campo "codigo" del JSON
	Codigo string `json:"codigo"`

	// Nombre - Nombre descriptivo del medio de pago
	// varchar(50), NOT NULL
	// Ejemplo: "Efectivo", "Tarjeta de Débito", "Tarjeta de Crédito", "Transferencia Bancaria"
	// Es lo que se muestra al usuario
	// Se mapea al campo "nombre" del JSON
	Nombre string `json:"nombre"`

	// Activo - Indica si este medio de pago está disponible (soft delete)
	// boolean, NULLABLE, DEFAULT true
	// true = disponible para usar, false = desactivado
	// Ejemplo: desactivar "Cheques" si ya no se aceptan
	// Se mapea al campo "activo" del JSON
	Activo *bool `json:"activo"` // nullable con puntero
}
