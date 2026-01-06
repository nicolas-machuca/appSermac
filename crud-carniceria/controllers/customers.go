package controllers

import (
	"crud-carniceria/config"
	"crud-carniceria/models"
	"database/sql"
	"net/http"

	"github.com/gin-gonic/gin"
)

// CreateCustomer - Crear un nuevo cliente en la base de datos
func CreateCustomer(c *gin.Context) {

	// Creamos una variable para guardar el cliente que viene en el JSON
	var customer models.Customer

	// ShouldBindJSON convierte el JSON del request a la estructura Customer
	// Si el JSON está mal formado o faltan campos, devuelve error
	if err := c.ShouldBindJSON(&customer); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Query SQL para insertar el cliente en la base de datos
	// RETURNING id_cliente nos devuelve el ID que PostgreSQL generó automáticamente
	// rut, telefono, email, tiene_credito, limite_credito, saldo_pendiente, activo son opcionales (nullable)
	query := "INSERT INTO clientes (rut, nombre, telefono, email, tiene_credito, limite_credito, saldo_pendiente, activo) VALUES ($1, $2, $3, $4, $5, $6, $7, $8) RETURNING id_cliente"

	// Ejecutamos la query y guardamos el ID generado en customer.IDCliente
	err := config.DB.QueryRow(query, customer.RUT, customer.Nombre, customer.Telefono, customer.Email, customer.TieneCredito, customer.LimiteCredito, customer.SaldoPendiente, customer.Activo).Scan(&customer.IDCliente)

	// Si hubo un error al insertar (ej: error de conexión)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Todo salió bien, devolvemos el cliente creado con su ID
	c.JSON(http.StatusCreated, customer)
}

// GetAllCustomers - Obtener todos los clientes ACTIVOS de la base de datos
func GetAllCustomers(c *gin.Context) {

	// Creamos un slice (lista) vacío para guardar todos los clientes
	var customers []models.Customer

	// Query SQL para traer solo los clientes activos
	// WHERE activo = true filtra solo los clientes que NO han sido "eliminados" (soft delete)
	query := "SELECT id_cliente, rut, nombre, telefono, email, tiene_credito, limite_credito, saldo_pendiente, activo, created_at FROM clientes WHERE activo = true"

	// Query devuelve múltiples filas, por eso usamos Query() en vez de QueryRow()
	rows, err := config.DB.Query(query)

	// Si hubo error al ejecutar la consulta
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// defer significa "ejecuta esto al final de la función"
	// Cerramos rows para liberar la conexión a la base de datos
	defer rows.Close()

	// Recorremos cada fila (cada cliente) que nos devolvió la base de datos
	for rows.Next() {
		// Variable temporal para guardar cada cliente
		var customer models.Customer

		// Scan lee los datos de la fila actual y los guarda en las variables
		// El orden DEBE coincidir con el orden del SELECT
		err := rows.Scan(
			&customer.IDCliente,
			&customer.RUT,
			&customer.Nombre,
			&customer.Telefono,
			&customer.Email,
			&customer.TieneCredito,
			&customer.LimiteCredito,
			&customer.SaldoPendiente,
			&customer.Activo,
			&customer.CreatedAt,
		)

		// Si hubo error leyendo esta fila
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		// Agregamos este cliente a la lista de clientes
		customers = append(customers, customer)
	}

	// Verificamos si hubo algún error durante la iteración
	if err = rows.Err(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Devolvemos la lista completa de clientes en formato JSON
	c.JSON(http.StatusOK, customers)
}

// GetCustomer - Obtener UN SOLO cliente por su ID
func GetCustomer(c *gin.Context) {

	// Obtenemos el parámetro "id" de la URL
	// Ejemplo: /clientes/5 → id = "5"
	id := c.Param("id")

	// Variable para guardar el cliente que encontremos
	var customer models.Customer

	// Query SQL para buscar el cliente con ese ID específico
	// WHERE id_cliente = $1 filtra por el ID
	query := "SELECT id_cliente, rut, nombre, telefono, email, tiene_credito, limite_credito, saldo_pendiente, activo, created_at FROM clientes WHERE id_cliente = $1"

	// QueryRow ejecuta la query y esperamos UNA SOLA fila
	// Scan guarda los datos en las variables del cliente
	err := config.DB.QueryRow(query, id).Scan(
		&customer.IDCliente,
		&customer.RUT,
		&customer.Nombre,
		&customer.Telefono,
		&customer.Email,
		&customer.TieneCredito,
		&customer.LimiteCredito,
		&customer.SaldoPendiente,
		&customer.Activo,
		&customer.CreatedAt,
	)

	// Si hubo error (puede ser que no exista ese ID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Customer not found"})
		return
	}

	// Cliente encontrado, lo devolvemos
	c.JSON(http.StatusOK, customer)
}

// UpdateCustomer - Actualizar un cliente existente
func UpdateCustomer(c *gin.Context) {

	// Obtenemos el ID del cliente a actualizar desde la URL
	id := c.Param("id")

	// Variable para guardar los nuevos datos que vienen en el JSON
	var customer models.Customer

	// Convertimos el JSON del request a la estructura Customer
	if err := c.ShouldBindJSON(&customer); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Query SQL para actualizar el cliente
	// UPDATE modifica los datos, WHERE id_cliente = $1 especifica cuál cliente
	// Los $2, $3, $4... son los nuevos valores
	query := "UPDATE clientes SET rut = $2, nombre = $3, telefono = $4, email = $5, tiene_credito = $6, limite_credito = $7, saldo_pendiente = $8, activo = $9 WHERE id_cliente = $1"

	// Ejecutamos la query
	// Exec se usa cuando NO esperamos datos de vuelta (como INSERT, UPDATE, DELETE)
	result, err := config.DB.Exec(query, id, customer.RUT, customer.Nombre, customer.Telefono, customer.Email, customer.TieneCredito, customer.LimiteCredito, customer.SaldoPendiente, customer.Activo)

	// Si hubo error ejecutando la query
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// RowsAffected nos dice cuántas filas se modificaron
	// Si es 0, significa que no existía un cliente con ese ID
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Si no se modificó ninguna fila, el cliente no existe
	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Customer not found"})
		return
	}

	// Todo salió bien, devolvemos mensaje de éxito
	c.JSON(http.StatusOK, gin.H{"message": "Customer updated successfully"})
}

// DeleteCustomer - "Eliminar" un cliente (SOFT DELETE)
// En lugar de borrar físicamente el registro de la base de datos,
// solo lo marcamos como inactivo (activo = false)
func DeleteCustomer(c *gin.Context) {

	// Obtenemos el ID del cliente a "eliminar" desde la URL
	id := c.Param("id")

	// Query SQL para hacer SOFT DELETE (no borramos, solo marcamos como inactivo)
	// UPDATE cambia el campo "activo" de true a false
	// Esto es más seguro porque:
	// 1. No perdemos datos históricos de ventas del cliente
	// 2. No rompemos relaciones con otras tablas (ventas, abonos)
	// 3. Podemos "reactivar" el cliente después si es necesario
	query := "UPDATE clientes SET activo = false WHERE id_cliente = $1"

	// Ejecutamos la query de "eliminación suave"
	result, err := config.DB.Exec(query, id)

	// Si hubo error al ejecutar
	// Mostramos el error REAL de PostgreSQL para saber qué está pasando
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Verificamos cuántas filas se modificaron
	// Si es 0, significa que no existía un cliente con ese ID
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Si no se modificó ninguna fila, el cliente no existía
	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Customer not found"})
		return
	}

	// Cliente "eliminado" exitosamente (marcado como inactivo)
	c.JSON(http.StatusOK, gin.H{"message": "Customer deleted successfully"})
}

// GetCuentaCorriente - Obtener la cuenta corriente de un cliente
// Retorna: datos del cliente + resumen + movimientos (ventas a crédito y abonos)
func GetCuentaCorriente(c *gin.Context) {

	id := c.Param("id")

	var cuentaCorriente models.CuentaCorrienteCliente

	// ========================================
	// 1. OBTENER DATOS DEL CLIENTE
	// ========================================
	queryCliente := `
		SELECT
			id_cliente, rut, nombre, telefono, email,
			tiene_credito, limite_credito, saldo_pendiente
		FROM clientes
		WHERE id_cliente = $1 AND activo = true
	`

	err := config.DB.QueryRow(queryCliente, id).Scan(
		&cuentaCorriente.Cliente.IDCliente,
		&cuentaCorriente.Cliente.RUT,
		&cuentaCorriente.Cliente.Nombre,
		&cuentaCorriente.Cliente.Telefono,
		&cuentaCorriente.Cliente.Email,
		&cuentaCorriente.Cliente.TieneCredito,
		&cuentaCorriente.Cliente.LimiteCredito,
		&cuentaCorriente.Cliente.SaldoPendiente,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "Cliente not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch cliente"})
		return
	}

	// ========================================
	// 2. CALCULAR TOTALES
	// ========================================
	// Total de ventas a crédito
	queryTotalVentas := `
		SELECT COALESCE(SUM(total), 0)
		FROM ventas
		WHERE id_cliente = $1 AND tipo_venta = 'CREDITO'
	`
	err = config.DB.QueryRow(queryTotalVentas, id).Scan(&cuentaCorriente.TotalVentasCredito)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to calculate total sales"})
		return
	}

	// Total de abonos
	queryTotalAbonos := `
		SELECT COALESCE(SUM(monto), 0)
		FROM abonos
		WHERE id_cliente = $1
	`
	err = config.DB.QueryRow(queryTotalAbonos, id).Scan(&cuentaCorriente.TotalAbonos)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to calculate total abonos"})
		return
	}

	// Saldo actual
	if cuentaCorriente.Cliente.SaldoPendiente != nil {
		cuentaCorriente.SaldoActual = *cuentaCorriente.Cliente.SaldoPendiente
	} else {
		cuentaCorriente.SaldoActual = 0
	}

	// ========================================
	// 3. OBTENER MOVIMIENTOS (VENTAS + ABONOS)
	// ========================================
	// Unión de ventas y abonos ordenados por fecha
	queryMovimientos := `
		SELECT fecha, tipo, id_referencia, descripcion, debe, haber
		FROM (
			-- Ventas a crédito (aumentan el debe)
			SELECT
				fecha_venta as fecha,
				'VENTA' as tipo,
				id_venta as id_referencia,
				'Venta #' || numero_boleta as descripcion,
				total as debe,
				0 as haber
			FROM ventas
			WHERE id_cliente = $1 AND tipo_venta = 'CREDITO'

			UNION ALL

			-- Abonos (aumentan el haber)
			SELECT
				fecha_abono as fecha,
				'ABONO' as tipo,
				id_abono as id_referencia,
				COALESCE('Abono: ' || observaciones, 'Abono') as descripcion,
				0 as debe,
				monto as haber
			FROM abonos
			WHERE id_cliente = $1
		) movimientos
		ORDER BY fecha, tipo DESC
	`

	rows, err := config.DB.Query(queryMovimientos, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch movements"})
		return
	}
	defer rows.Close()

	cuentaCorriente.Movimientos = []models.MovimientoCuentaCorriente{}
	saldoAcumulado := 0.0

	for rows.Next() {
		var mov models.MovimientoCuentaCorriente

		err := rows.Scan(
			&mov.Fecha,
			&mov.Tipo,
			&mov.IDReferencia,
			&mov.Descripcion,
			&mov.Debe,
			&mov.Haber,
		)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to scan movement"})
			return
		}

		// Calcular saldo acumulado
		saldoAcumulado += mov.Debe - mov.Haber
		mov.Saldo = saldoAcumulado

		cuentaCorriente.Movimientos = append(cuentaCorriente.Movimientos, mov)
	}

	if err = rows.Err(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error iterating movements"})
		return
	}

	// ========================================
	// 4. RETORNAR RESPUESTA COMPLETA
	// ========================================
	c.JSON(http.StatusOK, cuentaCorriente)
}
