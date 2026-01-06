package controllers

import (
	"crud-carniceria/config"
	"crud-carniceria/models"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// GetVentasDiarias - Reporte de ventas por fecha
// Query params:
//   - fecha (requerido): formato YYYY-MM-DD
//   - id_sucursal (opcional): filtrar por sucursal específica
func GetVentasDiarias(c *gin.Context) {

	// Obtener parámetros
	fecha := c.Query("fecha")
	idSucursal := c.Query("id_sucursal")

	// Validar fecha requerida
	if fecha == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "fecha parameter is required (format: YYYY-MM-DD)"})
		return
	}

	// Validar formato de fecha
	_, err := time.Parse("2006-01-02", fecha)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid date format. Use YYYY-MM-DD"})
		return
	}

	var report models.VentasDiariasReport
	report.Fecha = fecha

	// ========================================
	// 1. ESTADÍSTICAS GENERALES
	// ========================================
	var queryStats string
	var args []interface{}

	if idSucursal != "" {
		// Por sucursal específica
		queryStats = `
			SELECT
				s.id_sucursal,
				s.nombre,
				COUNT(v.id_venta) as total_ventas,
				COALESCE(SUM(v.subtotal), 0) as subtotal_ventas,
				COALESCE(SUM(v.descuento), 0) as total_descuentos,
				COALESCE(SUM(v.total), 0) as total_ingresos,
				COUNT(CASE WHEN v.tipo_venta = 'CONTADO' THEN 1 END) as ventas_contado,
				COUNT(CASE WHEN v.tipo_venta = 'CREDITO' THEN 1 END) as ventas_credito,
				COALESCE(SUM(CASE WHEN v.tipo_venta = 'CONTADO' THEN v.total ELSE 0 END), 0) as monto_contado,
				COALESCE(SUM(CASE WHEN v.tipo_venta = 'CREDITO' THEN v.total ELSE 0 END), 0) as monto_credito
			FROM sucursales s
			LEFT JOIN ventas v ON s.id_sucursal = v.id_sucursal
				AND DATE(v.fecha_venta) = $1
			WHERE s.id_sucursal = $2
			GROUP BY s.id_sucursal, s.nombre
		`
		args = []interface{}{fecha, idSucursal}
	} else {
		// Consolidado de todas las sucursales
		queryStats = `
			SELECT
				COUNT(v.id_venta) as total_ventas,
				COALESCE(SUM(v.subtotal), 0) as subtotal_ventas,
				COALESCE(SUM(v.descuento), 0) as total_descuentos,
				COALESCE(SUM(v.total), 0) as total_ingresos,
				COUNT(CASE WHEN v.tipo_venta = 'CONTADO' THEN 1 END) as ventas_contado,
				COUNT(CASE WHEN v.tipo_venta = 'CREDITO' THEN 1 END) as ventas_credito,
				COALESCE(SUM(CASE WHEN v.tipo_venta = 'CONTADO' THEN v.total ELSE 0 END), 0) as monto_contado,
				COALESCE(SUM(CASE WHEN v.tipo_venta = 'CREDITO' THEN v.total ELSE 0 END), 0) as monto_credito
			FROM ventas v
			WHERE DATE(v.fecha_venta) = $1
		`
		args = []interface{}{fecha}
	}

	if idSucursal != "" {
		err = config.DB.QueryRow(queryStats, args...).Scan(
			&report.IDSucursal,
			&report.NombreSucursal,
			&report.TotalVentas,
			&report.SubtotalVentas,
			&report.TotalDescuentos,
			&report.TotalIngresos,
			&report.VentasContado,
			&report.VentasCredito,
			&report.MontoContado,
			&report.MontoCredito,
		)
	} else {
		err = config.DB.QueryRow(queryStats, args...).Scan(
			&report.TotalVentas,
			&report.SubtotalVentas,
			&report.TotalDescuentos,
			&report.TotalIngresos,
			&report.VentasContado,
			&report.VentasCredito,
			&report.MontoContado,
			&report.MontoCredito,
		)
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch sales statistics"})
		return
	}

	// Calcular ticket promedio
	if report.TotalVentas > 0 {
		report.TicketPromedio = report.TotalIngresos / float64(report.TotalVentas)
	}

	// ========================================
	// 2. TOTAL DE PRODUCTOS VENDIDOS
	// ========================================
	var queryTotalProductos string
	if idSucursal != "" {
		queryTotalProductos = `
			SELECT COALESCE(SUM(dv.cantidad), 0)
			FROM detalle_ventas dv
			INNER JOIN ventas v ON dv.id_venta = v.id_venta
			WHERE DATE(v.fecha_venta) = $1 AND v.id_sucursal = $2
		`
	} else {
		queryTotalProductos = `
			SELECT COALESCE(SUM(dv.cantidad), 0)
			FROM detalle_ventas dv
			INNER JOIN ventas v ON dv.id_venta = v.id_venta
			WHERE DATE(v.fecha_venta) = $1
		`
	}

	err = config.DB.QueryRow(queryTotalProductos, args...).Scan(&report.TotalProductos)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch total products"})
		return
	}

	// ========================================
	// 3. PRODUCTO MÁS VENDIDO
	// ========================================
	var queryProductoMasVendido string
	if idSucursal != "" {
		queryProductoMasVendido = `
			SELECT
				p.id_producto,
				p.nombre,
				SUM(dv.cantidad) as cantidad_vendida,
				SUM(dv.subtotal) as total_ventas
			FROM detalle_ventas dv
			INNER JOIN ventas v ON dv.id_venta = v.id_venta
			INNER JOIN productos p ON dv.id_producto = p.id_producto
			WHERE DATE(v.fecha_venta) = $1 AND v.id_sucursal = $2
			GROUP BY p.id_producto, p.nombre
			ORDER BY cantidad_vendida DESC
			LIMIT 1
		`
	} else {
		queryProductoMasVendido = `
			SELECT
				p.id_producto,
				p.nombre,
				SUM(dv.cantidad) as cantidad_vendida,
				SUM(dv.subtotal) as total_ventas
			FROM detalle_ventas dv
			INNER JOIN ventas v ON dv.id_venta = v.id_venta
			INNER JOIN productos p ON dv.id_producto = p.id_producto
			WHERE DATE(v.fecha_venta) = $1
			GROUP BY p.id_producto, p.nombre
			ORDER BY cantidad_vendida DESC
			LIMIT 1
		`
	}

	var productoMasVendido models.ProductoMasVendido
	err = config.DB.QueryRow(queryProductoMasVendido, args...).Scan(
		&productoMasVendido.IDProducto,
		&productoMasVendido.NombreProducto,
		&productoMasVendido.CantidadVendida,
		&productoMasVendido.TotalVentas,
	)

	if err == nil {
		report.ProductoMasVendido = &productoMasVendido
	}
	// Si no hay ventas, ProductoMasVendido queda NULL

	// ========================================
	// 4. VENTAS POR HORA
	// ========================================
	var queryVentasPorHora string
	if idSucursal != "" {
		queryVentasPorHora = `
			SELECT
				EXTRACT(HOUR FROM v.fecha_venta) as hora,
				COUNT(v.id_venta) as total_ventas,
				COALESCE(SUM(v.total), 0) as total_ingresos
			FROM ventas v
			WHERE DATE(v.fecha_venta) = $1 AND v.id_sucursal = $2
			GROUP BY hora
			ORDER BY hora
		`
	} else {
		queryVentasPorHora = `
			SELECT
				EXTRACT(HOUR FROM v.fecha_venta) as hora,
				COUNT(v.id_venta) as total_ventas,
				COALESCE(SUM(v.total), 0) as total_ingresos
			FROM ventas v
			WHERE DATE(v.fecha_venta) = $1
			GROUP BY hora
			ORDER BY hora
		`
	}

	rowsHoras, err := config.DB.Query(queryVentasPorHora, args...)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch sales by hour"})
		return
	}
	defer rowsHoras.Close()

	report.DetallesPorHora = []models.VentasPorHora{}
	for rowsHoras.Next() {
		var ventaHora models.VentasPorHora

		err := rowsHoras.Scan(&ventaHora.Hora, &ventaHora.TotalVentas, &ventaHora.TotalIngresos)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to scan sales by hour"})
			return
		}

		report.DetallesPorHora = append(report.DetallesPorHora, ventaHora)
	}

	// ========================================
	// 5. RETORNAR REPORTE
	// ========================================
	c.JSON(http.StatusOK, report)
}

// GetInventarioBajo - Reporte de productos con stock por debajo del mínimo
func GetInventarioBajo(c *gin.Context) {

	var report models.InventarioBajoReport

	// ========================================
	// 1. OBTENER PRODUCTOS CON STOCK BAJO
	// ========================================
	query := `
		SELECT
			p.id_producto,
			p.codigo,
			p.nombre,
			c.nombre as categoria,
			p.stock_minimo,
			p.unidad_medida,
			p.precio_venta,
			COALESCE(SUM(i.cantidad), 0) as stock_actual
		FROM productos p
		INNER JOIN categorias c ON p.id_categoria = c.id_categoria
		LEFT JOIN inventario i ON p.id_producto = i.id_producto
		WHERE p.activo = true AND p.stock_minimo IS NOT NULL
		GROUP BY p.id_producto, p.codigo, p.nombre, c.nombre, p.stock_minimo, p.unidad_medida, p.precio_venta
		HAVING COALESCE(SUM(i.cantidad), 0) < p.stock_minimo
		ORDER BY (p.stock_minimo - COALESCE(SUM(i.cantidad), 0)) DESC
	`

	rows, err := config.DB.Query(query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch low stock products"})
		return
	}
	defer rows.Close()

	report.Productos = []models.ProductoBajoStock{}

	for rows.Next() {
		var producto models.ProductoBajoStock

		err := rows.Scan(
			&producto.IDProducto,
			&producto.Codigo,
			&producto.Nombre,
			&producto.Categoria,
			&producto.StockMinimo,
			&producto.UnidadMedida,
			&producto.PrecioVenta,
			&producto.StockActual,
		)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to scan product"})
			return
		}

		// Calcular diferencia y porcentaje
		producto.Diferencia = producto.StockMinimo - producto.StockActual
		if producto.StockMinimo > 0 {
			producto.PorcentajeFalta = (producto.Diferencia / producto.StockMinimo) * 100
		}

		// Obtener stock por sucursal
		queryStock := `
			SELECT
				s.id_sucursal,
				s.nombre,
				COALESCE(i.cantidad, 0),
				i.fecha_actualizacion
			FROM sucursales s
			LEFT JOIN inventario i ON s.id_sucursal = i.id_sucursal AND i.id_producto = $1
			WHERE s.activa = true
			ORDER BY s.nombre
		`

		rowsStock, err := config.DB.Query(queryStock, producto.IDProducto)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch stock by sucursal"})
			return
		}

		producto.StockPorSucursal = []models.StockSucursalDetalle{}
		for rowsStock.Next() {
			var stock models.StockSucursalDetalle

			err := rowsStock.Scan(
				&stock.IDSucursal,
				&stock.NombreSucursal,
				&stock.Cantidad,
				&stock.FechaActualizacion,
			)

			if err != nil {
				rowsStock.Close()
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to scan stock"})
				return
			}

			producto.StockPorSucursal = append(producto.StockPorSucursal, stock)
		}
		rowsStock.Close()

		report.Productos = append(report.Productos, producto)
	}

	report.TotalProductos = len(report.Productos)

	// ========================================
	// 2. RETORNAR REPORTE
	// ========================================
	c.JSON(http.StatusOK, report)
}

// GetClientesDeudores - Reporte de clientes con saldo pendiente
func GetClientesDeudores(c *gin.Context) {

	var report models.ClientesDeudoresReport

	// ========================================
	// 1. OBTENER CLIENTES CON SALDO PENDIENTE
	// ========================================
	query := `
		SELECT
			c.id_cliente,
			c.rut,
			c.nombre,
			c.telefono,
			c.email,
			COALESCE(c.saldo_pendiente, 0) as saldo_pendiente,
			COALESCE(c.limite_credito, 0) as limite_credito,
			(SELECT MAX(fecha_venta) FROM ventas WHERE id_cliente = c.id_cliente AND tipo_venta = 'CREDITO') as ultima_venta,
			(SELECT COALESCE(SUM(total), 0) FROM ventas WHERE id_cliente = c.id_cliente AND tipo_venta = 'CREDITO') as total_ventas_credito,
			(SELECT COALESCE(SUM(monto), 0) FROM abonos WHERE id_cliente = c.id_cliente) as total_abonos,
			(SELECT COUNT(*) FROM ventas WHERE id_cliente = c.id_cliente AND tipo_venta = 'CREDITO') as cantidad_ventas,
			(SELECT MAX(fecha_abono) FROM abonos WHERE id_cliente = c.id_cliente) as ultimo_pago
		FROM clientes c
		WHERE c.activo = true AND COALESCE(c.saldo_pendiente, 0) > 0
		ORDER BY c.saldo_pendiente DESC
	`

	rows, err := config.DB.Query(query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch debtors"})
		return
	}
	defer rows.Close()

	report.Clientes = []models.ClienteDeudor{}
	report.SaldoTotalPendiente = 0

	for rows.Next() {
		var cliente models.ClienteDeudor
		var ultimoPago *time.Time

		err := rows.Scan(
			&cliente.IDCliente,
			&cliente.RUT,
			&cliente.Nombre,
			&cliente.Telefono,
			&cliente.Email,
			&cliente.SaldoPendiente,
			&cliente.LimiteCredito,
			&cliente.UltimaVenta,
			&cliente.TotalVentasCredito,
			&cliente.TotalAbonos,
			&cliente.CantidadVentas,
			&ultimoPago,
		)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to scan debtor"})
			return
		}

		// Calcular crédito disponible
		cliente.CreditoDisponible = cliente.LimiteCredito - cliente.SaldoPendiente

		// Calcular porcentaje utilizado
		if cliente.LimiteCredito > 0 {
			cliente.PorcentajeUtilizado = (cliente.SaldoPendiente / cliente.LimiteCredito) * 100
		}

		// Calcular días desde último pago
		if ultimoPago != nil {
			dias := int(time.Since(*ultimoPago).Hours() / 24)
			cliente.DiasUltimoPago = &dias
		}

		report.SaldoTotalPendiente += cliente.SaldoPendiente
		report.Clientes = append(report.Clientes, cliente)
	}

	report.TotalClientes = len(report.Clientes)

	// ========================================
	// 2. RETORNAR REPORTE
	// ========================================
	c.JSON(http.StatusOK, report)
}
