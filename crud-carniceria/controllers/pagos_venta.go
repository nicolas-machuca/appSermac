package controllers

import (
	"crud-carniceria/config"
	"crud-carniceria/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

// CreatePagoVenta - Crear un nuevo pago de venta
func CreatePagoVenta(c *gin.Context) {

	var pago models.PagoVenta

	if err := c.ShouldBindJSON(&pago); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	query := "INSERT INTO pagos_venta (id_venta, id_medio_pago, monto) VALUES ($1, $2, $3) RETURNING id_pago"

	err := config.DB.QueryRow(query, pago.IDVenta, pago.IDMedioPago, pago.Monto).Scan(&pago.IDPago)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, pago)
}

// GetAllPagosVenta - Obtener todos los pagos de venta
func GetAllPagosVenta(c *gin.Context) {

	var pagos []models.PagoVenta

	query := "SELECT id_pago, id_venta, id_medio_pago, monto, created_at FROM pagos_venta"

	rows, err := config.DB.Query(query)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	defer rows.Close()

	for rows.Next() {
		var pago models.PagoVenta

		err := rows.Scan(
			&pago.IDPago,
			&pago.IDVenta,
			&pago.IDMedioPago,
			&pago.Monto,
			&pago.CreatedAt,
		)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		pagos = append(pagos, pago)
	}

	if err = rows.Err(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, pagos)
}

// GetPagoVenta - Obtener UN pago por su ID
func GetPagoVenta(c *gin.Context) {

	id := c.Param("id")

	var pago models.PagoVenta

	query := "SELECT id_pago, id_venta, id_medio_pago, monto, created_at FROM pagos_venta WHERE id_pago = $1"

	err := config.DB.QueryRow(query, id).Scan(
		&pago.IDPago,
		&pago.IDVenta,
		&pago.IDMedioPago,
		&pago.Monto,
		&pago.CreatedAt,
	)

	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Pago not found"})
		return
	}

	c.JSON(http.StatusOK, pago)
}

// UpdatePagoVenta - Actualizar un pago existente
func UpdatePagoVenta(c *gin.Context) {

	id := c.Param("id")

	var pago models.PagoVenta

	if err := c.ShouldBindJSON(&pago); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	query := "UPDATE pagos_venta SET id_venta = $2, id_medio_pago = $3, monto = $4 WHERE id_pago = $1"

	result, err := config.DB.Exec(query, id, pago.IDVenta, pago.IDMedioPago, pago.Monto)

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
		c.JSON(http.StatusNotFound, gin.H{"error": "Pago not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Pago updated successfully"})
}

// DeletePagoVenta - Eliminar un pago
func DeletePagoVenta(c *gin.Context) {

	id := c.Param("id")

	query := "DELETE FROM pagos_venta WHERE id_pago = $1"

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
		c.JSON(http.StatusNotFound, gin.H{"error": "Pago not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Pago deleted successfully"})
}
