-- ========================================
-- SCRIPT DE DATOS SEMILLA
-- Carnicería - Sistema de Gestión
-- ========================================

-- IMPORTANTE: Ejecutar este script en el orden indicado
-- para respetar las Foreign Keys

-- ========================================
-- 1. CATEGORÍAS (sin dependencias)
-- ========================================

INSERT INTO categorias (nombre, dias_vida_util) VALUES
('Carnes Rojas', 5),
('Aves', 4),
('Embutidos', 15),
('Cerdo', 5);

-- ========================================
-- 2. SUCURSALES (sin dependencias)
-- ========================================

INSERT INTO sucursales (codigo, nombre, direccion, telefono, activa) VALUES
('SUC-01', 'Carnicería El Buen Corte - Casa Matriz', 'Av. Principal 123, Centro', '555-0001', true),
('SUC-02', 'Carnicería El Buen Corte - Norte', 'Calle Norte 456, Zona Industrial', '555-0002', true),
('SUC-03', 'Carnicería El Buen Corte - Sur', 'Av. Sur 789, Col. Jardines', '555-0003', true);

-- ========================================
-- 3. MEDIOS DE PAGO (sin dependencias)
-- ========================================

INSERT INTO medios_pago (codigo, nombre, activo) VALUES
('EFECTIVO', 'Efectivo', true),
('TARJ-DEB', 'Tarjeta de Débito', true),
('TARJ-CRED', 'Tarjeta de Crédito', true),
('TRANSF', 'Transferencia Bancaria', true);

-- ========================================
-- 4. PRODUCTOS (depende de Categorías)
-- ========================================

INSERT INTO productos (codigo, nombre, id_categoria, precio_venta, precio_costo, unidad_medida, stock_minimo, activo) VALUES
('CARNE-001', 'Carne Molida de Res', 1, 120.00, 85.00, 'KG', 10.000, true),
('CARNE-002', 'Bistec de Res', 1, 180.00, 130.00, 'KG', 8.000, true),
('AVE-001', 'Pechuga de Pollo', 2, 95.00, 65.00, 'KG', 15.000, true),
('EMB-001', 'Chorizo Parrillero', 3, 110.00, 75.00, 'KG', 5.000, true),
('CERDO-001', 'Costillas de Cerdo', 4, 150.00, 105.00, 'KG', 6.000, true);

-- ========================================
-- 5. USUARIOS (depende de Sucursales)
-- ========================================

-- IMPORTANTE: Las contraseñas están hasheadas con bcrypt (cost=10)
-- Credenciales de prueba:
--   admin.matriz    / admin123      (ADMIN)
--   vendedor1       / vendedor123   (VENDEDOR)
--   encargado1      / encargado123  (ENCARGADO)
--
-- NOTA: Los roles permitidos son: ADMIN, VENDEDOR, ENCARGADO

INSERT INTO usuarios (id_sucursal, username, password_hash, nombre, rol, activo) VALUES
(1, 'admin.matriz', '$2a$10$B4KniNf5pRjyZekC4POxfuq.sBbFQhdCfXjLd0o95n6l1obwGjMve', 'Carlos Administrador', 'ADMIN', true),
(1, 'vendedor1', '$2a$10$DmiWZDn0Lpor2ytbxGR0IeG6uvTRYl7Mu0/OujiJZiH9MyOFffzdO', 'María Vendedora', 'VENDEDOR', true),
(1, 'encargado1', '$2a$10$/A3Jq7zABfiNSssDn4sovubn/eqSeQc8x7pfGwY4cRjEA71UyHJte', 'Juan Encargado', 'ENCARGADO', true);

-- ========================================
-- 6. CLIENTES (sin dependencias)
-- ========================================

INSERT INTO clientes (rut, nombre, telefono, email, tiene_credito, limite_credito, saldo_pendiente, activo) VALUES
('12345678-9', 'Pedro González', '555-1001', 'pedro.gonzalez@email.com', false, 0.00, 0.00, true),
('98765432-1', 'Restaurante El Sabor', '555-2001', 'compras@elsabor.com', true, 10000.00, 0.00, true),
('11223344-5', 'Hotel Plaza', '555-3001', 'cocina@hotelplaza.com', true, 15000.00, 2500.00, true);

-- ========================================
-- 7. INVENTARIO (depende de Sucursales y Productos)
-- ========================================

INSERT INTO inventario (id_sucursal, id_producto, cantidad) VALUES
(1, 1, 50.500),  -- Carne Molida en Matriz
(1, 2, 30.000),  -- Bistec en Matriz
(2, 3, 40.000),  -- Pechuga en Norte
(3, 4, 25.000);  -- Chorizo en Sur

-- ========================================
-- 8. MOVIMIENTOS DE INVENTARIO (depende de Sucursales, Productos, Usuarios)
-- ========================================

INSERT INTO movimientos_inventario (id_sucursal, id_producto, id_usuario, tipo, cantidad, observaciones) VALUES
(1, 1, 1, 'ENTRADA', 50.500, 'Compra a proveedor Don Pedro'),
(1, 1, 1, 'SALIDA', -2.500, 'Venta al cliente'),
(2, 3, 2, 'AJUSTE', -1.000, 'Merma por mal estado');

-- ========================================
-- 9. VENTAS (depende de Sucursales, Clientes, Usuarios)
-- ========================================

INSERT INTO ventas (id_sucursal, id_cliente, id_usuario, numero_boleta, subtotal, descuento, total, tipo_venta, estado) VALUES
(1, 1, 1, 1001, 300.00, 0.00, 300.00, 'CONTADO', 'COMPLETADA'),
(2, 2, 2, 2001, 2000.00, 100.00, 1900.00, 'CREDITO', 'COMPLETADA'),
(1, NULL, 1, 1002, 450.00, 50.00, 400.00, 'CONTADO', 'COMPLETADA');  -- Venta anónima

-- ========================================
-- 10. DETALLES DE VENTA (depende de Ventas y Productos)
-- ========================================

-- Detalles de Venta 1
INSERT INTO detalle_ventas (id_venta, id_producto, cantidad, precio_unitario, subtotal) VALUES
(1, 1, 2.500, 120.00, 300.00);

-- Detalles de Venta 2
INSERT INTO detalle_ventas (id_venta, id_producto, cantidad, precio_unitario, subtotal) VALUES
(2, 3, 10.000, 95.00, 950.00),
(2, 4, 7.000, 110.00, 770.00);

-- Detalles de Venta 3
INSERT INTO detalle_ventas (id_venta, id_producto, cantidad, precio_unitario, subtotal) VALUES
(3, 2, 2.000, 180.00, 360.00),
(3, 5, 1.500, 150.00, 225.00);

-- ========================================
-- 11. PAGOS DE VENTA (depende de Ventas y Medios de Pago)
-- ========================================

-- Venta 1 - Pago completo en efectivo
INSERT INTO pagos_venta (id_venta, id_medio_pago, monto) VALUES
(1, 1, 300.00);

-- Venta 2 - A crédito (sin pago inmediato)
-- No insertamos pagos porque es a crédito

-- Venta 3 - Pago mixto (efectivo + tarjeta)
INSERT INTO pagos_venta (id_venta, id_medio_pago, monto) VALUES
(3, 1, 200.00),  -- Efectivo
(3, 2, 200.00);  -- Tarjeta de débito

-- ========================================
-- 12. ABONOS (depende de Clientes, Usuarios, Medios de Pago)
-- ========================================

-- Hotel Plaza paga parte de su deuda
INSERT INTO abonos (id_cliente, id_usuario, id_medio_pago, monto, observaciones) VALUES
(3, 1, 4, 1000.00, 'Abono parcial a cuenta'),
(3, 2, 1, 500.00, 'Segundo abono en efectivo');

-- ========================================
-- FIN DEL SCRIPT
-- ========================================

-- VERIFICACIÓN: Puedes ejecutar estos queries para verificar que todo se insertó correctamente

-- SELECT COUNT(*) FROM categorias;           -- Esperado: 4
-- SELECT COUNT(*) FROM sucursales;           -- Esperado: 3
-- SELECT COUNT(*) FROM medios_pago;          -- Esperado: 4
-- SELECT COUNT(*) FROM productos;            -- Esperado: 5
-- SELECT COUNT(*) FROM usuarios;             -- Esperado: 3
-- SELECT COUNT(*) FROM clientes;             -- Esperado: 3
-- SELECT COUNT(*) FROM inventario;           -- Esperado: 4
-- SELECT COUNT(*) FROM movimientos_inventario; -- Esperado: 3
-- SELECT COUNT(*) FROM ventas;               -- Esperado: 3
-- SELECT COUNT(*) FROM detalle_ventas;       -- Esperado: 5
-- SELECT COUNT(*) FROM pagos_venta;          -- Esperado: 3
-- SELECT COUNT(*) FROM abonos;               -- Esperado: 2
