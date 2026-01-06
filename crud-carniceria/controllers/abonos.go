package controllers

import (
	"crud-carniceria/config"
	"crud-carniceria/models"
	"database/sql"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// CreateAbono - Crear un nuevo abono
// Este endpoint maneja la lógica de negocio:
// - Crea el registro del abono
// - Actualiza el saldo_pendiente del cliente (lo reduce)
// - Usa transacción para garantizar consistencia
func CreateAbono(c *gin.Context) {

	var abono models.Abono

	if err := c.ShouldBindJSON(&abono); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Validaciones básicas
	if abono.IDCliente <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Valid cliente ID is required"})
		return
	}
	if abono.IDUsuario <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Valid usuario ID is required"})
		return
	}
	if abono.IDMedioPago <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Valid medio pago ID is required"})
		return
	}
	if abono.Monto <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Monto must be greater than zero"})
		return
	}

	// Iniciar transacción
	tx, err := config.DB.Begin()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to start transaction"})
		return
	}
	defer tx.Rollback()

	// Verificar que el cliente existe y obtener su saldo actual
	var saldoActual float64
	queryCliente := "SELECT COALESCE(saldo_pendiente, 0) FROM clientes WHERE id_cliente = $1"
	err = tx.QueryRow(queryCliente, abono.IDCliente).Scan(&saldoActual)

	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Cliente not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to check cliente balance"})
		return
	}

	// Verificar que el abono no exceda el saldo pendiente
	if abono.Monto > saldoActual {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Abono amount exceeds pending balance",
			"saldo_pendiente": saldoActual,
			"monto_abono": abono.Monto,
		})
		return
	}

	// Insertar el abono
	queryAbono := "INSERT INTO abonos (id_cliente, id_usuario, id_medio_pago, monto, observaciones, fecha_abono) VALUES ($1, $2, $3, $4, $5, CURRENT_TIMESTAMP) RETURNING id_abono"
	err = tx.QueryRow(queryAbono, abono.IDCliente, abono.IDUsuario, abono.IDMedioPago, abono.Monto, abono.Observaciones).Scan(&abono.IDAbono)

	if err != nil {
		if strings.Contains(err.Error(), "foreign key") {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid cliente, usuario or medio_pago ID"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create abono"})
		return
	}

	// Actualizar el saldo pendiente del cliente (restar el monto del abono)
	queryUpdateSaldo := "UPDATE clientes SET saldo_pendiente = saldo_pendiente - $1 WHERE id_cliente = $2"
	_, err = tx.Exec(queryUpdateSaldo, abono.Monto, abono.IDCliente)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update cliente balance"})
		return
	}

	// Commit de la transacción
	if err := tx.Commit(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to commit transaction"})
		return
	}

	// Respuesta exitosa
	c.JSON(http.StatusCreated, gin.H{
		"id_abono": abono.IDAbono,
		"id_cliente": abono.IDCliente,
		"monto": abono.Monto,
		"saldo_anterior": saldoActual,
		"saldo_nuevo": saldoActual - abono.Monto,
		"message": "Abono created successfully and balance updated",
	})
}

// GetAllAbonos - Obtener todos los abonos
func GetAllAbonos(c *gin.Context) {

	var abonos []models.Abono

	query := "SELECT id_abono, id_cliente, id_usuario, id_medio_pago, monto, observaciones, fecha_abono FROM abonos"

	rows, err := config.DB.Query(query)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	defer rows.Close()

	for rows.Next() {
		var abono models.Abono

		err := rows.Scan(
			&abono.IDAbono,
			&abono.IDCliente,
			&abono.IDUsuario,
			&abono.IDMedioPago,
			&abono.Monto,
			&abono.Observaciones,
			&abono.FechaAbono,
		)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		abonos = append(abonos, abono)
	}

	if err = rows.Err(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, abonos)
}

// GetAbono - Obtener UN abono por su ID
func GetAbono(c *gin.Context) {

	id := c.Param("id")

	var abono models.Abono

	query := "SELECT id_abono, id_cliente, id_usuario, id_medio_pago, monto, observaciones, fecha_abono FROM abonos WHERE id_abono = $1"

	err := config.DB.QueryRow(query, id).Scan(
		&abono.IDAbono,
		&abono.IDCliente,
		&abono.IDUsuario,
		&abono.IDMedioPago,
		&abono.Monto,
		&abono.Observaciones,
		&abono.FechaAbono,
	)

	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Abono not found"})
		return
	}

	c.JSON(http.StatusOK, abono)
}

// UpdateAbono - Actualizar un abono existente
func UpdateAbono(c *gin.Context) {

	id := c.Param("id")

	var abono models.Abono

	if err := c.ShouldBindJSON(&abono); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	query := "UPDATE abonos SET id_cliente = $2, id_usuario = $3, id_medio_pago = $4, monto = $5, observaciones = $6 WHERE id_abono = $1"

	result, err := config.DB.Exec(query, id, abono.IDCliente, abono.IDUsuario, abono.IDMedioPago, abono.Monto, abono.Observaciones)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Abono not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Abono updated successfully"})
}

// DeleteAbono - Eliminar un abono
func DeleteAbono(c *gin.Context) {

	id := c.Param("id")

	query := "DELETE FROM abonos WHERE id_abono = $1"

	result, err := config.DB.Exec(query, id)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Abono not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Abono deleted successfully"})
}
