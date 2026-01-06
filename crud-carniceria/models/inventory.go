package models

import "time"

// Inventory - Representa el stock/inventario de un producto en una sucursal específica
// Cada registro indica cuántas unidades hay disponibles de un producto EN UNA SUCURSAL
// Es una relación de MUCHOS a MUCHOS entre productos y sucursales
// Ejemplo: Producto "Carne Molida" puede tener 50kg en Sucursal Centro y 30kg en Sucursal Norte
type Inventory struct {
	// IDInventario - ID único autogenerado por PostgreSQL con sequence
	// Es la clave primaria de la tabla inventario
	// Se mapea al campo "id_inventario" del JSON
	IDInventario int `json:"id_inventario"`

	// IDSucursal - Referencia a la sucursal donde está este inventario
	// FOREIGN KEY → sucursales.id_sucursal, NOT NULL
	// Indica en QUÉ sucursal está este stock
	// Se mapea al campo "id_sucursal" del JSON
	IDSucursal int `json:"id_sucursal"`

	// IDProducto - Referencia al producto del cual estamos guardando el stock
	// FOREIGN KEY → productos.id_producto, NOT NULL
	// Indica QUÉ producto es
	// Esto significa que NO podemos eliminar un producto si tiene inventario asociado
	// (Es la FK que vimos en el error cuando intentamos hacer DELETE!)
	// Se mapea al campo "id_producto" del JSON
	IDProducto int `json:"id_producto"`

	// CantidadPrincipal - Cantidad actual en unidad principal del producto
	// numeric(12,3), NULLABLE, DEFAULT 0
	// Permite hasta 3 decimales: 50.500 kg
	// Ejemplo: 50.5 kg de carne, 100.000 unidades de chorizos
	// Se incrementa con compras/entradas y se decrementa con ventas
	// RENOMBRADO desde "cantidad" en migración 001
	// Se mapea al campo "cantidad_principal" del JSON
	CantidadPrincipal *float64 `json:"cantidad_principal"` // nullable con puntero

	// CantidadSecundaria - Cantidad en unidad secundaria (si producto tiene dual unit)
	// numeric(12,3), NULLABLE
	// Solo se usa si el producto tiene unidad dual configurada
	// Ejemplo: 90 piezas cuando la unidad principal es kg
	// NULL si el producto no tiene unidad secundaria
	// AGREGADO en migración 001
	// Se mapea al campo "cantidad_secundaria" del JSON
	CantidadSecundaria *float64 `json:"cantidad_secundaria"` // nullable con puntero

	// FechaActualizacion - Última vez que se modificó el stock
	// timestamp, NULLABLE, DEFAULT CURRENT_TIMESTAMP
	// Se actualiza automáticamente cuando hacemos una venta, compra o movimiento
	// Útil para auditoría y control
	// Se mapea al campo "fecha_actualizacion" del JSON
	FechaActualizacion *time.Time `json:"fecha_actualizacion"` // nullable con puntero
}

// ============================================================================
// FUNCIONES HELPER PARA DETECCIÓN DE DISCREPANCIAS
// ============================================================================

// DiscrepanciaInventario - Información sobre discrepancia entre cantidades dual
type DiscrepanciaInventario struct {
	TieneDiscrepancia    bool    `json:"tiene_discrepancia"`
	FactorEsperado       float64 `json:"factor_esperado"`
	FactorReal           float64 `json:"factor_real"`
	PorcentajeDiferencia float64 `json:"porcentaje_diferencia"`
	Mensaje              string  `json:"mensaje"`
}

// CalcularDiscrepancia - Detecta discrepancias entre peso y piezas
// Compara el factor real (cantidad_secundaria / cantidad_principal)
// con el factor esperado del producto
// Retorna nil si no es aplicable o no hay discrepancia significativa
func CalcularDiscrepancia(inv *Inventory, producto *Product) *DiscrepanciaInventario {
	// Solo aplicable a productos con unidad dual
	if !producto.HasDualUnit() {
		return nil
	}

	// Ambas cantidades deben existir
	if inv.CantidadPrincipal == nil || inv.CantidadSecundaria == nil {
		return nil
	}

	// Evitar división por cero
	if *inv.CantidadPrincipal == 0 {
		return nil
	}

	// Calcular factor real: cuántas unidades secundarias hay por unidad principal
	// Ejemplo: 90 piezas / 20 kg = 4.5 piezas/kg
	factorReal := *inv.CantidadSecundaria / *inv.CantidadPrincipal
	factorEsperado := *producto.FactorConversion

	// Calcular diferencia porcentual
	// Positivo = hay más piezas de lo esperado
	// Negativo = hay menos piezas de lo esperado
	diferencia := ((factorReal - factorEsperado) / factorEsperado) * 100

	// Determinar umbral según si es aproximado o exacto
	umbral := 10.0 // 10% para productos aproximados
	if producto.ConversionEsAproximada != nil && !*producto.ConversionEsAproximada {
		umbral = 5.0 // 5% para productos exactos
	}

	// Verificar si supera el umbral
	tieneDiscrepancia := diferencia > umbral || diferencia < -umbral

	// Generar mensaje descriptivo
	mensaje := ""
	if tieneDiscrepancia {
		if diferencia > 0 {
			mensaje = "Hay más piezas de lo esperado (posible error de conteo o corte más pequeño)"
		} else {
			mensaje = "Hay menos piezas de lo esperado (posible merma, robo o corte más grande)"
		}
	}

	return &DiscrepanciaInventario{
		TieneDiscrepancia:    tieneDiscrepancia,
		FactorEsperado:       factorEsperado,
		FactorReal:           factorReal,
		PorcentajeDiferencia: diferencia,
		Mensaje:              mensaje,
	}
}
