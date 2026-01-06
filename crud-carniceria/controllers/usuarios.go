package controllers

import (
	"crud-carniceria/config"
	"crud-carniceria/models"
	"net/http"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

// CreateUsuario - Crear un nuevo usuario en la base de datos
// Hashea la contraseña con bcrypt antes de guardarla
func CreateUsuario(c *gin.Context) {

	// Creamos una variable para guardar el usuario que viene en el JSON
	var usuario models.Usuario

	// ShouldBindJSON convierte el JSON del request a la estructura Usuario
	// Si el JSON está mal formado o faltan campos, devuelve error
	if err := c.ShouldBindJSON(&usuario); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Validaciones básicas
	if usuario.Username == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Username is required"})
		return
	}
	if usuario.PasswordHash == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Password is required"})
		return
	}
	if usuario.Nombre == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Nombre is required"})
		return
	}
	if usuario.Rol != nil {
		rol := *usuario.Rol
		if rol != "ADMIN" && rol != "VENDEDOR" && rol != "CAJERO" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Rol must be ADMIN, VENDEDOR or CAJERO"})
			return
		}
	}

	// Hashear la contraseña con bcrypt (cost 10 es el estándar)
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(usuario.PasswordHash), 10)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to hash password"})
		return
	}

	// Query SQL para insertar el usuario en la base de datos
	// RETURNING id_usuario nos devuelve el ID que PostgreSQL generó automáticamente
	query := "INSERT INTO usuarios (id_sucursal, username, password_hash, nombre, rol, activo) VALUES ($1, $2, $3, $4, $5, $6) RETURNING id_usuario"

	// Ejecutamos la query con el password hasheado
	err = config.DB.QueryRow(query, usuario.IDSucursal, usuario.Username, string(hashedPassword), usuario.Nombre, usuario.Rol, usuario.Activo).Scan(&usuario.IDUsuario)

	// Si hubo un error al insertar (ej: username duplicado, error de conexión, FK violation)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Por seguridad, NO devolvemos el password_hash en la respuesta
	// Lo limpiamos antes de responder
	usuario.PasswordHash = ""

	// Todo salió bien, devolvemos el usuario creado con su ID (sin password)
	c.JSON(http.StatusCreated, usuario)
}

// GetAllUsuarios - Obtener todos los usuarios ACTIVOS de la base de datos
func GetAllUsuarios(c *gin.Context) {

	// Creamos un slice (lista) vacío para guardar todos los usuarios
	var usuarios []models.Usuario

	// Query SQL para traer solo los usuarios activos
	// WHERE activo = true filtra solo los usuarios que NO han sido "eliminados" (soft delete)
	// NO seleccionamos password_hash por seguridad
	query := "SELECT id_usuario, id_sucursal, username, nombre, rol, activo, created_at FROM usuarios WHERE activo = true"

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

	// Recorremos cada fila (cada usuario) que nos devolvió la base de datos
	for rows.Next() {
		// Variable temporal para guardar cada usuario
		var usuario models.Usuario

		// Scan lee los datos de la fila actual y los guarda en las variables
		// El orden DEBE coincidir con el orden del SELECT
		// NO escaneamos password_hash por seguridad
		err := rows.Scan(
			&usuario.IDUsuario,
			&usuario.IDSucursal,
			&usuario.Username,
			&usuario.Nombre,
			&usuario.Rol,
			&usuario.Activo,
			&usuario.CreatedAt,
		)

		// Si hubo error leyendo esta fila
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		// Agregamos este usuario a la lista de usuarios
		usuarios = append(usuarios, usuario)
	}

	// Verificamos si hubo algún error durante la iteración
	if err = rows.Err(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Devolvemos la lista completa de usuarios en formato JSON (sin passwords)
	c.JSON(http.StatusOK, usuarios)
}

// GetUsuario - Obtener UN SOLO usuario por su ID
func GetUsuario(c *gin.Context) {

	// Obtenemos el parámetro "id" de la URL
	// Ejemplo: /usuarios/5 → id = "5"
	id := c.Param("id")

	// Variable para guardar el usuario que encontremos
	var usuario models.Usuario

	// Query SQL para buscar el usuario con ese ID específico
	// WHERE id_usuario = $1 filtra por el ID
	// NO seleccionamos password_hash por seguridad
	query := "SELECT id_usuario, id_sucursal, username, nombre, rol, activo, created_at FROM usuarios WHERE id_usuario = $1"

	// QueryRow ejecuta la query y esperamos UNA SOLA fila
	// Scan guarda los datos en las variables del usuario
	err := config.DB.QueryRow(query, id).Scan(
		&usuario.IDUsuario,
		&usuario.IDSucursal,
		&usuario.Username,
		&usuario.Nombre,
		&usuario.Rol,
		&usuario.Activo,
		&usuario.CreatedAt,
	)

	// Si hubo error (puede ser que no exista ese ID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Usuario not found"})
		return
	}

	// Usuario encontrado, lo devolvemos (sin password)
	c.JSON(http.StatusOK, usuario)
}

// UpdateUsuario - Actualizar un usuario existente
func UpdateUsuario(c *gin.Context) {

	// Obtenemos el ID del usuario a actualizar desde la URL
	id := c.Param("id")

	// Variable para guardar los nuevos datos que vienen en el JSON
	var usuario models.Usuario

	// Convertimos el JSON del request a la estructura Usuario
	if err := c.ShouldBindJSON(&usuario); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Query SQL para actualizar el usuario
	// UPDATE modifica los datos, WHERE id_usuario = $1 especifica cuál usuario
	// Los $2, $3, $4, $5, $6, $7 son los nuevos valores
	// IMPORTANTE: Si se envía password_hash, debería estar hasheado
	query := "UPDATE usuarios SET id_sucursal = $2, username = $3, password_hash = $4, nombre = $5, rol = $6, activo = $7 WHERE id_usuario = $1"

	// Ejecutamos la query
	// Exec se usa cuando NO esperamos datos de vuelta (como INSERT, UPDATE, DELETE)
	result, err := config.DB.Exec(query, id, usuario.IDSucursal, usuario.Username, usuario.PasswordHash, usuario.Nombre, usuario.Rol, usuario.Activo)

	// Si hubo error ejecutando la query
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// RowsAffected nos dice cuántas filas se modificaron
	// Si es 0, significa que no existía un usuario con ese ID
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Si no se modificó ninguna fila, el usuario no existe
	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Usuario not found"})
		return
	}

	// Todo salió bien, devolvemos mensaje de éxito
	c.JSON(http.StatusOK, gin.H{"message": "Usuario updated successfully"})
}

// DeleteUsuario - "Eliminar" un usuario (SOFT DELETE)
// En lugar de borrar físicamente el registro de la base de datos,
// solo lo marcamos como inactivo (activo = false)
func DeleteUsuario(c *gin.Context) {

	// Obtenemos el ID del usuario a "eliminar" desde la URL
	id := c.Param("id")

	// Query SQL para hacer SOFT DELETE (no borramos, solo marcamos como inactivo)
	// UPDATE cambia el campo "activo" de true a false
	// Esto es más seguro porque:
	// 1. No perdemos datos históricos de quién hizo qué
	// 2. No rompemos relaciones con otras tablas (ventas, movimientos, abonos)
	// 3. Podemos "reactivar" el usuario después si es necesario
	query := "UPDATE usuarios SET activo = false WHERE id_usuario = $1"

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
	// Si es 0, significa que no existía un usuario con ese ID
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Si no se modificó ninguna fila, el usuario no existía
	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Usuario not found"})
		return
	}

	// Usuario "eliminado" exitosamente (marcado como inactivo)
	c.JSON(http.StatusOK, gin.H{"message": "Usuario deleted successfully"})
}
