package models

import "time"

// MovimientoInventario - Representa un movimiento de inventario (entrada/salida) en la base de datos
// Cada registro es una transacción que modifica el stock de un producto en una sucursal
// Ejemplo: Entrada de 50kg de carne, Salida de 10kg por venta, Ajuste por merma
// Es un historial/auditoría de TODOS los cambios al inventario
type MovimientoInventario struct {
	// IDMovimiento - ID único autogenerado por PostgreSQL con sequence
	// Es la clave primaria de la tabla movimientos_inventario
	// Se mapea al campo "id_movimiento" del JSON
	IDMovimiento int `json:"id_movimiento"`

	// IDSucursal - Referencia a la sucursal donde ocurrió el movimiento
	// FOREIGN KEY → sucursales.id_sucursal, NOT NULL
	// Indica en QUÉ sucursal se hizo este movimiento
	// Se mapea al campo "id_sucursal" del JSON
	IDSucursal int `json:"id_sucursal"`

	// IDProducto - Referencia al producto que se movió
	// FOREIGN KEY → productos.id_producto, NOT NULL
	// Indica QUÉ producto fue afectado
	// Se mapea al campo "id_producto" del JSON
	IDProducto int `json:"id_producto"`

	// IDUsuario - Referencia al usuario que hizo el movimiento
	// FOREIGN KEY → usuarios.id_usuario, NOT NULL
	// Indica QUIÉN registró este movimiento (auditoría)
	// Ejemplo: vendedor que hizo la venta, gerente que hizo el ajuste
	// Se mapea al campo "id_usuario" del JSON
	IDUsuario int `json:"id_usuario"`

	// Tipo - Tipo de movimiento realizado
	// varchar(20), NOT NULL
	// Valores comunes:
	// - "ENTRADA" = llegó producto (compra a proveedor)
	// - "SALIDA" = salió producto (venta a cliente)
	// - "AJUSTE" = corrección de inventario (merma, robo, error de conteo)
	// - "TRASPASO" = movimiento entre sucursales
	// Se mapea al campo "tipo" del JSON
	Tipo string `json:"tipo"`

	// CantidadPrincipal - Cantidad del movimiento en unidad principal
	// numeric(12,3), NOT NULL
	// Permite hasta 3 decimales: 50.500 kg
	// Positivo = aumenta el inventario (entrada)
	// Negativo = disminuye el inventario (salida)
	// Ejemplo: +50.5 para entrada, -10.0 para salida
	// RENOMBRADO desde "cantidad" en migración 001
	// Se mapea al campo "cantidad_principal" del JSON
	CantidadPrincipal float64 `json:"cantidad_principal"`

	// CantidadSecundaria - Cantidad movida en unidad secundaria (si aplica)
	// numeric(12,3), NULLABLE
	// Solo se usa si el producto tiene unidad dual
	// Ejemplo: 90 piezas cuando se mueven 20 kg
	// NULL si el producto no tiene unidad secundaria o si solo se afecta una unidad
	// AGREGADO en migración 001
	// Se mapea al campo "cantidad_secundaria" del JSON
	CantidadSecundaria *float64 `json:"cantidad_secundaria"` // nullable con puntero

	// UnidadAfectada - Indica qué unidad fue afectada por el movimiento
	// varchar(20), NOT NULL, DEFAULT 'PRINCIPAL'
	// Valores posibles:
	// - "PRINCIPAL" = solo afecta cantidad principal (movimiento normal)
	// - "SECUNDARIA" = solo afecta cantidad secundaria (merma de piezas específica)
	// - "AMBAS" = afecta ambas cantidades (entrada de mercancía, venta)
	// Útil para distinguir mermas que solo afectan piezas vs peso
	// AGREGADO en migración 001
	// Se mapea al campo "unidad_afectada" del JSON
	UnidadAfectada string `json:"unidad_afectada"`

	// Observaciones - Notas adicionales sobre el movimiento (nullable)
	// text, NULLABLE
	// Ejemplo: "Compra a proveedor Don Pedro", "Merma por mal estado", "Ajuste de inventario"
	// Se mapea al campo "observaciones" del JSON
	Observaciones *string `json:"observaciones"` // nullable con puntero

	// FechaMovimiento - Fecha y hora en que ocurrió el movimiento
	// timestamp, NULLABLE, DEFAULT CURRENT_TIMESTAMP
	// PostgreSQL lo genera automáticamente
	// Se mapea al campo "fecha_movimiento" del JSON
	FechaMovimiento *time.Time `json:"fecha_movimiento"` // nullable con puntero
}
