package controllers

import (
	"crud-carniceria/config"
	"crud-carniceria/models"
	"database/sql"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// CreateSale - Crear una nueva venta en la base de datos
func CreateSale(c *gin.Context) {

	// Creamos una variable para guardar la venta que viene en el JSON
	var sale models.Sale

	// ShouldBindJSON convierte el JSON del request a la estructura Sale
	if err := c.ShouldBindJSON(&sale); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Validaciones de campos requeridos
	if sale.IDSucursal <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Valid sucursal ID is required"})
		return
	}
	if sale.IDUsuario <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Valid usuario ID is required"})
		return
	}
	if sale.NumeroBoleta <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Valid numero boleta is required"})
		return
	}
	if sale.Total < 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Total cannot be negative"})
		return
	}

	// Query SQL para insertar la venta en la base de datos
	// RETURNING id_venta nos devuelve el ID generado
	// id_cliente, subtotal, descuento, tipo_venta, estado, fecha_venta son opcionales (nullable)
	query := "INSERT INTO ventas (id_sucursal, id_cliente, id_usuario, numero_boleta, subtotal, descuento, total, tipo_venta, estado) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9) RETURNING id_venta"

	// Ejecutamos la query y guardamos el ID generado
	err := config.DB.QueryRow(query, sale.IDSucursal, sale.IDCliente, sale.IDUsuario, sale.NumeroBoleta, sale.Subtotal, sale.Descuento, sale.Total, sale.TipoVenta, sale.Estado).Scan(&sale.IDVenta)

	// Si hubo error al insertar
	if err != nil {
		// Verificar si es un error de foreign key (sucursal, cliente o usuario no existe)
		if strings.Contains(err.Error(), "foreign key") || strings.Contains(err.Error(), "fk_") {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid sucursal, cliente or usuario ID"})
			return
		}
		// Verificar si es un error de unique constraint (numero_boleta duplicado)
		if strings.Contains(err.Error(), "unique") || strings.Contains(err.Error(), "duplicate") {
			c.JSON(http.StatusConflict, gin.H{"error": "Numero boleta already exists"})
			return
		}
		// Otros errores de base de datos
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create sale"})
		return
	}

	// Todo salió bien, devolvemos la venta creada con su ID
	c.JSON(http.StatusCreated, sale)
}

// GetAllSales - Obtener todas las ventas de la base de datos
func GetAllSales(c *gin.Context) {

	// Creamos un slice vacío para guardar todas las ventas
	var sales []models.Sale

	// Query SQL para traer todas las ventas
	// Esta tabla NO tiene soft delete directo, así que traemos todas
	query := "SELECT id_venta, id_sucursal, id_cliente, id_usuario, numero_boleta, subtotal, descuento, total, tipo_venta, estado, fecha_venta, created_at FROM ventas"

	// Query devuelve múltiples filas
	rows, err := config.DB.Query(query)

	// Si hubo error al ejecutar la consulta
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Cerramos rows al final de la función
	defer rows.Close()

	// Recorremos cada fila (cada venta)
	for rows.Next() {
		// Variable temporal para guardar cada venta
		var sale models.Sale

		// Scan lee los datos de la fila actual
		// El orden DEBE coincidir con el orden del SELECT
		err := rows.Scan(
			&sale.IDVenta,
			&sale.IDSucursal,
			&sale.IDCliente,
			&sale.IDUsuario,
			&sale.NumeroBoleta,
			&sale.Subtotal,
			&sale.Descuento,
			&sale.Total,
			&sale.TipoVenta,
			&sale.Estado,
			&sale.FechaVenta,
			&sale.CreatedAt,
		)

		// Si hubo error leyendo esta fila
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		// Agregamos esta venta a la lista
		sales = append(sales, sale)
	}

	// Verificamos si hubo algún error durante la iteración
	if err = rows.Err(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Devolvemos la lista completa de ventas en formato JSON
	c.JSON(http.StatusOK, sales)
}

// GetSale - Obtener UNA SOLA venta por su ID
func GetSale(c *gin.Context) {

	// Obtenemos el parámetro "id" de la URL
	// Ejemplo: /ventas/5 → id = "5"
	id := c.Param("id")

	// Variable para guardar la venta que encontremos
	var sale models.Sale

	// Query SQL para buscar la venta con ese ID específico
	query := "SELECT id_venta, id_sucursal, id_cliente, id_usuario, numero_boleta, subtotal, descuento, total, tipo_venta, estado, fecha_venta, created_at FROM ventas WHERE id_venta = $1"

	// QueryRow ejecuta la query y esperamos UNA SOLA fila
	err := config.DB.QueryRow(query, id).Scan(
		&sale.IDVenta,
		&sale.IDSucursal,
		&sale.IDCliente,
		&sale.IDUsuario,
		&sale.NumeroBoleta,
		&sale.Subtotal,
		&sale.Descuento,
		&sale.Total,
		&sale.TipoVenta,
		&sale.Estado,
		&sale.FechaVenta,
		&sale.CreatedAt,
	)

	// Si hubo error al buscar la venta
	if err != nil {
		// Si no se encontró la venta (sql.ErrNoRows)
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "Sale not found"})
			return
		}
		// Otros errores de base de datos
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch sale"})
		return
	}

	// Venta encontrada, la devolvemos
	c.JSON(http.StatusOK, sale)
}

// UpdateSale - Actualizar una venta existente
func UpdateSale(c *gin.Context) {

	// Obtenemos el ID de la venta a actualizar desde la URL
	id := c.Param("id")

	// Variable para guardar los nuevos datos que vienen en el JSON
	var sale models.Sale

	// Convertimos el JSON del request a la estructura Sale
	if err := c.ShouldBindJSON(&sale); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Query SQL para actualizar la venta
	// UPDATE modifica los datos, WHERE id_venta = $1 especifica cuál venta
	query := "UPDATE ventas SET id_sucursal = $2, id_cliente = $3, id_usuario = $4, numero_boleta = $5, subtotal = $6, descuento = $7, total = $8, tipo_venta = $9, estado = $10 WHERE id_venta = $1"

	// Ejecutamos la query
	result, err := config.DB.Exec(query, id, sale.IDSucursal, sale.IDCliente, sale.IDUsuario, sale.NumeroBoleta, sale.Subtotal, sale.Descuento, sale.Total, sale.TipoVenta, sale.Estado)

	// Si hubo error ejecutando la query
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// RowsAffected nos dice cuántas filas se modificaron
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Si no se modificó ninguna fila, la venta no existe
	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Sale not found"})
		return
	}

	// Todo salió bien, devolvemos mensaje de éxito
	c.JSON(http.StatusOK, gin.H{"message": "Sale updated successfully"})
}

// DeleteSale - Eliminar físicamente una venta
// NOTA: Esta tabla NO tiene soft delete directo
// CUIDADO: Si hay detalles_venta o pagos_venta asociados, el DELETE fallará por FK constraint
func DeleteSale(c *gin.Context) {

	// Obtenemos el ID de la venta a eliminar desde la URL
	id := c.Param("id")

	// Query SQL para DELETE físico
	// Si hay detalles o pagos asociados, PostgreSQL bloqueará la operación
	query := "DELETE FROM ventas WHERE id_venta = $1"

	// Ejecutamos la query de eliminación
	result, err := config.DB.Exec(query, id)

	// Si hubo error al ejecutar
	if err != nil {
		// Verificar si es un error de foreign key (hay detalles o pagos asociados)
		if strings.Contains(err.Error(), "foreign key") || strings.Contains(err.Error(), "fk_") {
			c.JSON(http.StatusConflict, gin.H{"error": "Cannot delete sale with existing details or payments"})
			return
		}
		// Otros errores de base de datos
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete sale"})
		return
	}

	// Verificamos cuántas filas se eliminaron
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Si no se eliminó ninguna fila, la venta no existía
	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Sale not found"})
		return
	}

	// Venta eliminada exitosamente
	c.JSON(http.StatusOK, gin.H{"message": "Sale deleted successfully"})
}

// CompleteSale - Crear una venta completa con transacción
// Este endpoint maneja toda la lógica de negocio:
// - Valida stock disponible
// - Valida límite de crédito si es venta a crédito
// - Crea la venta, detalles, pagos
// - Descuenta del inventario
// - Actualiza saldo del cliente si es a crédito
// - Crea movimientos de inventario para auditoría
func CompleteSale(c *gin.Context) {

	// Parseamos el request JSON
	var req models.CompleteSaleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// ========================================
	// VALIDACIONES BÁSICAS
	// ========================================
	if req.IDSucursal <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Valid sucursal ID is required"})
		return
	}
	if req.IDUsuario <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Valid usuario ID is required"})
		return
	}
	if req.NumeroBoleta <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Valid numero boleta is required"})
		return
	}
	if len(req.Detalles) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "At least one product is required"})
		return
	}
	if req.TipoVenta != "CONTADO" && req.TipoVenta != "CREDITO" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Tipo venta must be CONTADO or CREDITO"})
		return
	}
	if req.TipoVenta == "CREDITO" && req.IDCliente == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Cliente is required for CREDITO sales"})
		return
	}
	if req.TipoVenta == "CONTADO" && len(req.Pagos) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "At least one payment is required for CONTADO sales"})
		return
	}

	// ========================================
	// INICIAR TRANSACCIÓN
	// ========================================
	tx, err := config.DB.Begin()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to start transaction"})
		return
	}
	// defer rollback si hay error (si commit tiene éxito, rollback no hace nada)
	defer tx.Rollback()

	// ========================================
	// VALIDAR STOCK DISPONIBLE (CON SOPORTE DUAL UNIT)
	// ========================================
	for _, detalle := range req.Detalles {
		// Obtener información del producto para saber si tiene unidad dual
		var unidadMedida, unidadMedidaSecundaria sql.NullString
		var factorConversion sql.NullFloat64
		queryProducto := "SELECT unidad_medida, unidad_medida_secundaria, factor_conversion FROM productos WHERE id_producto = $1"
		err := tx.QueryRow(queryProducto, detalle.IDProducto).Scan(&unidadMedida, &unidadMedidaSecundaria, &factorConversion)

		if err != nil {
			if err == sql.ErrNoRows {
				c.JSON(http.StatusBadRequest, gin.H{"error": "Product not found", "id_producto": detalle.IDProducto})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get product info"})
			return
		}

		// Determinar en qué unidad se está vendiendo
		// Si unidad_vendida no está especificada, se asume unidad principal
		unidadVenta := unidadMedida.String
		if detalle.UnidadVendida != nil && *detalle.UnidadVendida != "" {
			unidadVenta = *detalle.UnidadVendida
		}

		// Obtener stock disponible (ambas cantidades)
		var stockPrincipal, stockSecundario sql.NullFloat64
		queryStock := "SELECT COALESCE(cantidad_principal, 0), COALESCE(cantidad_secundaria, 0) FROM inventario WHERE id_sucursal = $1 AND id_producto = $2"
		err = tx.QueryRow(queryStock, req.IDSucursal, detalle.IDProducto).Scan(&stockPrincipal, &stockSecundario)

		if err != nil && err != sql.ErrNoRows {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to check stock"})
			return
		}

		// Validar stock según la unidad de venta
		esPrincipal := (unidadVenta == unidadMedida.String)

		if esPrincipal {
			// Vendiendo en unidad principal (ej: kg)
			if !stockPrincipal.Valid || stockPrincipal.Float64 < detalle.Cantidad {
				c.JSON(http.StatusBadRequest, gin.H{
					"error":               "Insufficient stock (primary unit)",
					"id_producto":         detalle.IDProducto,
					"unidad":              unidadMedida.String,
					"stock_disponible":    stockPrincipal.Float64,
					"cantidad_solicitada": detalle.Cantidad,
				})
				return
			}
		} else {
			// Vendiendo en unidad secundaria (ej: piezas)
			if !stockSecundario.Valid || stockSecundario.Float64 < detalle.Cantidad {
				c.JSON(http.StatusBadRequest, gin.H{
					"error":               "Insufficient stock (secondary unit)",
					"id_producto":         detalle.IDProducto,
					"unidad":              unidadMedidaSecundaria.String,
					"stock_disponible":    stockSecundario.Float64,
					"cantidad_solicitada": detalle.Cantidad,
				})
				return
			}
		}
	}

	// ========================================
	// VALIDAR LÍMITE DE CRÉDITO (si es venta a crédito)
	// ========================================
	if req.TipoVenta == "CREDITO" && req.IDCliente != nil {
		var tieneCredito bool
		var limiteCredito, saldoPendiente float64

		queryCliente := "SELECT COALESCE(tiene_credito, false), COALESCE(limite_credito, 0), COALESCE(saldo_pendiente, 0) FROM clientes WHERE id_cliente = $1"
		err := tx.QueryRow(queryCliente, *req.IDCliente).Scan(&tieneCredito, &limiteCredito, &saldoPendiente)

		if err != nil {
			if err == sql.ErrNoRows {
				c.JSON(http.StatusBadRequest, gin.H{"error": "Cliente not found"})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to check cliente credit"})
			return
		}

		if !tieneCredito {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Cliente does not have credit enabled"})
			return
		}

		// Calcular el total de la venta
		var subtotal float64
		for _, detalle := range req.Detalles {
			subtotal += detalle.Cantidad * detalle.PrecioUnitario
		}
		total := subtotal - req.Descuento

		// Verificar si el nuevo saldo excede el límite
		nuevoSaldo := saldoPendiente + total
		if nuevoSaldo > limiteCredito {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Credit limit exceeded",
				"limite_credito": limiteCredito,
				"saldo_actual": saldoPendiente,
				"monto_venta": total,
				"nuevo_saldo": nuevoSaldo,
			})
			return
		}
	}

	// ========================================
	// CALCULAR SUBTOTAL Y TOTAL
	// ========================================
	var subtotal float64
	for _, detalle := range req.Detalles {
		subtotal += detalle.Cantidad * detalle.PrecioUnitario
	}
	total := subtotal - req.Descuento

	// Validar que el total sea positivo
	if total < 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Total cannot be negative"})
		return
	}

	// ========================================
	// CREAR LA VENTA
	// ========================================
	var idVenta int
	queryVenta := `
		INSERT INTO ventas (id_sucursal, id_cliente, id_usuario, numero_boleta, subtotal, descuento, total, tipo_venta, estado, fecha_venta)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, CURRENT_TIMESTAMP)
		RETURNING id_venta
	`

	err = tx.QueryRow(queryVenta, req.IDSucursal, req.IDCliente, req.IDUsuario, req.NumeroBoleta, subtotal, req.Descuento, total, req.TipoVenta, "COMPLETADA").Scan(&idVenta)

	if err != nil {
		if strings.Contains(err.Error(), "foreign key") {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid sucursal, cliente or usuario ID"})
			return
		}
		if strings.Contains(err.Error(), "unique") || strings.Contains(err.Error(), "duplicate") {
			c.JSON(http.StatusConflict, gin.H{"error": "Numero boleta already exists"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create sale"})
		return
	}

	// ========================================
	// CREAR DETALLES DE VENTA (CON UNIDAD_VENDIDA)
	// ========================================
	queryDetalle := `
		INSERT INTO detalle_ventas (id_venta, id_producto, cantidad, precio_unitario, subtotal, unidad_vendida)
		VALUES ($1, $2, $3, $4, $5, $6)
	`

	for _, detalle := range req.Detalles {
		subtotalDetalle := detalle.Cantidad * detalle.PrecioUnitario
		_, err := tx.Exec(queryDetalle, idVenta, detalle.IDProducto, detalle.Cantidad, detalle.PrecioUnitario, subtotalDetalle, detalle.UnidadVendida)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create sale details"})
			return
		}
	}

	// ========================================
	// DESCONTAR DEL INVENTARIO (CON SOPORTE DUAL UNIT)
	// ========================================
	for _, detalle := range req.Detalles {
		// Obtener información del producto para calcular conversiones
		var unidadMedida, unidadMedidaSecundaria sql.NullString
		var factorConversion sql.NullFloat64
		queryProducto := "SELECT unidad_medida, unidad_medida_secundaria, factor_conversion FROM productos WHERE id_producto = $1"
		err := tx.QueryRow(queryProducto, detalle.IDProducto).Scan(&unidadMedida, &unidadMedidaSecundaria, &factorConversion)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get product info for inventory update"})
			return
		}

		// Determinar en qué unidad se vendió
		unidadVenta := unidadMedida.String
		if detalle.UnidadVendida != nil && *detalle.UnidadVendida != "" {
			unidadVenta = *detalle.UnidadVendida
		}

		esPrincipal := (unidadVenta == unidadMedida.String)

		// Si el producto NO tiene dual unit, usar lógica simple
		if !unidadMedidaSecundaria.Valid || !factorConversion.Valid {
			queryUpdate := `
				UPDATE inventario
				SET cantidad_principal = cantidad_principal - $1, fecha_actualizacion = NOW()
				WHERE id_sucursal = $2 AND id_producto = $3
			`
			_, err := tx.Exec(queryUpdate, detalle.Cantidad, req.IDSucursal, detalle.IDProducto)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update inventory"})
				return
			}
			continue
		}

		// Si el producto SÍ tiene dual unit, actualizar ambas cantidades
		if esPrincipal {
			// Venta por peso (unidad principal): descontar peso + calcular piezas
			cantSecundaria := detalle.Cantidad * factorConversion.Float64

			queryUpdate := `
				UPDATE inventario
				SET cantidad_principal = cantidad_principal - $1,
				    cantidad_secundaria = CASE
				        WHEN cantidad_secundaria IS NOT NULL THEN cantidad_secundaria - $2
				        ELSE NULL
				    END,
				    fecha_actualizacion = NOW()
				WHERE id_sucursal = $3 AND id_producto = $4
			`
			_, err := tx.Exec(queryUpdate, detalle.Cantidad, cantSecundaria, req.IDSucursal, detalle.IDProducto)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update inventory (dual primary)"})
				return
			}
		} else {
			// Venta por piezas (unidad secundaria): descontar piezas + calcular peso
			cantPrincipal := detalle.Cantidad / factorConversion.Float64

			queryUpdate := `
				UPDATE inventario
				SET cantidad_principal = cantidad_principal - $1,
				    cantidad_secundaria = cantidad_secundaria - $2,
				    fecha_actualizacion = NOW()
				WHERE id_sucursal = $3 AND id_producto = $4
			`
			_, err := tx.Exec(queryUpdate, cantPrincipal, detalle.Cantidad, req.IDSucursal, detalle.IDProducto)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update inventory (dual secondary)"})
				return
			}
		}
	}

	// ========================================
	// CREAR MOVIMIENTOS DE INVENTARIO (AUDITORÍA CON DUAL UNIT)
	// ========================================
	for _, detalle := range req.Detalles {
		// Obtener información del producto
		var unidadMedida, unidadMedidaSecundaria sql.NullString
		var factorConversion sql.NullFloat64
		queryProducto := "SELECT unidad_medida, unidad_medida_secundaria, factor_conversion FROM productos WHERE id_producto = $1"
		err := tx.QueryRow(queryProducto, detalle.IDProducto).Scan(&unidadMedida, &unidadMedidaSecundaria, &factorConversion)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get product info for movement"})
			return
		}

		observaciones := sql.NullString{
			String: "Venta #" + string(rune(req.NumeroBoleta)),
			Valid:  true,
		}

		// Determinar unidad vendida
		unidadVenta := unidadMedida.String
		if detalle.UnidadVendida != nil && *detalle.UnidadVendida != "" {
			unidadVenta = *detalle.UnidadVendida
		}

		esPrincipal := (unidadVenta == unidadMedida.String)

		// Si NO tiene dual unit, usar lógica simple
		if !unidadMedidaSecundaria.Valid || !factorConversion.Valid {
			queryMovimiento := `
				INSERT INTO movimientos_inventario (id_sucursal, id_producto, id_usuario, tipo, cantidad_principal, unidad_afectada, observaciones)
				VALUES ($1, $2, $3, $4, $5, $6, $7)
			`
			_, err := tx.Exec(queryMovimiento, req.IDSucursal, detalle.IDProducto, req.IDUsuario, "SALIDA", -detalle.Cantidad, "PRINCIPAL", observaciones)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create inventory movement"})
				return
			}
			continue
		}

		// Si SÍ tiene dual unit, registrar ambas cantidades
		var cantPrincipal, cantSecundaria float64
		if esPrincipal {
			// Vendió por peso
			cantPrincipal = detalle.Cantidad
			cantSecundaria = detalle.Cantidad * factorConversion.Float64
		} else {
			// Vendió por piezas
			cantPrincipal = detalle.Cantidad / factorConversion.Float64
			cantSecundaria = detalle.Cantidad
		}

		queryMovimiento := `
			INSERT INTO movimientos_inventario (id_sucursal, id_producto, id_usuario, tipo, cantidad_principal, cantidad_secundaria, unidad_afectada, observaciones)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		`
		_, err = tx.Exec(queryMovimiento, req.IDSucursal, detalle.IDProducto, req.IDUsuario, "SALIDA", -cantPrincipal, -cantSecundaria, "AMBAS", observaciones)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create inventory movement (dual)"})
			return
		}
	}

	// ========================================
	// CREAR PAGOS (solo para ventas al CONTADO)
	// ========================================
	if req.TipoVenta == "CONTADO" {
		queryPago := `
			INSERT INTO pagos_venta (id_venta, id_medio_pago, monto, fecha_pago)
			VALUES ($1, $2, $3, CURRENT_TIMESTAMP)
		`

		for _, pago := range req.Pagos {
			_, err := tx.Exec(queryPago, idVenta, pago.IDMedioPago, pago.Monto)

			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create payment"})
				return
			}
		}
	}

	// ========================================
	// ACTUALIZAR SALDO DEL CLIENTE (solo para ventas a CRÉDITO)
	// ========================================
	if req.TipoVenta == "CREDITO" && req.IDCliente != nil {
		queryUpdateSaldo := `
			UPDATE clientes
			SET saldo_pendiente = saldo_pendiente + $1
			WHERE id_cliente = $2
		`

		_, err := tx.Exec(queryUpdateSaldo, total, *req.IDCliente)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update cliente balance"})
			return
		}
	}

	// ========================================
	// COMMIT DE LA TRANSACCIÓN
	// ========================================
	if err := tx.Commit(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to commit transaction"})
		return
	}

	// ========================================
	// RESPUESTA EXITOSA
	// ========================================
	response := models.CompleteSaleResponse{
		IDVenta:          idVenta,
		NumeroBoleta:     req.NumeroBoleta,
		Subtotal:         subtotal,
		Descuento:        req.Descuento,
		Total:            total,
		TipoVenta:        req.TipoVenta,
		Estado:           "COMPLETADA",
		CantidadDetalles: len(req.Detalles),
		CantidadPagos:    len(req.Pagos),
		Message:          "Sale completed successfully",
	}

	c.JSON(http.StatusCreated, response)
}

// GetCompleteSaleDetails - Obtener una venta completa con todos sus datos relacionados (JOINs)
// Retorna: venta + sucursal + cliente + usuario + detalles (con productos) + pagos (con medios)
func GetCompleteSaleDetails(c *gin.Context) {

	id := c.Param("id")

	// ========================================
	// 1. OBTENER DATOS PRINCIPALES DE LA VENTA CON JOINS
	// ========================================
	var sale models.CompleteSaleDetails
	var clienteID *int
	var clienteRUT, clienteNombre, clienteTelefono, clienteEmail *string
	var clienteTieneCredito *bool
	var clienteLimiteCredito, clienteSaldoPendiente *float64

	querySale := `
		SELECT
			v.id_venta, v.numero_boleta, v.subtotal, v.descuento, v.total,
			v.tipo_venta, v.estado, v.fecha_venta, v.created_at,
			-- Sucursal
			s.id_sucursal, s.codigo, s.nombre, s.direccion, s.telefono,
			-- Cliente (nullable)
			c.id_cliente, c.rut, c.nombre, c.telefono, c.email,
			c.tiene_credito, c.limite_credito, c.saldo_pendiente,
			-- Usuario
			u.id_usuario, u.username, u.nombre, u.rol, u.id_sucursal
		FROM ventas v
		INNER JOIN sucursales s ON v.id_sucursal = s.id_sucursal
		LEFT JOIN clientes c ON v.id_cliente = c.id_cliente
		INNER JOIN usuarios u ON v.id_usuario = u.id_usuario
		WHERE v.id_venta = $1
	`

	err := config.DB.QueryRow(querySale, id).Scan(
		&sale.IDVenta, &sale.NumeroBoleta, &sale.Subtotal, &sale.Descuento, &sale.Total,
		&sale.TipoVenta, &sale.Estado, &sale.FechaVenta, &sale.CreatedAt,
		// Sucursal
		&sale.Sucursal.IDSucursal, &sale.Sucursal.Codigo, &sale.Sucursal.Nombre,
		&sale.Sucursal.Direccion, &sale.Sucursal.Telefono,
		// Cliente
		&clienteID, &clienteRUT, &clienteNombre, &clienteTelefono, &clienteEmail,
		&clienteTieneCredito, &clienteLimiteCredito, &clienteSaldoPendiente,
		// Usuario
		&sale.Usuario.IDUsuario, &sale.Usuario.Username, &sale.Usuario.Nombre,
		&sale.Usuario.Rol, &sale.Usuario.IDSucursal,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "Sale not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch sale"})
		return
	}

	// Construir cliente si existe
	if clienteID != nil && clienteNombre != nil {
		sale.Cliente = &models.ClienteInfo{
			IDCliente:      *clienteID,
			RUT:            clienteRUT,
			Nombre:         *clienteNombre,
			Telefono:       clienteTelefono,
			Email:          clienteEmail,
			TieneCredito:   clienteTieneCredito,
			LimiteCredito:  clienteLimiteCredito,
			SaldoPendiente: clienteSaldoPendiente,
		}
	}

	// ========================================
	// 2. OBTENER DETALLES DE VENTA CON PRODUCTOS
	// ========================================
	queryDetalles := `
		SELECT
			dv.id_detalle, dv.cantidad, dv.precio_unitario, dv.subtotal,
			-- Producto
			p.id_producto, p.codigo, p.nombre, p.unidad_medida, p.id_categoria,
			-- Categoría
			cat.nombre
		FROM detalle_ventas dv
		INNER JOIN productos p ON dv.id_producto = p.id_producto
		INNER JOIN categorias cat ON p.id_categoria = cat.id_categoria
		WHERE dv.id_venta = $1
		ORDER BY dv.id_detalle
	`

	rowsDetalles, err := config.DB.Query(queryDetalles, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch sale details"})
		return
	}
	defer rowsDetalles.Close()

	sale.Detalles = []models.DetalleVentaEnriquecido{}
	for rowsDetalles.Next() {
		var detalle models.DetalleVentaEnriquecido
		var categoriaNombre string

		err := rowsDetalles.Scan(
			&detalle.IDDetalle, &detalle.Cantidad, &detalle.PrecioUnitario, &detalle.Subtotal,
			&detalle.Producto.IDProducto, &detalle.Producto.Codigo, &detalle.Producto.Nombre,
			&detalle.Producto.UnidadMedida, &detalle.Producto.IDCategoria,
			&categoriaNombre,
		)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to scan sale detail"})
			return
		}

		detalle.Producto.Categoria = &categoriaNombre
		sale.Detalles = append(sale.Detalles, detalle)
	}

	// ========================================
	// 3. OBTENER PAGOS CON MEDIOS DE PAGO
	// ========================================
	queryPagos := `
		SELECT
			pv.id_pago, pv.monto, pv.fecha_pago,
			-- Medio de pago
			mp.id_medio_pago, mp.codigo, mp.nombre
		FROM pagos_venta pv
		INNER JOIN medios_pago mp ON pv.id_medio_pago = mp.id_medio_pago
		WHERE pv.id_venta = $1
		ORDER BY pv.id_pago
	`

	rowsPagos, err := config.DB.Query(queryPagos, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch payments"})
		return
	}
	defer rowsPagos.Close()

	sale.Pagos = []models.PagoVentaEnriquecido{}
	for rowsPagos.Next() {
		var pago models.PagoVentaEnriquecido

		err := rowsPagos.Scan(
			&pago.IDPago, &pago.Monto, &pago.FechaPago,
			&pago.MedioPago.IDMedioPago, &pago.MedioPago.Codigo, &pago.MedioPago.Nombre,
		)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to scan payment"})
			return
		}

		sale.Pagos = append(sale.Pagos, pago)
	}

	// ========================================
	// 4. RETORNAR RESPUESTA COMPLETA
	// ========================================
	c.JSON(http.StatusOK, sale)
}
