package controllers

import (
	"crud-carniceria/config"
	"crud-carniceria/models"
	"database/sql"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// CreateProduct - Crear un nuevo producto en la base de datos
func CreateProduct(c *gin.Context) {

	// Creamos una variable para guardar el producto que viene en el JSON
	var product models.Product

	// ShouldBindJSON convierte el JSON del request a la estructura Product
	// Si el JSON está mal formado o faltan campos, devuelve error
	if err := c.ShouldBindJSON(&product); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Validaciones de campos requeridos
	if product.Codigo == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Product code is required"})
		return
	}
	if product.Nombre == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Product name is required"})
		return
	}
	if product.IDCategoria <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Valid category ID is required"})
		return
	}
	if product.PrecioVenta < 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Price cannot be negative"})
		return
	}

	// VALIDACIONES PARA DUAL UNIT
	// Si hay unidad secundaria, DEBE haber factor de conversión
	if product.UnidadMedidaSecundaria != nil && product.FactorConversion == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "factor_conversion is required when using secondary unit"})
		return
	}
	// Si hay factor de conversión, DEBE haber unidad secundaria
	if product.FactorConversion != nil && product.UnidadMedidaSecundaria == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "unidad_medida_secundaria is required when using conversion factor"})
		return
	}
	// El factor de conversión debe ser > 0
	if product.FactorConversion != nil && *product.FactorConversion <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "factor_conversion must be greater than 0"})
		return
	}
	// Las unidades principal y secundaria deben ser diferentes
	if product.UnidadMedida != nil && product.UnidadMedidaSecundaria != nil {
		if *product.UnidadMedida == *product.UnidadMedidaSecundaria {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Primary and secondary units must be different"})
			return
		}
	}

	// Si activo no fue enviado, establecer true por defecto
	if product.Activo == nil {
		activo := true
		product.Activo = &activo
	}

	// Query SQL ACTUALIZADA con campos de dual unit
	// RETURNING id_producto nos devuelve el ID que PostgreSQL generó automáticamente
	query := `INSERT INTO productos
		(codigo, nombre, id_categoria, precio_venta, precio_costo, unidad_medida, stock_minimo, activo,
		 unidad_medida_secundaria, factor_conversion, conversion_es_aproximada)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		RETURNING id_producto`

	// Ejecutamos la query y guardamos el ID generado en product.IDProducto
	err := config.DB.QueryRow(
		query,
		product.Codigo, product.Nombre, product.IDCategoria,
		product.PrecioVenta, product.PrecioCosto, product.UnidadMedida,
		product.StockMinimo, product.Activo,
		product.UnidadMedidaSecundaria, product.FactorConversion, product.ConversionEsAproximada,
	).Scan(&product.IDProducto)

	// Si hubo un error al insertar
	if err != nil {
		// Verificar si es un error de foreign key (categoría no existe)
		if strings.Contains(err.Error(), "foreign key") || strings.Contains(err.Error(), "fk_") {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid category ID"})
			return
		}
		// Verificar si es un error de unique constraint (código duplicado)
		if strings.Contains(err.Error(), "unique") || strings.Contains(err.Error(), "duplicate") {
			c.JSON(http.StatusConflict, gin.H{"error": "Product code already exists"})
			return
		}
		// Otros errores de base de datos
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create product"})
		return
	}

	// Todo salió bien, devolvemos el producto creado con su ID
	c.JSON(http.StatusCreated, product)

}

// GetAllProducts - Obtener todos los productos ACTIVOS de la base de datos
func GetAllProducts(c *gin.Context) {

	// Creamos un slice (lista) vacío para guardar todos los productos
	var products []models.Product

	// Query SQL ACTUALIZADA para traer solo los productos activos con campos de dual unit
	// WHERE activo = true filtra solo los productos que NO han sido "eliminados" (soft delete)
	query := `SELECT
		id_producto, codigo, nombre, id_categoria, precio_venta, precio_costo,
		unidad_medida, stock_minimo, activo, created_at, updated_at,
		unidad_medida_secundaria, factor_conversion, conversion_es_aproximada
		FROM productos WHERE activo = true`

	// Query devuelve múltiples filas, por eso usamos Query() en vez de QueryRow()
	rows, err := config.DB.Query(query)

	// Si hubo error al ejecutar la consulta
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch products"})
		return
	}

	// defer significa "ejecuta esto al final de la función"
	// Cerramos rows para liberar la conexión a la base de datos
	defer rows.Close()

	// Recorremos cada fila (cada producto) que nos devolvió la base de datos
	for rows.Next() {
		// Variable temporal para guardar cada producto
		var product models.Product

		// Scan lee los datos de la fila actual y los guarda en las variables
		// El orden DEBE coincidir con el orden del SELECT (ACTUALIZADO con campos dual unit)
		err := rows.Scan(
			&product.IDProducto,
			&product.Codigo,
			&product.Nombre,
			&product.IDCategoria,
			&product.PrecioVenta,
			&product.PrecioCosto,
			&product.UnidadMedida,
			&product.StockMinimo,
			&product.Activo,
			&product.CreatedAt,
			&product.UpdatedAt,
			&product.UnidadMedidaSecundaria,
			&product.FactorConversion,
			&product.ConversionEsAproximada,
		)

		// Si hubo error leyendo esta fila
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to scan product"})
			return
		}

		// Agregamos este producto a la lista de productos
		products = append(products, product)
	}

	// Verificamos si hubo algún error durante la iteración
	if err = rows.Err(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error iterating products"})
		return
	}

	// Devolvemos la lista completa de productos en formato JSON
	c.JSON(http.StatusOK, products)
}

// GetProduct - Obtener UN SOLO producto por su ID
func GetProduct(c *gin.Context) {

	// Obtenemos el parámetro "id" de la URL
	// Ejemplo: /productos/5 → id = "5"
	id := c.Param("id")

	// Variable para guardar el producto que encontremos
	var product models.Product

	// Query SQL ACTUALIZADA para buscar el producto con ese ID específico (incluye dual unit)
	// WHERE id_producto = $1 filtra por el ID
	query := `SELECT
		id_producto, codigo, nombre, id_categoria, precio_venta, precio_costo,
		unidad_medida, stock_minimo, activo, created_at, updated_at,
		unidad_medida_secundaria, factor_conversion, conversion_es_aproximada
		FROM productos WHERE id_producto = $1`

	// QueryRow ejecuta la query y esperamos UNA SOLA fila
	// Scan guarda los datos en las variables del producto
	err := config.DB.QueryRow(query, id).Scan(
		&product.IDProducto,
		&product.Codigo,
		&product.Nombre,
		&product.IDCategoria,
		&product.PrecioVenta,
		&product.PrecioCosto,
		&product.UnidadMedida,
		&product.StockMinimo,
		&product.Activo,
		&product.CreatedAt,
		&product.UpdatedAt,
		&product.UnidadMedidaSecundaria,
		&product.FactorConversion,
		&product.ConversionEsAproximada,
	)

	// Si hubo error al buscar el producto
	if err != nil {
		// Si no se encontró el producto (sql.ErrNoRows)
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "Product not found"})
			return
		}
		// Otros errores de base de datos
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch product"})
		return
	}

	// Producto encontrado, lo devolvemos
	c.JSON(http.StatusOK, product)
}

// UpdateProduct - Actualizar un producto existente
func UpdateProduct(c *gin.Context) {

	// Obtenemos el ID del producto a actualizar desde la URL
	id := c.Param("id")

	// Variable para guardar los nuevos datos que vienen en el JSON
	var product models.Product

	// Convertimos el JSON del request a la estructura Product
	if err := c.ShouldBindJSON(&product); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// VALIDACIONES PARA DUAL UNIT
	if product.UnidadMedidaSecundaria != nil && product.FactorConversion == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "factor_conversion is required when using secondary unit"})
		return
	}
	if product.FactorConversion != nil && product.UnidadMedidaSecundaria == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "unidad_medida_secundaria is required when using conversion factor"})
		return
	}
	if product.FactorConversion != nil && *product.FactorConversion <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "factor_conversion must be greater than 0"})
		return
	}
	if product.UnidadMedida != nil && product.UnidadMedidaSecundaria != nil {
		if *product.UnidadMedida == *product.UnidadMedidaSecundaria {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Primary and secondary units must be different"})
			return
		}
	}

	// Query SQL ACTUALIZADA para actualizar el producto (incluye campos dual unit)
	// UPDATE modifica los datos, WHERE id_producto = $1 especifica cuál producto
	query := `UPDATE productos SET
		codigo = $2, nombre = $3, id_categoria = $4, precio_venta = $5, precio_costo = $6,
		unidad_medida = $7, stock_minimo = $8, activo = $9,
		unidad_medida_secundaria = $10, factor_conversion = $11, conversion_es_aproximada = $12,
		updated_at = NOW()
		WHERE id_producto = $1`

	// Ejecutamos la query
	result, err := config.DB.Exec(
		query, id,
		product.Codigo, product.Nombre, product.IDCategoria,
		product.PrecioVenta, product.PrecioCosto, product.UnidadMedida,
		product.StockMinimo, product.Activo,
		product.UnidadMedidaSecundaria, product.FactorConversion, product.ConversionEsAproximada,
	)

	// Si hubo error ejecutando la query
	if err != nil {
		// Verificar si es un error de foreign key (categoría no existe)
		if strings.Contains(err.Error(), "foreign key") || strings.Contains(err.Error(), "fk_") {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid category ID"})
			return
		}
		// Verificar si es un error de unique constraint (código duplicado)
		if strings.Contains(err.Error(), "unique") || strings.Contains(err.Error(), "duplicate") {
			c.JSON(http.StatusConflict, gin.H{"error": "Product code already exists"})
			return
		}
		// Otros errores de base de datos
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update product"})
		return
	}

	// RowsAffected nos dice cuántas filas se modificaron
	// Si es 0, significa que no existía un producto con ese ID
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to check update result"})
		return
	}

	// Si no se modificó ninguna fila, el producto no existe
	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Product not found"})
		return
	}

	// Todo salió bien, devolvemos mensaje de éxito
	c.JSON(http.StatusOK, gin.H{"message": "Product updated successfully"})
}

// DeleteProduct - "Eliminar" un producto (SOFT DELETE)
// En lugar de borrar físicamente el registro de la base de datos,
// solo lo marcamos como inactivo (activo = false)
func DeleteProduct(c *gin.Context) {

	// Obtenemos el ID del producto a "eliminar" desde la URL
	id := c.Param("id")

	// Query SQL para hacer SOFT DELETE (no borramos, solo marcamos como inactivo)
	// UPDATE cambia el campo "activo" de true a false
	// Tambien actualizamos la fecha de modificación con NOW()
	// Esto es más seguro porque:
	// 1. No perdemos datos históricos
	// 2. No rompemos relaciones con otras tablas (como inventario)
	// 3. Podemos "recuperar" el producto después si es necesario
	query := "UPDATE productos SET activo = false, updated_at = NOW() WHERE id_producto = $1"

	// Ejecutamos la query de "eliminación suave"
	result, err := config.DB.Exec(query, id)

	// Si hubo error al ejecutar
	// Mostramos el error REAL de PostgreSQL para saber qué está pasando
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Verificamos cuántas filas se modificaron
	// Si es 0, significa que no existía un producto con ese ID
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to check delete result"})
		return
	}

	// Si no se modificó ninguna fila, el producto no existía
	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Product not found"})
		return
	}

	// Producto "eliminado" exitosamente (marcado como inactivo)
	c.JSON(http.StatusOK, gin.H{"message": "Product deleted successfully"})
}

// GetProductStockBySucursal - Obtener el stock de un producto en todas las sucursales
// Retorna información completa del producto + su categoría + stock por sucursal
func GetProductStockBySucursal(c *gin.Context) {

	id := c.Param("id")

	// ========================================
	// 1. OBTENER DATOS DEL PRODUCTO CON CATEGORÍA
	// ========================================
	var product models.ProductStockBySucursal

	queryProduct := `
		SELECT
			p.id_producto, p.codigo, p.nombre, p.precio_venta, p.precio_costo,
			p.unidad_medida, p.stock_minimo,
			-- Categoría
			c.id_categoria, c.nombre, c.dias_vida_util
		FROM productos p
		INNER JOIN categorias c ON p.id_categoria = c.id_categoria
		WHERE p.id_producto = $1 AND p.activo = true
	`

	err := config.DB.QueryRow(queryProduct, id).Scan(
		&product.IDProducto, &product.Codigo, &product.Nombre,
		&product.PrecioVenta, &product.PrecioCosto, &product.UnidadMedida, &product.StockMinimo,
		&product.Categoria.IDCategoria, &product.Categoria.Nombre, &product.Categoria.DiasVidaUtil,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "Product not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch product"})
		return
	}

	// ========================================
	// 2. OBTENER STOCK EN TODAS LAS SUCURSALES
	// ========================================
	queryStock := `
		SELECT
			s.id_sucursal, s.nombre,
			COALESCE(i.cantidad, 0), i.fecha_actualizacion
		FROM sucursales s
		LEFT JOIN inventario i ON s.id_sucursal = i.id_sucursal AND i.id_producto = $1
		WHERE s.activa = true
		ORDER BY s.nombre
	`

	rowsStock, err := config.DB.Query(queryStock, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch stock"})
		return
	}
	defer rowsStock.Close()

	product.Stock = []models.StockPorSucursal{}
	product.StockTotal = 0

	for rowsStock.Next() {
		var stock models.StockPorSucursal

		err := rowsStock.Scan(
			&stock.IDSucursal, &stock.NombreSucursal,
			&stock.Cantidad, &stock.FechaActualizacion,
		)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to scan stock"})
			return
		}

		// Calcular si está bajo stock mínimo
		if product.StockMinimo != nil {
			stock.BajoStockMinimo = stock.Cantidad < *product.StockMinimo
		} else {
			stock.BajoStockMinimo = false
		}

		product.StockTotal += stock.Cantidad
		product.Stock = append(product.Stock, stock)
	}

	// ========================================
	// 3. RETORNAR RESPUESTA COMPLETA
	// ========================================
	c.JSON(http.StatusOK, product)
}

// GetAllProductsWithCategory - Obtener todos los productos con información de categoría
// Mejora del GET /productos original con JOIN a categorías
func GetAllProductsWithCategory(c *gin.Context) {

	var products []models.ProductWithCategory

	// Query con JOIN para traer la categoría
	query := `
		SELECT
			p.id_producto, p.codigo, p.nombre, p.precio_venta, p.precio_costo,
			p.unidad_medida, p.stock_minimo, p.activo, p.created_at, p.updated_at,
			-- Categoría
			c.id_categoria, c.nombre, c.dias_vida_util
		FROM productos p
		INNER JOIN categorias c ON p.id_categoria = c.id_categoria
		WHERE p.activo = true
		ORDER BY p.nombre
	`

	rows, err := config.DB.Query(query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch products"})
		return
	}
	defer rows.Close()

	for rows.Next() {
		var product models.ProductWithCategory

		err := rows.Scan(
			&product.IDProducto, &product.Codigo, &product.Nombre,
			&product.PrecioVenta, &product.PrecioCosto, &product.UnidadMedida,
			&product.StockMinimo, &product.Activo, &product.CreatedAt, &product.UpdatedAt,
			&product.Categoria.IDCategoria, &product.Categoria.Nombre, &product.Categoria.DiasVidaUtil,
		)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to scan product"})
			return
		}

		products = append(products, product)
	}

	if err = rows.Err(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error iterating products"})
		return
	}

	c.JSON(http.StatusOK, products)
}
