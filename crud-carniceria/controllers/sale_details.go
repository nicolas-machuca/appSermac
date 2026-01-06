package controllers

import (
	"crud-carniceria/config"
	"crud-carniceria/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

// CreateSaleDetail - Crear un nuevo detalle de venta
func CreateSaleDetail(c *gin.Context) {

	var detail models.SaleDetail

	if err := c.ShouldBindJSON(&detail); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Query para insertar el detalle
	query := "INSERT INTO detalle_ventas (id_venta, id_producto, cantidad, precio_unitario, subtotal) VALUES ($1, $2, $3, $4, $5) RETURNING id_detalle"

	err := config.DB.QueryRow(query, detail.IDVenta, detail.IDProducto, detail.Cantidad, detail.PrecioUnitario, detail.Subtotal).Scan(&detail.IDDetalle)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, detail)
}

// GetAllSaleDetails - Obtener todos los detalles de venta
func GetAllSaleDetails(c *gin.Context) {

	var details []models.SaleDetail

	query := "SELECT id_detalle, id_venta, id_producto, cantidad, precio_unitario, subtotal, created_at FROM detalle_ventas"

	rows, err := config.DB.Query(query)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	defer rows.Close()

	for rows.Next() {
		var detail models.SaleDetail

		err := rows.Scan(
			&detail.IDDetalle,
			&detail.IDVenta,
			&detail.IDProducto,
			&detail.Cantidad,
			&detail.PrecioUnitario,
			&detail.Subtotal,
			&detail.CreatedAt,
		)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		details = append(details, detail)
	}

	if err = rows.Err(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, details)
}

// GetSaleDetail - Obtener UN detalle por su ID
func GetSaleDetail(c *gin.Context) {

	id := c.Param("id")

	var detail models.SaleDetail

	query := "SELECT id_detalle, id_venta, id_producto, cantidad, precio_unitario, subtotal, created_at FROM detalle_ventas WHERE id_detalle = $1"

	err := config.DB.QueryRow(query, id).Scan(
		&detail.IDDetalle,
		&detail.IDVenta,
		&detail.IDProducto,
		&detail.Cantidad,
		&detail.PrecioUnitario,
		&detail.Subtotal,
		&detail.CreatedAt,
	)

	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Sale detail not found"})
		return
	}

	c.JSON(http.StatusOK, detail)
}

// UpdateSaleDetail - Actualizar un detalle de venta existente
func UpdateSaleDetail(c *gin.Context) {

	id := c.Param("id")

	var detail models.SaleDetail

	if err := c.ShouldBindJSON(&detail); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	query := "UPDATE detalle_ventas SET id_venta = $2, id_producto = $3, cantidad = $4, precio_unitario = $5, subtotal = $6 WHERE id_detalle = $1"

	result, err := config.DB.Exec(query, id, detail.IDVenta, detail.IDProducto, detail.Cantidad, detail.PrecioUnitario, detail.Subtotal)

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
		c.JSON(http.StatusNotFound, gin.H{"error": "Sale detail not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Sale detail updated successfully"})
}

// DeleteSaleDetail - Eliminar un detalle de venta
func DeleteSaleDetail(c *gin.Context) {

	id := c.Param("id")

	query := "DELETE FROM detalle_ventas WHERE id_detalle = $1"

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
		c.JSON(http.StatusNotFound, gin.H{"error": "Sale detail not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Sale detail deleted successfully"})
}
