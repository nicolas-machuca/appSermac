package models

import "time"

// AlertaInventario - Representa una alerta automática de discrepancia en el inventario dual
// Se genera automáticamente cuando hay diferencias significativas entre peso y piezas
// Ejemplo: Si se esperan 90 piezas por 20kg pero solo hay 70, se crea una alerta
// Tabla real: alertas_inventario
type AlertaInventario struct {
	// IDAlerta - ID único autogenerado por PostgreSQL con sequence
	// Es la clave primaria de la tabla alertas_inventario
	// Se mapea al campo "id_alerta" del JSON
	IDAlerta int `json:"id_alerta"`

	// IDSucursal - Referencia a la sucursal donde se detectó la discrepancia
	// FOREIGN KEY → sucursales.id_sucursal, NOT NULL
	// Se mapea al campo "id_sucursal" del JSON
	IDSucursal int `json:"id_sucursal"`

	// IDProducto - Referencia al producto con discrepancia
	// FOREIGN KEY → productos.id_producto, NOT NULL
	// Se mapea al campo "id_producto" del JSON
	IDProducto int `json:"id_producto"`

	// TipoAlerta - Tipo de alerta generada
	// varchar(50), NOT NULL
	// Valores comunes:
	// - "DISCREPANCIA_CONVERSION" = diferencia entre peso y piezas
	// - "STOCK_NEGATIVO" = inventario negativo detectado
	// Se mapea al campo "tipo_alerta" del JSON
	TipoAlerta string `json:"tipo_alerta"`

	// Severidad - Nivel de gravedad de la alerta
	// varchar(20), DEFAULT 'MEDIA'
	// Valores posibles: "BAJA", "MEDIA", "ALTA"
	// - BAJA: 10-15% de diferencia
	// - MEDIA: 15-20% de diferencia
	// - ALTA: >20% de diferencia
	// Se mapea al campo "severidad" del JSON
	Severidad string `json:"severidad"`

	// ============================================================================
	// DATOS DE LA DISCREPANCIA (para tipo DISCREPANCIA_CONVERSION)
	// ============================================================================

	// CantidadPrincipal - Cantidad en unidad principal al momento de la alerta
	// numeric(12,3), NULLABLE
	// Ejemplo: 20.5 kg
	// Se mapea al campo "cantidad_principal" del JSON
	CantidadPrincipal *float64 `json:"cantidad_principal"` // nullable con puntero

	// CantidadSecundaria - Cantidad en unidad secundaria al momento de la alerta
	// numeric(12,3), NULLABLE
	// Ejemplo: 70 piezas
	// Se mapea al campo "cantidad_secundaria" del JSON
	CantidadSecundaria *float64 `json:"cantidad_secundaria"` // nullable con puntero

	// FactorEsperado - Factor de conversión esperado del producto
	// numeric(12,6), NULLABLE
	// Ejemplo: 4.5 piezas/kg
	// Se mapea al campo "factor_esperado" del JSON
	FactorEsperado *float64 `json:"factor_esperado"` // nullable con puntero

	// FactorReal - Factor de conversión real calculado
	// numeric(12,6), NULLABLE
	// Se calcula como: cantidad_secundaria / cantidad_principal
	// Ejemplo: 70 piezas / 20.5 kg = 3.41 piezas/kg
	// Se mapea al campo "factor_real" del JSON
	FactorReal *float64 `json:"factor_real"` // nullable con puntero

	// PorcentajeDiferencia - Diferencia porcentual entre factor real y esperado
	// numeric(5,2), NULLABLE
	// Positivo = hay más piezas de lo esperado
	// Negativo = hay menos piezas de lo esperado
	// Ejemplo: -24.22 significa 24.22% menos piezas
	// Se mapea al campo "porcentaje_diferencia" del JSON
	PorcentajeDiferencia *float64 `json:"porcentaje_diferencia"` // nullable con puntero

	// ============================================================================
	// METADATOS Y GESTIÓN DE LA ALERTA
	// ============================================================================

	// FechaDeteccion - Fecha y hora en que se detectó la discrepancia
	// timestamp, DEFAULT CURRENT_TIMESTAMP
	// Se genera automáticamente al crear la alerta
	// Se mapea al campo "fecha_deteccion" del JSON
	FechaDeteccion *time.Time `json:"fecha_deteccion"` // nullable con puntero

	// Resuelta - Indica si la alerta ya fue resuelta
	// boolean, DEFAULT false
	// false = alerta pendiente de revisión
	// true = alerta ya fue revisada y resuelta por un usuario
	// Se mapea al campo "resuelta" del JSON
	Resuelta bool `json:"resuelta"`

	// FechaResolucion - Fecha y hora en que se resolvió la alerta
	// timestamp, NULLABLE
	// NULL si no ha sido resuelta
	// Se llena cuando se marca como resuelta
	// Se mapea al campo "fecha_resolucion" del JSON
	FechaResolucion *time.Time `json:"fecha_resolucion"` // nullable con puntero

	// IDUsuarioResolucion - Usuario que resolvió la alerta
	// FOREIGN KEY → usuarios.id_usuario, NULLABLE
	// NULL si no ha sido resuelta
	// Se mapea al campo "id_usuario_resolucion" del JSON
	IDUsuarioResolucion *int `json:"id_usuario_resolucion"` // nullable con puntero

	// ObservacionesResolucion - Notas del usuario al resolver la alerta
	// text, NULLABLE
	// Ejemplo: "Error de conteo inicial, se recontaron las piezas"
	// Ejemplo: "Merma natural por piezas más grandes, ajustado factor a 3.5"
	// Se mapea al campo "observaciones_resolucion" del JSON
	ObservacionesResolucion *string `json:"observaciones_resolucion"` // nullable con puntero

	// CreatedAt - Fecha y hora de creación del registro
	// timestamp, DEFAULT CURRENT_TIMESTAMP
	// Se mapea al campo "created_at" del JSON
	CreatedAt *time.Time `json:"created_at"` // nullable con puntero
}

// ============================================================================
// REQUESTS Y RESPONSES PARA CONTROLLERS
// ============================================================================

// ResolverAlertaRequest - Request para marcar una alerta como resuelta
type ResolverAlertaRequest struct {
	// Observaciones - Notas obligatorias del usuario al resolver
	// Ejemplo: "Se verificó el inventario físicamente, las piezas son correctas"
	Observaciones string `json:"observaciones" binding:"required"`
}
