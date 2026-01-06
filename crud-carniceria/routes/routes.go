package routes

import (
	"crud-carniceria/controllers"
	"crud-carniceria/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(router *gin.Engine) {

	// ========================================
	// RUTAS PÚBLICAS (SIN AUTENTICACIÓN)
	// ========================================

	// Autenticación (con rate limiting estricto: 5 intentos/minuto)
	router.POST("/auth/login", middleware.RateLimitLogin(), controllers.Login)

	// ========================================
	// RUTAS PROTEGIDAS (REQUIEREN AUTENTICACIÓN)
	// ========================================

	// Grupo de rutas autenticadas
	authenticated := router.Group("/")
	authenticated.Use(middleware.AuthMiddleware())
	{
		// Información del usuario autenticado
		authenticated.GET("/auth/me", controllers.GetCurrentUser)
	}

	// ========================================
	// RUTAS DE CATEGORÍAS (Protegidas)
	// ========================================
	authenticated.POST("/categorias", middleware.RequireRole("ADMIN"), controllers.CreateCategory)
	authenticated.GET("/categorias", controllers.GetAllCategories)
	authenticated.GET("/categorias/:id", controllers.GetCategory)
	authenticated.PUT("/categorias/:id", middleware.RequireRole("ADMIN"), controllers.UpdateCategory)
	authenticated.DELETE("/categorias/:id", middleware.RequireRole("ADMIN"), controllers.DeleteCategory)

	// ========================================
	// RUTAS DE PRODUCTOS (Protegidas)
	// ========================================
	authenticated.POST("/productos", middleware.RequireRole("ADMIN"), controllers.CreateProduct)
	authenticated.GET("/productos", controllers.GetAllProducts)
	authenticated.GET("/productos/enriquecidos", controllers.GetAllProductsWithCategory) // Con categoría (JOIN) - ANTES de :id
	authenticated.GET("/productos/:id/stock", controllers.GetProductStockBySucursal) // Stock por sucursal - ANTES de :id
	authenticated.GET("/productos/:id", controllers.GetProduct)
	authenticated.PUT("/productos/:id", middleware.RequireRole("ADMIN"), controllers.UpdateProduct)
	authenticated.DELETE("/productos/:id", middleware.RequireRole("ADMIN"), controllers.DeleteProduct)

	// ========================================
	// RUTAS DE SUCURSALES (Protegidas)
	// ========================================
	authenticated.POST("/sucursales", middleware.RequireRole("ADMIN"), controllers.CreateSucursal)
	authenticated.GET("/sucursales", controllers.GetAllSucursales)
	authenticated.GET("/sucursales/:id", controllers.GetSucursal)
	authenticated.PUT("/sucursales/:id", middleware.RequireRole("ADMIN"), controllers.UpdateSucursal)
	authenticated.DELETE("/sucursales/:id", middleware.RequireRole("ADMIN"), controllers.DeleteSucursal)

	// ========================================
	// RUTAS DE USUARIOS (Protegidas - Solo ADMIN)
	// ========================================
	authenticated.POST("/usuarios", middleware.RequireRole("ADMIN"), controllers.CreateUsuario)
	authenticated.GET("/usuarios", middleware.RequireRole("ADMIN"), controllers.GetAllUsuarios)
	authenticated.GET("/usuarios/:id", middleware.RequireRole("ADMIN"), controllers.GetUsuario)
	authenticated.PUT("/usuarios/:id", middleware.RequireRole("ADMIN"), controllers.UpdateUsuario)
	authenticated.DELETE("/usuarios/:id", middleware.RequireRole("ADMIN"), controllers.DeleteUsuario)

	// ========================================
	// RUTAS DE CLIENTES (Protegidas)
	// ========================================
	authenticated.POST("/clientes", middleware.RequireRole("ADMIN", "VENDEDOR"), controllers.CreateCustomer)
	authenticated.GET("/clientes", controllers.GetAllCustomers)
	authenticated.GET("/clientes/:id/cuenta-corriente", controllers.GetCuentaCorriente) // Cuenta corriente - ANTES de :id
	authenticated.GET("/clientes/:id", controllers.GetCustomer)
	authenticated.PUT("/clientes/:id", middleware.RequireRole("ADMIN", "VENDEDOR"), controllers.UpdateCustomer)
	authenticated.DELETE("/clientes/:id", middleware.RequireRole("ADMIN"), controllers.DeleteCustomer)

	// ========================================
	// RUTAS DE MEDIOS DE PAGO (Protegidas)
	// ========================================
	authenticated.POST("/medios_pago", middleware.RequireRole("ADMIN"), controllers.CreateMedioPago)
	authenticated.GET("/medios_pago", controllers.GetAllMediosPago)
	authenticated.GET("/medios_pago/:id", controllers.GetMedioPago)
	authenticated.PUT("/medios_pago/:id", middleware.RequireRole("ADMIN"), controllers.UpdateMedioPago)
	authenticated.DELETE("/medios_pago/:id", middleware.RequireRole("ADMIN"), controllers.DeleteMedioPago)

	// ========================================
	// RUTAS DE INVENTARIO (Protegidas)
	// ========================================
	authenticated.POST("/inventario", middleware.RequireRole("ADMIN"), controllers.CreateInventory)
	authenticated.GET("/inventario", controllers.GetAllInventory)
	authenticated.GET("/inventario/:id", controllers.GetInventory)
	authenticated.PUT("/inventario/:id", middleware.RequireRole("ADMIN", "VENDEDOR"), controllers.UpdateInventory)
	authenticated.DELETE("/inventario/:id", middleware.RequireRole("ADMIN"), controllers.DeleteInventory)

	// ========================================
	// RUTAS DE MOVIMIENTOS DE INVENTARIO (Protegidas)
	// ========================================
	authenticated.POST("/movimientos_inventario", middleware.RequireRole("ADMIN", "VENDEDOR"), controllers.CreateMovimientoInventario)
	authenticated.GET("/movimientos_inventario", controllers.GetAllMovimientosInventario)
	authenticated.GET("/movimientos_inventario/:id", controllers.GetMovimientoInventario)
	authenticated.PUT("/movimientos_inventario/:id", middleware.RequireRole("ADMIN"), controllers.UpdateMovimientoInventario)
	authenticated.DELETE("/movimientos_inventario/:id", middleware.RequireRole("ADMIN"), controllers.DeleteMovimientoInventario)

	// ========================================
	// RUTAS DE VENTAS (Protegidas)
	// ========================================
	authenticated.POST("/ventas", middleware.RequireRole("ADMIN", "VENDEDOR", "CAJERO"), controllers.CreateSale)
	authenticated.POST("/ventas/completar", middleware.RequireRole("ADMIN", "VENDEDOR", "CAJERO"), controllers.CompleteSale) // Endpoint transaccional completo - ANTES de :id
	authenticated.GET("/ventas", controllers.GetAllSales)
	authenticated.GET("/ventas/:id/completa", controllers.GetCompleteSaleDetails) // Venta completa con JOINs - ANTES de :id
	authenticated.GET("/ventas/:id", controllers.GetSale)
	authenticated.PUT("/ventas/:id", middleware.RequireRole("ADMIN"), controllers.UpdateSale)
	authenticated.DELETE("/ventas/:id", middleware.RequireRole("ADMIN"), controllers.DeleteSale)

	// ========================================
	// RUTAS DE DETALLES DE VENTA (Protegidas)
	// ========================================
	authenticated.POST("/detalle_ventas", middleware.RequireRole("ADMIN", "VENDEDOR", "CAJERO"), controllers.CreateSaleDetail)
	authenticated.GET("/detalle_ventas", controllers.GetAllSaleDetails)
	authenticated.GET("/detalle_ventas/:id", controllers.GetSaleDetail)
	authenticated.PUT("/detalle_ventas/:id", middleware.RequireRole("ADMIN"), controllers.UpdateSaleDetail)
	authenticated.DELETE("/detalle_ventas/:id", middleware.RequireRole("ADMIN"), controllers.DeleteSaleDetail)

	// ========================================
	// RUTAS DE PAGOS DE VENTA (Protegidas)
	// ========================================
	authenticated.POST("/pagos_venta", middleware.RequireRole("ADMIN", "VENDEDOR", "CAJERO"), controllers.CreatePagoVenta)
	authenticated.GET("/pagos_venta", controllers.GetAllPagosVenta)
	authenticated.GET("/pagos_venta/:id", controllers.GetPagoVenta)
	authenticated.PUT("/pagos_venta/:id", middleware.RequireRole("ADMIN"), controllers.UpdatePagoVenta)
	authenticated.DELETE("/pagos_venta/:id", middleware.RequireRole("ADMIN"), controllers.DeletePagoVenta)

	// ========================================
	// RUTAS DE ABONOS (Protegidas)
	// ========================================
	authenticated.POST("/abonos", middleware.RequireRole("ADMIN", "CAJERO"), controllers.CreateAbono)
	authenticated.GET("/abonos", controllers.GetAllAbonos)
	authenticated.GET("/abonos/:id", controllers.GetAbono)
	authenticated.PUT("/abonos/:id", middleware.RequireRole("ADMIN"), controllers.UpdateAbono)
	authenticated.DELETE("/abonos/:id", middleware.RequireRole("ADMIN"), controllers.DeleteAbono)

	// ========================================
	// RUTAS DE REPORTES (Solo ADMIN)
	// ========================================
	authenticated.GET("/reportes/ventas-diarias", middleware.RequireRole("ADMIN"), controllers.GetVentasDiarias)     // Query: ?fecha=YYYY-MM-DD&id_sucursal=1 (opcional)
	authenticated.GET("/reportes/inventario-bajo", middleware.RequireRole("ADMIN"), controllers.GetInventarioBajo)   // Productos bajo stock mínimo
	authenticated.GET("/reportes/clientes-deudores", middleware.RequireRole("ADMIN"), controllers.GetClientesDeudores) // Clientes con saldo pendiente
}
