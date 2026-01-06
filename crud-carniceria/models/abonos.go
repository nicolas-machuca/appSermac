package models

import "time"

// Abono - Representa un abono/pago a cuenta de un cliente en la base de datos
// Los abonos son pagos parciales que los clientes hacen para reducir su deuda (saldo_pendiente)
// Se usa cuando un cliente tiene compras a crédito y va pagando de a poco
// Ejemplo: Cliente debe $1000, hace un abono de $300, ahora debe $700
type Abono struct {
	// IDAbono - ID único autogenerado por PostgreSQL con sequence
	// Es la clave primaria de la tabla abonos
	// Se mapea al campo "id_abono" del JSON
	IDAbono int `json:"id_abono"`

	// IDCliente - Referencia al cliente que está haciendo el abono
	// FOREIGN KEY → clientes.id_cliente, NOT NULL
	// Indica QUIÉN está pagando su deuda
	// Se mapea al campo "id_cliente" del JSON
	IDCliente int `json:"id_cliente"`

	// IDUsuario - Referencia al usuario que registró el abono
	// FOREIGN KEY → usuarios.id_usuario, NOT NULL
	// Indica QUIÉN recibió/registró este pago (cajero/vendedor)
	// Útil para auditoría y control de caja
	// Se mapea al campo "id_usuario" del JSON
	IDUsuario int `json:"id_usuario"`

	// IDMedioPago - Referencia al medio de pago utilizado
	// FOREIGN KEY → medios_pago.id_medio_pago, NOT NULL
	// Indica CON QUÉ pagó el cliente (efectivo, tarjeta, etc.)
	// Se mapea al campo "id_medio_pago" del JSON
	IDMedioPago int `json:"id_medio_pago"`

	// Monto - Cantidad de dinero abonada
	// numeric(12,2), NOT NULL
	// Ejemplo: 300.00 pesos
	// Este monto se resta del saldo_pendiente del cliente
	// Se mapea al campo "monto" del JSON
	Monto float64 `json:"monto"`

	// Observaciones - Notas adicionales sobre el abono (nullable)
	// text, NULLABLE
	// Ejemplo: "Abono parcial", "Pago de factura 1234", "Cliente pagó en efectivo"
	// Se mapea al campo "observaciones" del JSON
	Observaciones *string `json:"observaciones"` // nullable con puntero

	// FechaAbono - Fecha y hora en que se realizó el abono
	// timestamp, NULLABLE, DEFAULT CURRENT_TIMESTAMP
	// PostgreSQL lo genera automáticamente
	// Se mapea al campo "fecha_abono" del JSON
	FechaAbono *time.Time `json:"fecha_abono"` // nullable con puntero
}
