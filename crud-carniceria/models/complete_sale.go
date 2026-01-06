package models

// CompleteSaleRequest - Request para crear una venta completa con todos sus componentes
// Este modelo se usa en el endpoint POST /ventas/completar que maneja transacciones
type CompleteSaleRequest struct {
	// Datos de la venta principal
	IDSucursal   int     `json:"id_sucursal"`   // Sucursal donde se realiza la venta
	IDCliente    *int    `json:"id_cliente"`    // Cliente (nullable para ventas anónimas)
	IDUsuario    int     `json:"id_usuario"`    // Usuario/vendedor que realiza la venta
	NumeroBoleta int64   `json:"numero_boleta"` // Número de boleta/ticket
	TipoVenta    string  `json:"tipo_venta"`    // "CONTADO" o "CREDITO"
	Descuento    float64 `json:"descuento"`     // Descuento aplicado a la venta

	// Lista de productos vendidos
	Detalles []SaleDetailItem `json:"detalles"`

	// Lista de pagos (para ventas al contado)
	Pagos []PaymentItem `json:"pagos"`
}

// SaleDetailItem - Representa un producto en la venta
type SaleDetailItem struct {
	IDProducto     int     `json:"id_producto"`     // ID del producto vendido
	Cantidad       float64 `json:"cantidad"`        // Cantidad vendida (puede tener decimales para kg)
	PrecioUnitario float64 `json:"precio_unitario"` // Precio por unidad/kg al momento de la venta
	UnidadVendida  *string `json:"unidad_vendida"`  // Unidad en la que se vendió (KG, PIEZAS, etc). Nullable para productos sin dual unit
}

// PaymentItem - Representa un pago realizado en la venta
type PaymentItem struct {
	IDMedioPago int     `json:"id_medio_pago"` // ID del medio de pago (efectivo, tarjeta, etc)
	Monto       float64 `json:"monto"`         // Monto pagado con este medio
}

// CompleteSaleResponse - Response al completar una venta
// Incluye los IDs generados de la venta y sus componentes
type CompleteSaleResponse struct {
	IDVenta          int     `json:"id_venta"`           // ID de la venta creada
	NumeroBoleta     int64   `json:"numero_boleta"`      // Número de boleta
	Subtotal         float64 `json:"subtotal"`           // Suma de todos los productos
	Descuento        float64 `json:"descuento"`          // Descuento aplicado
	Total            float64 `json:"total"`              // Total a pagar (subtotal - descuento)
	TipoVenta        string  `json:"tipo_venta"`         // CONTADO o CREDITO
	Estado           string  `json:"estado"`             // Estado de la venta
	CantidadDetalles int     `json:"cantidad_detalles"`  // Cuántos detalles se crearon
	CantidadPagos    int     `json:"cantidad_pagos"`     // Cuántos pagos se registraron
	Message          string  `json:"message"`            // Mensaje de confirmación
}
