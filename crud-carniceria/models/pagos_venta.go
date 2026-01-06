package models

import "time"

// PagoVenta - Representa un pago recibido por una venta en la base de datos
// Una venta puede tener MÚLTIPLES pagos (pago mixto)
// Ejemplo: Venta de $500 pagada con $300 efectivo + $200 tarjeta = 2 registros de pago
// Esto permite dividir el pago en diferentes medios
type PagoVenta struct {
	// IDPago - ID único autogenerado por PostgreSQL con sequence
	// Es la clave primaria de la tabla pagos_venta
	// Se mapea al campo "id_pago" del JSON
	IDPago int `json:"id_pago"`

	// IDVenta - Referencia a la venta que se está pagando
	// FOREIGN KEY → ventas.id_venta, NOT NULL
	// Todos los pagos con el mismo id_venta corresponden a la misma venta
	// Se mapea al campo "id_venta" del JSON
	IDVenta int `json:"id_venta"`

	// IDMedioPago - Referencia al medio de pago utilizado
	// FOREIGN KEY → medios_pago.id_medio_pago, NOT NULL
	// Indica CON QUÉ pagó el cliente (efectivo, tarjeta, etc.)
	// Se mapea al campo "id_medio_pago" del JSON
	IDMedioPago int `json:"id_medio_pago"`

	// Monto - Cantidad de dinero pagada con este medio
	// numeric(12,2), NOT NULL
	// Ejemplo: 300.00 pesos
	// La suma de todos los montos de pagos_venta debe igualar venta.total
	// Se mapea al campo "monto" del JSON
	Monto float64 `json:"monto"`

	// CreatedAt - Fecha y hora de creación del registro
	// timestamp, NULLABLE, DEFAULT CURRENT_TIMESTAMP
	// PostgreSQL lo genera automáticamente
	// Indica cuándo se registró este pago
	// Se mapea al campo "created_at" del JSON
	CreatedAt *time.Time `json:"created_at"` // nullable con puntero
}
