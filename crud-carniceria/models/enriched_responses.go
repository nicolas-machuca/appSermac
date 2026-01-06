package models

import "time"

// ========================================
// VENTA COMPLETA CON JOINS
// ========================================

// CompleteSaleDetails - Respuesta completa de una venta con todos sus datos relacionados
type CompleteSaleDetails struct {
	// Datos de la venta
	IDVenta      int        `json:"id_venta"`
	NumeroBoleta int64      `json:"numero_boleta"`
	Subtotal     float64    `json:"subtotal"`
	Descuento    float64    `json:"descuento"`
	Total        float64    `json:"total"`
	TipoVenta    string     `json:"tipo_venta"`
	Estado       string     `json:"estado"`
	FechaVenta   *time.Time `json:"fecha_venta"`
	CreatedAt    *time.Time `json:"created_at"`

	// Datos de la sucursal (JOIN)
	Sucursal SucursalInfo `json:"sucursal"`

	// Datos del cliente (JOIN) - nullable
	Cliente *ClienteInfo `json:"cliente"`

	// Datos del usuario/vendedor (JOIN)
	Usuario UsuarioInfo `json:"usuario"`

	// Detalles de productos vendidos
	Detalles []DetalleVentaEnriquecido `json:"detalles"`

	// Pagos realizados
	Pagos []PagoVentaEnriquecido `json:"pagos"`
}

// SucursalInfo - Información básica de una sucursal
type SucursalInfo struct {
	IDSucursal int     `json:"id_sucursal"`
	Codigo     string  `json:"codigo"`
	Nombre     string  `json:"nombre"`
	Direccion  *string `json:"direccion"`
	Telefono   *string `json:"telefono"`
}

// ClienteInfo - Información básica de un cliente
type ClienteInfo struct {
	IDCliente      int      `json:"id_cliente"`
	RUT            *string  `json:"rut"`
	Nombre         string   `json:"nombre"`
	Telefono       *string  `json:"telefono"`
	Email          *string  `json:"email"`
	TieneCredito   *bool    `json:"tiene_credito"`
	LimiteCredito  *float64 `json:"limite_credito"`
	SaldoPendiente *float64 `json:"saldo_pendiente"`
}

// UsuarioInfo - Información básica de un usuario (sin password)
type UsuarioInfo struct {
	IDUsuario  int    `json:"id_usuario"`
	Username   string `json:"username"`
	Nombre     string `json:"nombre"`
	Rol        string `json:"rol"`
	IDSucursal int    `json:"id_sucursal"`
}

// DetalleVentaEnriquecido - Detalle de venta con información del producto
type DetalleVentaEnriquecido struct {
	IDDetalle      int     `json:"id_detalle"`
	Cantidad       float64 `json:"cantidad"`
	PrecioUnitario float64 `json:"precio_unitario"`
	Subtotal       float64 `json:"subtotal"`

	// Datos del producto (JOIN)
	Producto ProductoInfo `json:"producto"`
}

// ProductoInfo - Información básica de un producto
type ProductoInfo struct {
	IDProducto   int      `json:"id_producto"`
	Codigo       string   `json:"codigo"`
	Nombre       string   `json:"nombre"`
	UnidadMedida *string  `json:"unidad_medida"`
	IDCategoria  int      `json:"id_categoria"`
	Categoria    *string  `json:"categoria"` // Nombre de la categoría
}

// PagoVentaEnriquecido - Pago con información del medio de pago
type PagoVentaEnriquecido struct {
	IDPago     int        `json:"id_pago"`
	Monto      float64    `json:"monto"`
	FechaPago  *time.Time `json:"fecha_pago"`

	// Datos del medio de pago (JOIN)
	MedioPago MedioPagoInfo `json:"medio_pago"`
}

// MedioPagoInfo - Información básica de un medio de pago
type MedioPagoInfo struct {
	IDMedioPago int    `json:"id_medio_pago"`
	Codigo      string `json:"codigo"`
	Nombre      string `json:"nombre"`
}

// ========================================
// PRODUCTO CON STOCK
// ========================================

// ProductStockBySucursal - Stock de un producto en todas las sucursales
type ProductStockBySucursal struct {
	// Datos del producto
	IDProducto   int      `json:"id_producto"`
	Codigo       string   `json:"codigo"`
	Nombre       string   `json:"nombre"`
	PrecioVenta  float64  `json:"precio_venta"`
	PrecioCosto  *float64 `json:"precio_costo"`
	UnidadMedida *string  `json:"unidad_medida"`
	StockMinimo  *float64 `json:"stock_minimo"`

	// Categoría
	Categoria CategoriaInfo `json:"categoria"`

	// Stock por sucursal
	Stock []StockPorSucursal `json:"stock"`

	// Totales
	StockTotal float64 `json:"stock_total"`
}

// CategoriaInfo - Información básica de una categoría
type CategoriaInfo struct {
	IDCategoria  int  `json:"id_categoria"`
	Nombre       string `json:"nombre"`
	DiasVidaUtil *int `json:"dias_vida_util"`
}

// StockPorSucursal - Cantidad en stock en una sucursal específica
type StockPorSucursal struct {
	IDSucursal         int        `json:"id_sucursal"`
	NombreSucursal     string     `json:"nombre_sucursal"`
	Cantidad           float64    `json:"cantidad"`
	BajoStockMinimo    bool       `json:"bajo_stock_minimo"` // true si cantidad < stock_minimo
	FechaActualizacion *time.Time `json:"fecha_actualizacion"`
}

// ========================================
// CUENTA CORRIENTE DE CLIENTE
// ========================================

// CuentaCorrienteCliente - Historial de movimientos de cuenta de un cliente
type CuentaCorrienteCliente struct {
	// Datos del cliente
	Cliente ClienteInfo `json:"cliente"`

	// Resumen
	TotalVentasCredito float64 `json:"total_ventas_credito"` // Suma de todas las ventas a crédito
	TotalAbonos        float64 `json:"total_abonos"`         // Suma de todos los abonos
	SaldoActual        float64 `json:"saldo_actual"`         // Saldo pendiente actual

	// Movimientos
	Movimientos []MovimientoCuentaCorriente `json:"movimientos"`
}

// MovimientoCuentaCorriente - Un movimiento en la cuenta corriente (venta o abono)
type MovimientoCuentaCorriente struct {
	Fecha        time.Time `json:"fecha"`
	Tipo         string    `json:"tipo"`          // "VENTA" o "ABONO"
	IDReferencia int       `json:"id_referencia"` // id_venta o id_abono
	Descripcion  string    `json:"descripcion"`   // Ej: "Venta #1001" o "Abono en efectivo"
	Debe         float64   `json:"debe"`          // Monto que se suma a la deuda (ventas)
	Haber        float64   `json:"haber"`         // Monto que se resta de la deuda (abonos)
	Saldo        float64   `json:"saldo"`         // Saldo después de este movimiento
}

// ========================================
// PRODUCTO CON CATEGORÍA (para GET /productos)
// ========================================

// ProductWithCategory - Producto con información de su categoría
type ProductWithCategory struct {
	IDProducto   int        `json:"id_producto"`
	Codigo       string     `json:"codigo"`
	Nombre       string     `json:"nombre"`
	PrecioVenta  float64    `json:"precio_venta"`
	PrecioCosto  *float64   `json:"precio_costo"`
	UnidadMedida *string    `json:"unidad_medida"`
	StockMinimo  *float64   `json:"stock_minimo"`
	Activo       *bool      `json:"activo"`
	CreatedAt    *time.Time `json:"created_at"`
	UpdatedAt    *time.Time `json:"updated_at"`

	// Categoría (JOIN)
	Categoria CategoriaInfo `json:"categoria"`
}
