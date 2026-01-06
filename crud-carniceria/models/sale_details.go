package models

import "time"

// SaleDetail - Representa un producto individual dentro de una venta
// Cada venta puede tener múltiples productos, cada uno es un "detalle"
// Ejemplo: Venta #1 tiene 2kg de carne molida + 1kg de bistec = 2 detalles
// Tabla real: detalle_ventas (nombre en español)
type SaleDetail struct {
	// IDDetalle - ID único autogenerado por PostgreSQL con sequence
	// Es la clave primaria de la tabla detalle_ventas
	// Se mapea al campo "id_detalle" del JSON
	IDDetalle int `json:"id_detalle"`

	// IDVenta - Referencia a la venta a la que pertenece este detalle
	// FOREIGN KEY → ventas.id_venta, NOT NULL
	// Todos los detalles con el mismo id_venta pertenecen a la misma transacción
	// Se mapea al campo "id_venta" del JSON
	IDVenta int `json:"id_venta"`

	// IDProducto - Referencia al producto que se vendió
	// FOREIGN KEY → productos.id_producto, NOT NULL
	// Nos dice QUÉ producto se vendió en este detalle
	// Se mapea al campo "id_producto" del JSON
	IDProducto int `json:"id_producto"`

	// Cantidad - Cuántas unidades/kilos se vendieron de este producto
	// numeric(12,3), NOT NULL
	// Permite hasta 3 decimales: 2.500 kg
	// Ejemplo: 2.5 kg, 10.000 unidades
	// Depende de la unidad_medida del producto
	// Se mapea al campo "cantidad" del JSON
	Cantidad float64 `json:"cantidad"`

	// PrecioUnitario - Precio por unidad/kilo AL MOMENTO DE LA VENTA
	// numeric(12,2), NOT NULL
	// Es el precio_venta del producto EN ESE MOMENTO
	// Lo guardamos aquí porque el precio puede cambiar después
	// y necesitamos saber a qué precio se vendió originalmente
	// Ejemplo: 89.50 pesos por kg
	// Se mapea al campo "precio_unitario" del JSON
	PrecioUnitario float64 `json:"precio_unitario"`

	// Subtotal - Total de este producto en la venta
	// numeric(12,2), NOT NULL
	// Se calcula como: cantidad * precio_unitario
	// Ejemplo: 2.5 kg * 89.50 = 223.75 pesos
	// Se mapea al campo "subtotal" del JSON
	Subtotal float64 `json:"subtotal"`

	// UnidadVendida - Unidad en la que se realizó la venta (para productos dual)
	// varchar(10), NULLABLE
	// Indica si se vendió por unidad principal o secundaria
	// Ejemplo: "KG" si se vendió por peso, "PIEZAS" si se vendió por pieza
	// NULL para productos sin dual unit (se asume unidad principal)
	// AGREGADO en migración 001
	// Se mapea al campo "unidad_vendida" del JSON
	UnidadVendida *string `json:"unidad_vendida"` // nullable con puntero

	// CreatedAt - Fecha y hora de creación del registro
	// timestamp, NULLABLE, DEFAULT CURRENT_TIMESTAMP
	// PostgreSQL lo genera automáticamente
	// Se mapea al campo "created_at" del JSON
	CreatedAt *time.Time `json:"created_at"` // nullable con puntero
}
