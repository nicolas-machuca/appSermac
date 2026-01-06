package controllers

import (
	"crud-carniceria/config"
	"crud-carniceria/models"
	"database/sql"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// CreateCategory - Crear una nueva categoría en la base de datos
func CreateCategory(c *gin.Context) {

	// Creamos una variable para guardar la categoría que viene en el JSON
	var category models.Category

	// ShouldBindJSON convierte el JSON del request a la estructura Category
	// Si el JSON está mal formado o faltan campos, devuelve error
	if err := c.ShouldBindJSON(&category); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Validaciones de campos requeridos
	if category.Nombre == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Category name is required"})
		return
	}
	if category.DiasVidaUtil != nil && *category.DiasVidaUtil < 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Dias vida util cannot be negative"})
		return
	}

	// Query SQL para insertar la categoría en la base de datos
	// RETURNING id_categoria nos devuelve el ID que PostgreSQL generó automáticamente
	// dias_vida_util tiene DEFAULT 7, pero podemos especificarlo manualmente
	query := "INSERT INTO categorias (nombre, dias_vida_util) VALUES ($1, $2) RETURNING id_categoria"

	// Ejecutamos la query y guardamos el ID generado en category.IDCategoria
	// Si dias_vida_util viene como NULL en el JSON, PostgreSQL usará el DEFAULT 7
	err := config.DB.QueryRow(query, category.Nombre, category.DiasVidaUtil).Scan(&category.IDCategoria)

	// Si hubo un error al insertar (ej: nombre duplicado, error de conexión)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Todo salió bien, devolvemos la categoría creada con su ID
	c.JSON(http.StatusCreated, category)
}

// GetAllCategories - Obtener todas las categorías de la base de datos
func GetAllCategories(c *gin.Context) {

	// Creamos un slice (lista) vacío para guardar todas las categorías
	var categories []models.Category

	// Query SQL para traer todas las categorías
	// Esta tabla NO tiene soft delete, así que traemos todo
	query := "SELECT id_categoria, nombre, dias_vida_util, created_at FROM categorias"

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

	// Recorremos cada fila (cada categoría) que nos devolvió la base de datos
	for rows.Next() {
		// Variable temporal para guardar cada categoría
		var category models.Category

		// Scan lee los datos de la fila actual y los guarda en las variables
		// El orden DEBE coincidir con el orden del SELECT
		err := rows.Scan(
			&category.IDCategoria,
			&category.Nombre,
			&category.DiasVidaUtil,
			&category.CreatedAt,
		)

		// Si hubo error leyendo esta fila
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		// Agregamos esta categoría a la lista de categorías
		categories = append(categories, category)
	}

	// Verificamos si hubo algún error durante la iteración
	if err = rows.Err(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Devolvemos la lista completa de categorías en formato JSON
	c.JSON(http.StatusOK, categories)
}

// GetCategory - Obtener UNA SOLA categoría por su ID
func GetCategory(c *gin.Context) {

	// Obtenemos el parámetro "id" de la URL
	// Ejemplo: /categorias/5 → id = "5"
	id := c.Param("id")

	// Variable para guardar la categoría que encontremos
	var category models.Category

	// Query SQL para buscar la categoría con ese ID específico
	// WHERE id_categoria = $1 filtra por el ID
	query := "SELECT id_categoria, nombre, dias_vida_util, created_at FROM categorias WHERE id_categoria = $1"

	// QueryRow ejecuta la query y esperamos UNA SOLA fila
	// Scan guarda los datos en las variables de la categoría
	err := config.DB.QueryRow(query, id).Scan(
		&category.IDCategoria,
		&category.Nombre,
		&category.DiasVidaUtil,
		&category.CreatedAt,
	)

	// Si hubo error al buscar la categoría
	if err != nil {
		// Si no se encontró la categoría (sql.ErrNoRows)
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "Category not found"})
			return
		}
		// Otros errores de base de datos
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch category"})
		return
	}

	// Categoría encontrada, la devolvemos
	c.JSON(http.StatusOK, category)
}

// UpdateCategory - Actualizar una categoría existente
func UpdateCategory(c *gin.Context) {

	// Obtenemos el ID de la categoría a actualizar desde la URL
	id := c.Param("id")

	// Variable para guardar los nuevos datos que vienen en el JSON
	var category models.Category

	// Convertimos el JSON del request a la estructura Category
	if err := c.ShouldBindJSON(&category); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Query SQL para actualizar la categoría
	// UPDATE modifica los datos, WHERE id_categoria = $1 especifica cuál categoría
	// Los $2, $3 son los nuevos valores
	// NO actualizamos created_at porque es la fecha de creación (no debe cambiar)
	query := "UPDATE categorias SET nombre = $2, dias_vida_util = $3 WHERE id_categoria = $1"

	// NOTA: Esta tabla NO tiene updated_at en el schema, solo created_at

	// Ejecutamos la query
	// Exec se usa cuando NO esperamos datos de vuelta (como INSERT, UPDATE, DELETE)
	result, err := config.DB.Exec(query, id, category.Nombre, category.DiasVidaUtil)

	// Si hubo error ejecutando la query
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// RowsAffected nos dice cuántas filas se modificaron
	// Si es 0, significa que no existía una categoría con ese ID
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Si no se modificó ninguna fila, la categoría no existe
	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Category not found"})
		return
	}

	// Todo salió bien, devolvemos mensaje de éxito
	c.JSON(http.StatusOK, gin.H{"message": "Category updated successfully"})
}

// DeleteCategory - Eliminar físicamente una categoría de la base de datos
// NOTA: Esta tabla NO tiene soft delete, así que es DELETE permanente
// CUIDADO: Si hay productos asociados a esta categoría, el DELETE fallará por FK constraint
func DeleteCategory(c *gin.Context) {

	// Obtenemos el ID de la categoría a eliminar desde la URL
	id := c.Param("id")

	// Query SQL para hacer DELETE FÍSICO (eliminar permanentemente)
	// Esta tabla NO tiene campo "activo", así que hacemos DELETE real
	// Si hay productos con esta categoría, PostgreSQL bloqueará la operación
	query := "DELETE FROM categorias WHERE id_categoria = $1"

	// Ejecutamos la query de eliminación
	result, err := config.DB.Exec(query, id)

	// Si hubo error al ejecutar
	if err != nil {
		// Verificar si es un error de foreign key (hay productos con esta categoría)
		if strings.Contains(err.Error(), "foreign key") || strings.Contains(err.Error(), "fk_") {
			c.JSON(http.StatusConflict, gin.H{"error": "Cannot delete category with existing products"})
			return
		}
		// Otros errores de base de datos
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete category"})
		return
	}

	// Verificamos cuántas filas se eliminaron
	// Si es 0, significa que no existía una categoría con ese ID
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Si no se eliminó ninguna fila, la categoría no existía
	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Category not found"})
		return
	}

	// Categoría eliminada exitosamente
	c.JSON(http.StatusOK, gin.H{"message": "Category deleted successfully"})
}
