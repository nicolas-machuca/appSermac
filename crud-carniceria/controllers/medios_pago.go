package controllers

import (
	"crud-carniceria/config"
	"crud-carniceria/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

// CreateMedioPago - Crear un nuevo medio de pago en la base de datos
func CreateMedioPago(c *gin.Context) {

	// Creamos una variable para guardar el medio de pago que viene en el JSON
	var medioPago models.MedioPago

	// ShouldBindJSON convierte el JSON del request a la estructura MedioPago
	// Si el JSON está mal formado o faltan campos, devuelve error
	if err := c.ShouldBindJSON(&medioPago); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Query SQL para insertar el medio de pago en la base de datos
	// RETURNING id_medio_pago nos devuelve el ID que PostgreSQL generó automáticamente
	query := "INSERT INTO medios_pago (codigo, nombre, activo) VALUES ($1, $2, $3) RETURNING id_medio_pago"

	// Ejecutamos la query y guardamos el ID generado en medioPago.IDMedioPago
	err := config.DB.QueryRow(query, medioPago.Codigo, medioPago.Nombre, medioPago.Activo).Scan(&medioPago.IDMedioPago)

	// Si hubo un error al insertar (ej: código duplicado, error de conexión)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Todo salió bien, devolvemos el medio de pago creado con su ID
	c.JSON(http.StatusCreated, medioPago)
}

// GetAllMediosPago - Obtener todos los medios de pago ACTIVOS de la base de datos
func GetAllMediosPago(c *gin.Context) {

	// Creamos un slice (lista) vacío para guardar todos los medios de pago
	var mediosPago []models.MedioPago

	// Query SQL para traer solo los medios de pago activos
	// WHERE activo = true filtra solo los medios de pago disponibles
	query := "SELECT id_medio_pago, codigo, nombre, activo FROM medios_pago WHERE activo = true"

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

	// Recorremos cada fila (cada medio de pago) que nos devolvió la base de datos
	for rows.Next() {
		// Variable temporal para guardar cada medio de pago
		var medioPago models.MedioPago

		// Scan lee los datos de la fila actual y los guarda en las variables
		// El orden DEBE coincidir con el orden del SELECT
		err := rows.Scan(
			&medioPago.IDMedioPago,
			&medioPago.Codigo,
			&medioPago.Nombre,
			&medioPago.Activo,
		)

		// Si hubo error leyendo esta fila
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		// Agregamos este medio de pago a la lista
		mediosPago = append(mediosPago, medioPago)
	}

	// Verificamos si hubo algún error durante la iteración
	if err = rows.Err(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Devolvemos la lista completa de medios de pago en formato JSON
	c.JSON(http.StatusOK, mediosPago)
}

// GetMedioPago - Obtener UN SOLO medio de pago por su ID
func GetMedioPago(c *gin.Context) {

	// Obtenemos el parámetro "id" de la URL
	// Ejemplo: /medios_pago/5 → id = "5"
	id := c.Param("id")

	// Variable para guardar el medio de pago que encontremos
	var medioPago models.MedioPago

	// Query SQL para buscar el medio de pago con ese ID específico
	query := "SELECT id_medio_pago, codigo, nombre, activo FROM medios_pago WHERE id_medio_pago = $1"

	// QueryRow ejecuta la query y esperamos UNA SOLA fila
	err := config.DB.QueryRow(query, id).Scan(
		&medioPago.IDMedioPago,
		&medioPago.Codigo,
		&medioPago.Nombre,
		&medioPago.Activo,
	)

	// Si hubo error (puede ser que no exista ese ID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Medio de pago not found"})
		return
	}

	// Medio de pago encontrado, lo devolvemos
	c.JSON(http.StatusOK, medioPago)
}

// UpdateMedioPago - Actualizar un medio de pago existente
func UpdateMedioPago(c *gin.Context) {

	// Obtenemos el ID del medio de pago a actualizar desde la URL
	id := c.Param("id")

	// Variable para guardar los nuevos datos que vienen en el JSON
	var medioPago models.MedioPago

	// Convertimos el JSON del request a la estructura MedioPago
	if err := c.ShouldBindJSON(&medioPago); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Query SQL para actualizar el medio de pago
	query := "UPDATE medios_pago SET codigo = $2, nombre = $3, activo = $4 WHERE id_medio_pago = $1"

	// Ejecutamos la query
	result, err := config.DB.Exec(query, id, medioPago.Codigo, medioPago.Nombre, medioPago.Activo)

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

	// Si no se modificó ninguna fila, el medio de pago no existe
	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Medio de pago not found"})
		return
	}

	// Todo salió bien, devolvemos mensaje de éxito
	c.JSON(http.StatusOK, gin.H{"message": "Medio de pago updated successfully"})
}

// DeleteMedioPago - "Eliminar" un medio de pago (SOFT DELETE)
func DeleteMedioPago(c *gin.Context) {

	// Obtenemos el ID del medio de pago a "eliminar" desde la URL
	id := c.Param("id")

	// Query SQL para hacer SOFT DELETE (marcamos como inactivo)
	query := "UPDATE medios_pago SET activo = false WHERE id_medio_pago = $1"

	// Ejecutamos la query de "eliminación suave"
	result, err := config.DB.Exec(query, id)

	// Si hubo error al ejecutar
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Verificamos cuántas filas se modificaron
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Si no se modificó ninguna fila, el medio de pago no existía
	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Medio de pago not found"})
		return
	}

	// Medio de pago "eliminado" exitosamente (marcado como inactivo)
	c.JSON(http.StatusOK, gin.H{"message": "Medio de pago deleted successfully"})
}
