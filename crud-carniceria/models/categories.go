package models

import "time"

// Category - Representa una categoría de productos en la base de datos
// Las categorías sirven para clasificar los productos
// Ejemplo: "Carnes Rojas", "Aves", "Embutidos", "Cerdo", etc.
type Category struct {
	// IDCategoria - ID único autogenerado por PostgreSQL con sequence
	// Es la clave primaria de la tabla categorias
	// Se mapea al campo "id_categoria" del JSON
	IDCategoria int `json:"id_categoria"`

	// Nombre - Nombre descriptivo de la categoría
	// varchar(100), NOT NULL
	// Ejemplo: "Carnes Rojas", "Embutidos", "Aves"
	// Se mapea al campo "nombre" del JSON
	Nombre string `json:"nombre"`

	// DiasVidaUtil - Días de vida útil de los productos de esta categoría (nullable)
	// integer, NULLABLE, DEFAULT 7
	// Indica cuántos días dura fresco el producto después de su preparación
	// Ejemplo: 7 días para carne fresca, 15 días para embutidos
	// Útil para control de calidad y rotación de inventario
	// Se mapea al campo "dias_vida_util" del JSON
	DiasVidaUtil *int `json:"dias_vida_util"` // nullable con puntero

	// CreatedAt - Fecha y hora de creación del registro
	// timestamp, NULLABLE, DEFAULT CURRENT_TIMESTAMP
	// PostgreSQL lo genera automáticamente
	// Se mapea al campo "created_at" del JSON
	CreatedAt *time.Time `json:"created_at"` // nullable con puntero
}
