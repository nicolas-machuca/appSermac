package models

import "time"

// ========================================
// REPORTE DE VENTAS DIARIAS
// ========================================

// VentasDiariasReport - Reporte de ventas por día/sucursal
type VentasDiariasReport struct {
	Fecha              string                  `json:"fecha"`               // Fecha del reporte
	IDSucursal         *int                    `json:"id_sucursal"`         // NULL si es consolidado de todas las sucursales
	NombreSucursal     *string                 `json:"nombre_sucursal"`     // NULL si es consolidado
	TotalVentas        int                     `json:"total_ventas"`        // Cantidad de ventas
	TotalProductos     float64                 `json:"total_productos"`     // Suma de cantidades vendidas
	SubtotalVentas     float64                 `json:"subtotal_ventas"`     // Suma de subtotales
	TotalDescuentos    float64                 `json:"total_descuentos"`    // Suma de descuentos
	TotalIngresos      float64                 `json:"total_ingresos"`      // Suma de totales
	VentasContado      int                     `json:"ventas_contado"`      // Cantidad de ventas al contado
	VentasCredito      int                     `json:"ventas_credito"`      // Cantidad de ventas a crédito
	MontoContado       float64                 `json:"monto_contado"`       // Total en efectivo/tarjeta
	MontoCredito       float64                 `json:"monto_credito"`       // Total a crédito
	TicketPromedio     float64                 `json:"ticket_promedio"`     // Promedio por venta
	ProductoMasVendido *ProductoMasVendido     `json:"producto_mas_vendido"` // Producto más vendido del día
	DetallesPorHora    []VentasPorHora         `json:"detalles_por_hora"`   // Ventas agrupadas por hora
}

// ProductoMasVendido - Producto con más ventas en el período
type ProductoMasVendido struct {
	IDProducto      int     `json:"id_producto"`
	NombreProducto  string  `json:"nombre_producto"`
	CantidadVendida float64 `json:"cantidad_vendida"`
	TotalVentas     float64 `json:"total_ventas"` // Monto total generado
}

// VentasPorHora - Ventas agrupadas por hora del día
type VentasPorHora struct {
	Hora         int     `json:"hora"`          // 0-23
	TotalVentas  int     `json:"total_ventas"`  // Cantidad de ventas en esa hora
	TotalIngresos float64 `json:"total_ingresos"` // Ingresos en esa hora
}

// ========================================
// REPORTE DE INVENTARIO BAJO
// ========================================

// InventarioBajoReport - Reporte de productos con stock bajo el mínimo
type InventarioBajoReport struct {
	TotalProductos int                    `json:"total_productos"` // Cantidad de productos bajo stock
	Productos      []ProductoBajoStock    `json:"productos"`       // Lista de productos
}

// ProductoBajoStock - Producto con stock por debajo del mínimo
type ProductoBajoStock struct {
	IDProducto      int     `json:"id_producto"`
	Codigo          string  `json:"codigo"`
	Nombre          string  `json:"nombre"`
	Categoria       string  `json:"categoria"`
	StockMinimo     float64 `json:"stock_minimo"`
	StockActual     float64 `json:"stock_actual"`      // Stock total en todas las sucursales
	Diferencia      float64 `json:"diferencia"`        // stock_minimo - stock_actual
	PorcentajeFalta float64 `json:"porcentaje_falta"`  // % de faltante respecto al mínimo
	UnidadMedida    *string `json:"unidad_medida"`
	PrecioVenta     float64 `json:"precio_venta"`

	// Stock por sucursal
	StockPorSucursal []StockSucursalDetalle `json:"stock_por_sucursal"`
}

// StockSucursalDetalle - Stock de un producto en una sucursal específica
type StockSucursalDetalle struct {
	IDSucursal     int        `json:"id_sucursal"`
	NombreSucursal string     `json:"nombre_sucursal"`
	Cantidad       float64    `json:"cantidad"`
	FechaActualizacion *time.Time `json:"fecha_actualizacion"`
}

// ========================================
// REPORTE DE CLIENTES DEUDORES
// ========================================

// ClientesDeudoresReport - Reporte de clientes con saldo pendiente
type ClientesDeudoresReport struct {
	TotalClientes       int                 `json:"total_clientes"`        // Cantidad de clientes con deuda
	SaldoTotalPendiente float64             `json:"saldo_total_pendiente"` // Suma de todas las deudas
	Clientes            []ClienteDeudor     `json:"clientes"`              // Lista de clientes deudores
}

// ClienteDeudor - Cliente con saldo pendiente
type ClienteDeudor struct {
	IDCliente          int      `json:"id_cliente"`
	RUT                *string  `json:"rut"`
	Nombre             string   `json:"nombre"`
	Telefono           *string  `json:"telefono"`
	Email              *string  `json:"email"`
	SaldoPendiente     float64  `json:"saldo_pendiente"`
	LimiteCredito      float64  `json:"limite_credito"`
	CreditoDisponible  float64  `json:"credito_disponible"`      // limite_credito - saldo_pendiente
	PorcentajeUtilizado float64 `json:"porcentaje_utilizado"`    // (saldo/limite) * 100
	DiasUltimoPago     *int     `json:"dias_ultimo_pago"`        // Días desde el último abono (NULL si nunca pagó)
	UltimaVenta        *time.Time `json:"ultima_venta"`          // Fecha de la última venta a crédito
	TotalVentasCredito float64  `json:"total_ventas_credito"`    // Total histórico de ventas a crédito
	TotalAbonos        float64  `json:"total_abonos"`            // Total histórico de abonos
	CantidadVentas     int      `json:"cantidad_ventas"`         // Número de ventas a crédito
}

// ========================================
// REPORTE DE PRODUCTOS MÁS VENDIDOS
// ========================================

// ProductosMasVendidosReport - Top de productos más vendidos en un período
type ProductosMasVendidosReport struct {
	FechaInicio  string                 `json:"fecha_inicio"`
	FechaFin     string                 `json:"fecha_fin"`
	TotalProductos int                  `json:"total_productos"` // Cantidad de productos diferentes vendidos
	Productos    []ProductoVendido      `json:"productos"`       // Top productos
}

// ProductoVendido - Estadísticas de ventas de un producto
type ProductoVendido struct {
	Posicion        int     `json:"posicion"`         // Ranking (1, 2, 3...)
	IDProducto      int     `json:"id_producto"`
	Codigo          string  `json:"codigo"`
	Nombre          string  `json:"nombre"`
	Categoria       string  `json:"categoria"`
	CantidadVendida float64 `json:"cantidad_vendida"` // Total de unidades vendidas
	TotalVentas     float64 `json:"total_ventas"`     // Ingresos generados
	NumeroVentas    int     `json:"numero_ventas"`    // Cantidad de transacciones
	PromedioUnidades float64 `json:"promedio_unidades"` // Promedio de unidades por venta
	UnidadMedida    *string `json:"unidad_medida"`
}
