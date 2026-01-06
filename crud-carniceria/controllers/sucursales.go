package controllers

import (
	"crud-carniceria/config"
	"crud-carniceria/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

// CreateSucursal - Crear una nueva sucursal en la base de datos
func CreateSucursal(c *gin.Context) {

	// Creamos una variable para guardar la sucursal que viene en el JSON
	var sucursal models.Sucursal

	// ShouldBindJSON convierte el JSON del request a la estructura Sucursal
	// Si el JSON está mal formado o faltan campos, devuelve error
	if err := c.ShouldBindJSON(&sucursal); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Query SQL para insertar la sucursal en la base de datos
	// RETURNING id_sucursal nos devuelve el ID que PostgreSQL generó automáticamente
	// direccion, telefono y activa son opcionales (nullable), PostgreSQL usará DEFAULT si vienen NULL
	query := "INSERT INTO sucursales (codigo, nombre, direccion, telefono, activa) VALUES ($1, $2, $3, $4, $5) RETURNING id_sucursal"

	// Ejecutamos la query y guardamos el ID generado en sucursal.IDSucursal
	err := config.DB.QueryRow(query, sucursal.Codigo, sucursal.Nombre, sucursal.Direccion, sucursal.Telefono, sucursal.Activa).Scan(&sucursal.IDSucursal)

	// Si hubo un error al insertar (ej: código duplicado, error de conexión)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Todo salió bien, devolvemos la sucursal creada con su ID
	c.JSON(http.StatusCreated, sucursal)
}

// GetAllSucursales - Obtener todas las sucursales ACTIVAS de la base de datos
func GetAllSucursales(c *gin.Context) {

	// Creamos un slice (lista) vacío para guardar todas las sucursales
	var sucursales []models.Sucursal

	// Query SQL para traer solo las sucursales activas
	// WHERE activa = true filtra solo las sucursales que NO han sido "eliminadas" (soft delete)
	// Esto hace que las sucursales marcadas como inactivas NO aparezcan en la lista
	query := "SELECT id_sucursal, codigo, nombre, direccion, telefono, activa, created_at FROM sucursales WHERE activa = true"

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

	// Recorremos cada fila (cada sucursal) que nos devolvió la base de datos
	for rows.Next() {
		// Variable temporal para guardar cada sucursal
		var sucursal models.Sucursal

		// Scan lee los datos de la fila actual y los guarda en las variables
		// El orden DEBE coincidir con el orden del SELECT
		err := rows.Scan(
			&sucursal.IDSucursal,
			&sucursal.Codigo,
			&sucursal.Nombre,
			&sucursal.Direccion,
			&sucursal.Telefono,
			&sucursal.Activa,
			&sucursal.CreatedAt,
		)

		// Si hubo error leyendo esta fila
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		// Agregamos esta sucursal a la lista de sucursales
		sucursales = append(sucursales, sucursal)
	}

	// Verificamos si hubo algún error durante la iteración
	if err = rows.Err(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Devolvemos la lista completa de sucursales en formato JSON
	c.JSON(http.StatusOK, sucursales)
}

// GetSucursal - Obtener UNA SOLA sucursal por su ID
func GetSucursal(c *gin.Context) {

	// Obtenemos el parámetro "id" de la URL
	// Ejemplo: /sucursales/5 → id = "5"
	id := c.Param("id")

	// Variable para guardar la sucursal que encontremos
	var sucursal models.Sucursal

	// Query SQL para buscar la sucursal con ese ID específico
	// WHERE id_sucursal = $1 filtra por el ID
	query := "SELECT id_sucursal, codigo, nombre, direccion, telefono, activa, created_at FROM sucursales WHERE id_sucursal = $1"

	// QueryRow ejecuta la query y esperamos UNA SOLA fila
	// Scan guarda los datos en las variables de la sucursal
	err := config.DB.QueryRow(query, id).Scan(
		&sucursal.IDSucursal,
		&sucursal.Codigo,
		&sucursal.Nombre,
		&sucursal.Direccion,
		&sucursal.Telefono,
		&sucursal.Activa,
		&sucursal.CreatedAt,
	)

	// Si hubo error (puede ser que no exista ese ID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Sucursal not found"})
		return
	}

	// Sucursal encontrada, la devolvemos
	c.JSON(http.StatusOK, sucursal)
}

// UpdateSucursal - Actualizar una sucursal existente
func UpdateSucursal(c *gin.Context) {

	// Obtenemos el ID de la sucursal a actualizar desde la URL
	id := c.Param("id")

	// Variable para guardar los nuevos datos que vienen en el JSON
	var sucursal models.Sucursal

	// Convertimos el JSON del request a la estructura Sucursal
	if err := c.ShouldBindJSON(&sucursal); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Query SQL para actualizar la sucursal
	// UPDATE modifica los datos, WHERE id_sucursal = $1 especifica cuál sucursal
	// Los $2, $3, $4, $5, $6 son los nuevos valores
	query := "UPDATE sucursales SET codigo = $2, nombre = $3, direccion = $4, telefono = $5, activa = $6 WHERE id_sucursal = $1"

	// Ejecutamos la query
	// Exec se usa cuando NO esperamos datos de vuelta (como INSERT, UPDATE, DELETE)
	result, err := config.DB.Exec(query, id, sucursal.Codigo, sucursal.Nombre, sucursal.Direccion, sucursal.Telefono, sucursal.Activa)

	// Si hubo error ejecutando la query
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// RowsAffected nos dice cuántas filas se modificaron
	// Si es 0, significa que no existía una sucursal con ese ID
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Si no se modificó ninguna fila, la sucursal no existe
	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Sucursal not found"})
		return
	}

	// Todo salió bien, devolvemos mensaje de éxito
	c.JSON(http.StatusOK, gin.H{"message": "Sucursal updated successfully"})
}

// DeleteSucursal - "Eliminar" una sucursal (SOFT DELETE)
// En lugar de borrar físicamente el registro de la base de datos,
// solo la marcamos como inactiva (activa = false)
func DeleteSucursal(c *gin.Context) {

	// Obtenemos el ID de la sucursal a "eliminar" desde la URL
	id := c.Param("id")

	// Query SQL para hacer SOFT DELETE (no borramos, solo marcamos como inactiva)
	// UPDATE cambia el campo "activa" de true a false
	// Esto es más seguro porque:
	// 1. No perdemos datos históricos
	// 2. No rompemos relaciones con otras tablas (como inventario, ventas, usuarios)
	// 3. Podemos "reactivar" la sucursal después si es necesario
	query := "UPDATE sucursales SET activa = false WHERE id_sucursal = $1"

	// NOTA: Esta tabla NO tiene updated_at en el schema, solo created_at

	// Ejecutamos la query de "eliminación suave"
	result, err := config.DB.Exec(query, id)

	// Si hubo error al ejecutar
	// Mostramos el error REAL de PostgreSQL para saber qué está pasando
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Verificamos cuántas filas se modificaron
	// Si es 0, significa que no existía una sucursal con ese ID
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Si no se modificó ninguna fila, la sucursal no existía
	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Sucursal not found"})
		return
	}

	// Sucursal "eliminada" exitosamente (marcada como inactiva)
	c.JSON(http.StatusOK, gin.H{"message": "Sucursal deleted successfully"})
}
