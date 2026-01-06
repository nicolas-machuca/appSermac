package models

import "time"

// Sale - Representa una venta/orden en la base de datos
// Es la transacción principal cuando un cliente compra productos
// Cada venta puede tener múltiples productos (detalles_venta) y múltiples pagos (pagos_venta)
type Sale struct {
	// IDVenta - ID único autogenerado por PostgreSQL con sequence
	// Es la clave primaria de la tabla ventas
	// Se mapea al campo "id_venta" del JSON
	IDVenta int `json:"id_venta"`

	// IDSucursal - Referencia a la sucursal donde se realizó la venta
	// FOREIGN KEY → sucursales.id_sucursal, NOT NULL
	// Indica en QUÉ sucursal se hizo esta venta
	// Se mapea al campo "id_sucursal" del JSON
	IDSucursal int `json:"id_sucursal"`

	// IDCliente - Referencia al cliente que realizó la compra (nullable)
	// FOREIGN KEY → clientes.id_cliente, NULLABLE
	// Puede ser NULL si es una venta a cliente anónimo (sin registrar)
	// Se mapea al campo "id_cliente" del JSON
	IDCliente *int `json:"id_cliente"` // nullable con puntero

	// IDUsuario - Referencia al usuario/vendedor que registró la venta
	// FOREIGN KEY → usuarios.id_usuario, NOT NULL
	// Indica QUIÉN hizo la venta (vendedor/cajero)
	// Útil para comisiones y auditoría
	// Se mapea al campo "id_usuario" del JSON
	IDUsuario int `json:"id_usuario"`

	// NumeroBoleta - Número único de boleta/ticket/factura
	// bigint, NOT NULL
	// Ejemplo: 1001, 1002, 1003...
	// Es el número que se imprime en el ticket para el cliente
	// Diferente de id_venta (puede tener formato especial)
	// Se mapea al campo "numero_boleta" del JSON
	NumeroBoleta int64 `json:"numero_boleta"`

	// Subtotal - Suma de todos los productos sin descuento (nullable)
	// numeric(12,2), NULLABLE, DEFAULT 0
	// Es la suma de todos los subtotales de detalle_ventas
	// Ejemplo: 500.00 pesos
	// Se mapea al campo "subtotal" del JSON
	Subtotal *float64 `json:"subtotal"` // nullable con puntero

	// Descuento - Monto de descuento aplicado a la venta (nullable)
	// numeric(12,2), NULLABLE, DEFAULT 0
	// Ejemplo: 50.00 pesos (10% de descuento)
	// Se resta del subtotal para calcular el total
	// Se mapea al campo "descuento" del JSON
	Descuento *float64 `json:"descuento"` // nullable con puntero

	// Total - Monto final a pagar (subtotal - descuento)
	// numeric(12,2), NOT NULL
	// Ejemplo: 450.00 pesos
	// Es el valor que debe pagar el cliente
	// Se mapea al campo "total" del JSON
	Total float64 `json:"total"`

	// TipoVenta - Tipo de venta: "CONTADO" o "CREDITO" (nullable)
	// varchar(20), NULLABLE, DEFAULT 'CONTADO'
	// CONTADO = pago inmediato en efectivo/tarjeta
	// CREDITO = venta fiada, se paga después
	// Se mapea al campo "tipo_venta" del JSON
	TipoVenta *string `json:"tipo_venta"` // nullable con puntero

	// Estado - Estado actual de la venta (nullable)
	// varchar(20), NULLABLE, DEFAULT 'COMPLETADA'
	// Valores comunes:
	// - "COMPLETADA" = venta finalizada y cobrada
	// - "PENDIENTE" = venta en proceso (carrito)
	// - "CANCELADA" = venta anulada
	// Se mapea al campo "estado" del JSON
	Estado *string `json:"estado"` // nullable con puntero

	// FechaVenta - Fecha y hora exacta en que se realizó la venta
	// timestamp, NULLABLE, DEFAULT CURRENT_TIMESTAMP
	// Se registra automáticamente con NOW() al crear la venta
	// Útil para reportes de ventas diarias, mensuales, etc.
	// Se mapea al campo "fecha_venta" del JSON
	FechaVenta *time.Time `json:"fecha_venta"` // nullable con puntero

	// CreatedAt - Fecha y hora de creación del registro
	// timestamp, NULLABLE, DEFAULT CURRENT_TIMESTAMP
	// PostgreSQL lo genera automáticamente
	// Se mapea al campo "created_at" del JSON
	CreatedAt *time.Time `json:"created_at"` // nullable con puntero
}
