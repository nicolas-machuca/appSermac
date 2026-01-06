package models

import "time"

// Product - Representa un producto en la base de datos
// Los productos son las carnes, embutidos, aves, etc. que se venden en la carnicería
// Cada producto pertenece a UNA categoría y puede estar en múltiples sucursales (inventario)
type Product struct {
	// IDProducto - ID único autogenerado por PostgreSQL con sequence
	// Es la clave primaria de la tabla productos
	// Se mapea al campo "id_producto" del JSON
	IDProducto int `json:"id_producto"`

	// Codigo - Código único del producto (SKU, código de barras, etc.)
	// varchar(50), NOT NULL
	// Ejemplo: "CARNE-001", "EMB-CHORIZO-500G"
	// Se mapea al campo "codigo" del JSON
	Codigo string `json:"codigo"`

	// Nombre - Nombre descriptivo del producto
	// varchar(200), NOT NULL
	// Ejemplo: "Carne Molida de Res", "Chorizo Parrillero 500g"
	// Se mapea al campo "nombre" del JSON
	Nombre string `json:"nombre"`

	// IDCategoria - Referencia a la categoría del producto
	// FOREIGN KEY → categorias.id_categoria, NOT NULL
	// Ejemplo: 1 = "Carnes Rojas", 2 = "Embutidos"
	// Se mapea al campo "id_categoria" del JSON
	IDCategoria int `json:"id_categoria"`

	// PrecioVenta - Precio de venta al público por unidad/kilo
	// numeric(12,2), NOT NULL, DEFAULT 0
	// Ejemplo: 89.50 (pesos por kg)
	// Se mapea al campo "precio_venta" del JSON
	PrecioVenta float64 `json:"precio_venta"`

	// PrecioCosto - Precio de costo/compra por unidad/kilo (nullable)
	// numeric(12,2), NULLABLE, DEFAULT 0
	// Ejemplo: 65.00 (lo que nos costó comprarlo)
	// Útil para calcular margen de ganancia
	// Se mapea al campo "precio_costo" del JSON
	PrecioCosto *float64 `json:"precio_costo"` // nullable con puntero

	// UnidadMedida - Unidad en la que se mide/vende el producto (nullable)
	// varchar(10), NULLABLE, DEFAULT 'KG'
	// Ejemplo: "KG", "UNIDAD", "GRAMOS"
	// Se mapea al campo "unidad_medida" del JSON
	UnidadMedida *string `json:"unidad_medida"` // nullable con puntero

	// StockMinimo - Cantidad mínima que debe haber en inventario (nullable)
	// numeric(12,3), NULLABLE, DEFAULT 0
	// Permite hasta 3 decimales: 10.500 kg
	// Sirve para alertas de reabastecimiento
	// Se mapea al campo "stock_minimo" del JSON
	StockMinimo *float64 `json:"stock_minimo"` // nullable con puntero

	// Activo - Indica si el producto está activo o eliminado (soft delete)
	// boolean, NULLABLE, DEFAULT true
	// true = producto activo, false = producto "eliminado"
	// Se mapea al campo "activo" del JSON
	Activo *bool `json:"activo"` // nullable con puntero

	// CreatedAt - Fecha y hora de creación del registro
	// timestamp, NULLABLE, DEFAULT CURRENT_TIMESTAMP
	// PostgreSQL lo genera automáticamente
	// Se mapea al campo "created_at" del JSON
	CreatedAt *time.Time `json:"created_at"` // nullable con puntero

	// UpdatedAt - Fecha y hora de la última actualización
	// timestamp, NULLABLE, DEFAULT CURRENT_TIMESTAMP
	// Se actualiza con NOW() en los UPDATE
	// Se mapea al campo "updated_at" del JSON
	UpdatedAt *time.Time `json:"updated_at"` // nullable con puntero

	// ============================================================================
	// CAMPOS PARA UNIDAD DUAL (SISTEMA PESO + PIEZAS)
	// ============================================================================

	// UnidadMedidaSecundaria - Unidad secundaria opcional para productos dual
	// varchar(10), NULLABLE
	// Ejemplo: "PIEZAS" cuando unidad principal es "KG"
	// NULL si el producto no usa unidad dual
	// Se mapea al campo "unidad_medida_secundaria" del JSON
	UnidadMedidaSecundaria *string `json:"unidad_medida_secundaria"` // nullable con puntero

	// FactorConversion - Factor de conversión entre unidades
	// numeric(12,6), NULLABLE
	// Indica cuántas unidades secundarias hay por unidad principal
	// Ejemplo: 4.5 significa "1 kg = 4.5 piezas"
	// REQUERIDO si UnidadMedidaSecundaria no es NULL
	// Se mapea al campo "factor_conversion" del JSON
	FactorConversion *float64 `json:"factor_conversion"` // nullable con puntero

	// ConversionEsAproximada - Indica si el factor varía entre entregas
	// boolean, NULLABLE, DEFAULT true
	// true: el factor puede variar (ej: piezas de diferentes tamaños)
	// false: el factor es exacto/fijo
	// Afecta los umbrales de alertas de discrepancia (10% vs 5%)
	// Se mapea al campo "conversion_es_aproximada" del JSON
	ConversionEsAproximada *bool `json:"conversion_es_aproximada"` // nullable con puntero
}

// ============================================================================
// MÉTODOS HELPER PARA UNIDAD DUAL
// ============================================================================

// HasDualUnit - Verifica si el producto tiene unidad dual configurada
// Retorna true si el producto tiene tanto unidad secundaria como factor de conversión
func (p *Product) HasDualUnit() bool {
	return p.UnidadMedidaSecundaria != nil && p.FactorConversion != nil && *p.FactorConversion > 0
}

// CalcularCantidadSecundaria - Convierte cantidad principal a secundaria
// Ejemplo: Si tienes 2.5 kg y el factor es 4.5 piezas/kg, retorna 11.25 piezas
// Retorna nil si el producto no tiene unidad dual
func (p *Product) CalcularCantidadSecundaria(cantidadPrincipal float64) *float64 {
	if !p.HasDualUnit() {
		return nil
	}
	resultado := cantidadPrincipal * (*p.FactorConversion)
	return &resultado
}

// CalcularCantidadPrincipal - Convierte cantidad secundaria a principal
// Ejemplo: Si tienes 9 piezas y el factor es 4.5 piezas/kg, retorna 2.0 kg
// Retorna nil si el producto no tiene unidad dual o si el factor es 0
func (p *Product) CalcularCantidadPrincipal(cantidadSecundaria float64) *float64 {
	if !p.HasDualUnit() || *p.FactorConversion == 0 {
		return nil
	}
	resultado := cantidadSecundaria / (*p.FactorConversion)
	return &resultado
}
