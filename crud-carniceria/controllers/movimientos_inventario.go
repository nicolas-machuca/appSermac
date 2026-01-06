package controllers

import (
	"crud-carniceria/config"
	"crud-carniceria/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

// CreateMovimientoInventario - Crear un nuevo movimiento de inventario
// Esto registra entradas, salidas o ajustes de stock
func CreateMovimientoInventario(c *gin.Context) {

	var movimiento models.MovimientoInventario

	if err := c.ShouldBindJSON(&movimiento); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Query para insertar el movimiento
	query := "INSERT INTO movimientos_inventario (id_sucursal, id_producto, id_usuario, tipo, cantidad, observaciones) VALUES ($1, $2, $3, $4, $5, $6) RETURNING id_movimiento"

	err := config.DB.QueryRow(query, movimiento.IDSucursal, movimiento.IDProducto, movimiento.IDUsuario, movimiento.Tipo, movimiento.CantidadPrincipal, movimiento.Observaciones).Scan(&movimiento.IDMovimiento)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, movimiento)
}

// GetAllMovimientosInventario - Obtener todos los movimientos de inventario
func GetAllMovimientosInventario(c *gin.Context) {

	var movimientos []models.MovimientoInventario

	query := "SELECT id_movimiento, id_sucursal, id_producto, id_usuario, tipo, cantidad, observaciones, fecha_movimiento FROM movimientos_inventario"

	rows, err := config.DB.Query(query)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	defer rows.Close()

	for rows.Next() {
		var movimiento models.MovimientoInventario

		err := rows.Scan(
			&movimiento.IDMovimiento,
			&movimiento.IDSucursal,
			&movimiento.IDProducto,
			&movimiento.IDUsuario,
			&movimiento.Tipo,
			&movimiento.CantidadPrincipal,
			&movimiento.Observaciones,
			&movimiento.FechaMovimiento,
		)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		movimientos = append(movimientos, movimiento)
	}

	if err = rows.Err(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, movimientos)
}

// GetMovimientoInventario - Obtener UN movimiento por su ID
func GetMovimientoInventario(c *gin.Context) {

	id := c.Param("id")

	var movimiento models.MovimientoInventario

	query := "SELECT id_movimiento, id_sucursal, id_producto, id_usuario, tipo, cantidad, observaciones, fecha_movimiento FROM movimientos_inventario WHERE id_movimiento = $1"

	err := config.DB.QueryRow(query, id).Scan(
		&movimiento.IDMovimiento,
		&movimiento.IDSucursal,
		&movimiento.IDProducto,
		&movimiento.IDUsuario,
		&movimiento.Tipo,
		&movimiento.CantidadPrincipal,
		&movimiento.Observaciones,
		&movimiento.FechaMovimiento,
	)

	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Movimiento not found"})
		return
	}

	c.JSON(http.StatusOK, movimiento)
}

// UpdateMovimientoInventario - Actualizar un movimiento existente
func UpdateMovimientoInventario(c *gin.Context) {

	id := c.Param("id")

	var movimiento models.MovimientoInventario

	if err := c.ShouldBindJSON(&movimiento); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	query := "UPDATE movimientos_inventario SET id_sucursal = $2, id_producto = $3, id_usuario = $4, tipo = $5, cantidad = $6, observaciones = $7 WHERE id_movimiento = $1"

	result, err := config.DB.Exec(query, id, movimiento.IDSucursal, movimiento.IDProducto, movimiento.IDUsuario, movimiento.Tipo, movimiento.CantidadPrincipal, movimiento.Observaciones)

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
		c.JSON(http.StatusNotFound, gin.H{"error": "Movimiento not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Movimiento updated successfully"})
}

// DeleteMovimientoInventario - Eliminar un movimiento físicamente
func DeleteMovimientoInventario(c *gin.Context) {

	id := c.Param("id")

	query := "DELETE FROM movimientos_inventario WHERE id_movimiento = $1"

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
		c.JSON(http.StatusNotFound, gin.H{"error": "Movimiento not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Movimiento deleted successfully"})
}
