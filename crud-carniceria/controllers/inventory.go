package controllers

import (
	"crud-carniceria/config"
	"crud-carniceria/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

// CreateInventory - Crear un nuevo registro de inventario en la base de datos
// Esto registra el stock de un producto en una sucursal específica
func CreateInventory(c *gin.Context) {

	// Creamos una variable para guardar el inventario que viene en el JSON
	var inventory models.Inventory

	// ShouldBindJSON convierte el JSON del request a la estructura Inventory
	if err := c.ShouldBindJSON(&inventory); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Query SQL para insertar el inventario en la base de datos
	// RETURNING id_inventario nos devuelve el ID generado
	query := "INSERT INTO inventario (id_sucursal, id_producto, cantidad) VALUES ($1, $2, $3) RETURNING id_inventario"

	// Ejecutamos la query
	err := config.DB.QueryRow(query, inventory.IDSucursal, inventory.IDProducto, inventory.CantidadPrincipal).Scan(&inventory.IDInventario)

	// Si hubo error (puede ser FK violation si no existe la sucursal o producto)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Todo salió bien
	c.JSON(http.StatusCreated, inventory)
}

// GetAllInventory - Obtener todo el inventario de la base de datos
func GetAllInventory(c *gin.Context) {

	// Creamos un slice vacío para guardar todo el inventario
	var inventories []models.Inventory

	// Query SQL para traer todo el inventario
	query := "SELECT id_inventario, id_sucursal, id_producto, cantidad, fecha_actualizacion FROM inventario"

	// Ejecutamos la query
	rows, err := config.DB.Query(query)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	defer rows.Close()

	// Recorremos cada fila
	for rows.Next() {
		var inventory models.Inventory

		err := rows.Scan(
			&inventory.IDInventario,
			&inventory.IDSucursal,
			&inventory.IDProducto,
			&inventory.CantidadPrincipal,
			&inventory.FechaActualizacion,
		)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		inventories = append(inventories, inventory)
	}

	if err = rows.Err(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, inventories)
}

// GetInventory - Obtener UN registro de inventario por su ID
func GetInventory(c *gin.Context) {

	id := c.Param("id")

	var inventory models.Inventory

	query := "SELECT id_inventario, id_sucursal, id_producto, cantidad, fecha_actualizacion FROM inventario WHERE id_inventario = $1"

	err := config.DB.QueryRow(query, id).Scan(
		&inventory.IDInventario,
		&inventory.IDSucursal,
		&inventory.IDProducto,
		&inventory.CantidadPrincipal,
		&inventory.FechaActualizacion,
	)

	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Inventory not found"})
		return
	}

	c.JSON(http.StatusOK, inventory)
}

// UpdateInventory - Actualizar un registro de inventario existente
// Útil para ajustes manuales de stock
func UpdateInventory(c *gin.Context) {

	id := c.Param("id")

	var inventory models.Inventory

	if err := c.ShouldBindJSON(&inventory); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Query SQL para actualizar el inventario
	// Actualizamos fecha_actualizacion con NOW()
	query := "UPDATE inventario SET id_sucursal = $2, id_producto = $3, cantidad = $4, fecha_actualizacion = NOW() WHERE id_inventario = $1"

	result, err := config.DB.Exec(query, id, inventory.IDSucursal, inventory.IDProducto, inventory.CantidadPrincipal)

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
		c.JSON(http.StatusNotFound, gin.H{"error": "Inventory not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Inventory updated successfully"})
}

// DeleteInventory - Eliminar físicamente un registro de inventario
// Esta tabla NO tiene soft delete
func DeleteInventory(c *gin.Context) {

	id := c.Param("id")

	// Query SQL para DELETE físico
	query := "DELETE FROM inventario WHERE id_inventario = $1"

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
		c.JSON(http.StatusNotFound, gin.H{"error": "Inventory not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Inventory deleted successfully"})
}
