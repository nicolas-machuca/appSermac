# Datos Semilla para Postman - API Carnicería

Este archivo contiene datos de ejemplo para probar todos los endpoints en Postman.

**IMPORTANTE:** Debes crear los datos en el orden indicado debido a las Foreign Keys.

---

## ORDEN DE INSERCIÓN

1. Categorías (sin dependencias)
2. Sucursales (sin dependencias)
3. Medios de Pago (sin dependencias)
4. Productos (depende de Categorías)
5. Usuarios (depende de Sucursales)
6. Clientes (sin dependencias)
7. Inventario (depende de Sucursales y Productos)
8. Movimientos de Inventario (depende de Sucursales, Productos, Usuarios)
9. Ventas (depende de Sucursales, Clientes, Usuarios)
10. Detalles de Venta (depende de Ventas y Productos)
11. Pagos de Venta (depende de Ventas y Medios de Pago)
12. Abonos (depende de Clientes, Usuarios, Medios de Pago)

---

## 1. CATEGORÍAS

**Endpoint:** `POST http://localhost:8080/categorias`

### Categoría 1 - Carnes Rojas
```json
{
  "nombre": "Carnes Rojas",
  "dias_vida_util": 5
}
```

### Categoría 2 - Aves
```json
{
  "nombre": "Aves",
  "dias_vida_util": 4
}
```

### Categoría 3 - Embutidos
```json
{
  "nombre": "Embutidos",
  "dias_vida_util": 15
}
```

### Categoría 4 - Cerdo
```json
{
  "nombre": "Cerdo",
  "dias_vida_util": 5
}
```

---

## 2. SUCURSALES

**Endpoint:** `POST http://localhost:8080/sucursales`

### Sucursal 1 - Casa Matriz
```json
{
  "codigo": "SUC-01",
  "nombre": "Carnicería El Buen Corte - Casa Matriz",
  "direccion": "Av. Principal 123, Centro",
  "telefono": "555-0001",
  "activa": true
}
```

### Sucursal 2 - Sucursal Norte
```json
{
  "codigo": "SUC-02",
  "nombre": "Carnicería El Buen Corte - Norte",
  "direccion": "Calle Norte 456, Zona Industrial",
  "telefono": "555-0002",
  "activa": true
}
```

### Sucursal 3 - Sucursal Sur
```json
{
  "codigo": "SUC-03",
  "nombre": "Carnicería El Buen Corte - Sur",
  "direccion": "Av. Sur 789, Col. Jardines",
  "telefono": "555-0003",
  "activa": true
}
```

---

## 3. MEDIOS DE PAGO

**Endpoint:** `POST http://localhost:8080/medios_pago`

### Medio 1 - Efectivo
```json
{
  "codigo": "EFECTIVO",
  "nombre": "Efectivo",
  "activo": true
}
```

### Medio 2 - Tarjeta de Débito
```json
{
  "codigo": "TARJ-DEB",
  "nombre": "Tarjeta de Débito",
  "activo": true
}
```

### Medio 3 - Tarjeta de Crédito
```json
{
  "codigo": "TARJ-CRED",
  "nombre": "Tarjeta de Crédito",
  "activo": true
}
```

### Medio 4 - Transferencia
```json
{
  "codigo": "TRANSF",
  "nombre": "Transferencia Bancaria",
  "activo": true
}
```

---

## 4. PRODUCTOS

**Endpoint:** `POST http://localhost:8080/productos`

**NOTA:** Asegúrate de usar los `id_categoria` correctos que se generaron en tu BD.

### Producto 1 - Carne Molida de Res
```json
{
  "codigo": "CARNE-001",
  "nombre": "Carne Molida de Res",
  "id_categoria": 1,
  "precio_venta": 120.00,
  "precio_costo": 85.00,
  "unidad_medida": "KG",
  "stock_minimo": 10.000,
  "activo": true
}
```

### Producto 2 - Bistec de Res
```json
{
  "codigo": "CARNE-002",
  "nombre": "Bistec de Res",
  "id_categoria": 1,
  "precio_venta": 180.00,
  "precio_costo": 130.00,
  "unidad_medida": "KG",
  "stock_minimo": 8.000,
  "activo": true
}
```

### Producto 3 - Pechuga de Pollo
```json
{
  "codigo": "AVE-001",
  "nombre": "Pechuga de Pollo",
  "id_categoria": 2,
  "precio_venta": 95.00,
  "precio_costo": 65.00,
  "unidad_medida": "KG",
  "stock_minimo": 15.000,
  "activo": true
}
```

### Producto 4 - Chorizo Parrillero
```json
{
  "codigo": "EMB-001",
  "nombre": "Chorizo Parrillero",
  "id_categoria": 3,
  "precio_venta": 110.00,
  "precio_costo": 75.00,
  "unidad_medida": "KG",
  "stock_minimo": 5.000,
  "activo": true
}
```

### Producto 5 - Costillas de Cerdo
```json
{
  "codigo": "CERDO-001",
  "nombre": "Costillas de Cerdo",
  "id_categoria": 4,
  "precio_venta": 150.00,
  "precio_costo": 105.00,
  "unidad_medida": "KG",
  "stock_minimo": 6.000,
  "activo": true
}
```

---

## 5. USUARIOS

**Endpoint:** `POST http://localhost:8080/usuarios`

**NOTA:** En producción deberías hashear las contraseñas. Por ahora solo son ejemplos.

### Usuario 1 - Admin Casa Matriz
```json
{
  "id_sucursal": 1,
  "username": "admin.matriz",
  "password_hash": "admin123",
  "nombre": "Carlos Administrador",
  "rol": "ADMIN",
  "activo": true
}
```

### Usuario 2 - Vendedor Norte
```json
{
  "id_sucursal": 2,
  "username": "vendedor.norte",
  "password_hash": "vendedor123",
  "nombre": "María Vendedora",
  "rol": "VENDEDOR",
  "activo": true
}
```

### Usuario 3 - Cajero Sur
```json
{
  "id_sucursal": 3,
  "username": "cajero.sur",
  "password_hash": "cajero123",
  "nombre": "Juan Cajero",
  "rol": "CAJERO",
  "activo": true
}
```

---

## 6. CLIENTES

**Endpoint:** `POST http://localhost:8080/clientes`

### Cliente 1 - Cliente Minorista
```json
{
  "rut": "12345678-9",
  "nombre": "Pedro González",
  "telefono": "555-1001",
  "email": "pedro.gonzalez@email.com",
  "tiene_credito": false,
  "limite_credito": 0.00,
  "saldo_pendiente": 0.00,
  "activo": true
}
```

### Cliente 2 - Restaurante (Mayorista con Crédito)
```json
{
  "rut": "98765432-1",
  "nombre": "Restaurante El Sabor",
  "telefono": "555-2001",
  "email": "compras@elsabor.com",
  "tiene_credito": true,
  "limite_credito": 10000.00,
  "saldo_pendiente": 0.00,
  "activo": true
}
```

### Cliente 3 - Hotel (Mayorista con Crédito)
```json
{
  "rut": "11223344-5",
  "nombre": "Hotel Plaza",
  "telefono": "555-3001",
  "email": "cocina@hotelplaza.com",
  "tiene_credito": true,
  "limite_credito": 15000.00,
  "saldo_pendiente": 2500.00,
  "activo": true
}
```

---

## 7. INVENTARIO

**Endpoint:** `POST http://localhost:8080/inventario`

**NOTA:** Usa los IDs reales de sucursales y productos.

### Inventario 1 - Carne Molida en Matriz
```json
{
  "id_sucursal": 1,
  "id_producto": 1,
  "cantidad": 50.500
}
```

### Inventario 2 - Bistec en Matriz
```json
{
  "id_sucursal": 1,
  "id_producto": 2,
  "cantidad": 30.000
}
```

### Inventario 3 - Pechuga en Norte
```json
{
  "id_sucursal": 2,
  "id_producto": 3,
  "cantidad": 40.000
}
```

### Inventario 4 - Chorizo en Sur
```json
{
  "id_sucursal": 3,
  "id_producto": 4,
  "cantidad": 25.000
}
```

---

## 8. MOVIMIENTOS DE INVENTARIO

**Endpoint:** `POST http://localhost:8080/movimientos_inventario`

### Movimiento 1 - Entrada de Carne Molida
```json
{
  "id_sucursal": 1,
  "id_producto": 1,
  "id_usuario": 1,
  "tipo": "ENTRADA",
  "cantidad": 50.500,
  "observaciones": "Compra a proveedor Don Pedro"
}
```

### Movimiento 2 - Salida por Venta
```json
{
  "id_sucursal": 1,
  "id_producto": 1,
  "id_usuario": 1,
  "tipo": "SALIDA",
  "cantidad": -2.500,
  "observaciones": "Venta al cliente"
}
```

### Movimiento 3 - Ajuste por Merma
```json
{
  "id_sucursal": 2,
  "id_producto": 3,
  "id_usuario": 2,
  "tipo": "AJUSTE",
  "cantidad": -1.000,
  "observaciones": "Merma por mal estado"
}
```

---

## 9. VENTAS

**Endpoint:** `POST http://localhost:8080/ventas`

### Venta 1 - Venta al Contado
```json
{
  "id_sucursal": 1,
  "id_cliente": 1,
  "id_usuario": 1,
  "numero_boleta": 1001,
  "subtotal": 300.00,
  "descuento": 0.00,
  "total": 300.00,
  "tipo_venta": "CONTADO",
  "estado": "COMPLETADA"
}
```

### Venta 2 - Venta a Crédito (Restaurante)
```json
{
  "id_sucursal": 2,
  "id_cliente": 2,
  "id_usuario": 2,
  "numero_boleta": 2001,
  "subtotal": 2000.00,
  "descuento": 100.00,
  "total": 1900.00,
  "tipo_venta": "CREDITO",
  "estado": "COMPLETADA"
}
```

### Venta 3 - Venta Anónima (sin cliente)
```json
{
  "id_sucursal": 1,
  "id_cliente": null,
  "id_usuario": 1,
  "numero_boleta": 1002,
  "subtotal": 450.00,
  "descuento": 50.00,
  "total": 400.00,
  "tipo_venta": "CONTADO",
  "estado": "COMPLETADA"
}
```

---

## 10. DETALLES DE VENTA

**Endpoint:** `POST http://localhost:8080/detalle_ventas`

**NOTA:** Estos detalles corresponden a la Venta 1 (id_venta = 1)

### Detalle 1 - 2.5kg de Carne Molida
```json
{
  "id_venta": 1,
  "id_producto": 1,
  "cantidad": 2.500,
  "precio_unitario": 120.00,
  "subtotal": 300.00
}
```

**Para Venta 2:**

### Detalle 2 - 10kg de Pechuga
```json
{
  "id_venta": 2,
  "id_producto": 3,
  "cantidad": 10.000,
  "precio_unitario": 95.00,
  "subtotal": 950.00
}
```

### Detalle 3 - 5kg de Chorizo
```json
{
  "id_venta": 2,
  "id_producto": 4,
  "cantidad": 7.000,
  "precio_unitario": 110.00,
  "subtotal": 770.00
}
```

---

## 11. PAGOS DE VENTA

**Endpoint:** `POST http://localhost:8080/pagos_venta`

### Pago 1 - Venta 1 pagada en Efectivo
```json
{
  "id_venta": 1,
  "id_medio_pago": 1,
  "monto": 300.00
}
```

### Pago 2 - Venta 3 con Pago Mixto (Efectivo)
```json
{
  "id_venta": 3,
  "id_medio_pago": 1,
  "monto": 200.00
}
```

### Pago 3 - Venta 3 con Pago Mixto (Tarjeta)
```json
{
  "id_venta": 3,
  "id_medio_pago": 2,
  "monto": 200.00
}
```

---

## 12. ABONOS

**Endpoint:** `POST http://localhost:8080/abonos`

**NOTA:** Los abonos reducen el saldo_pendiente del cliente

### Abono 1 - Hotel paga parte de su deuda
```json
{
  "id_cliente": 3,
  "id_usuario": 1,
  "id_medio_pago": 4,
  "monto": 1000.00,
  "observaciones": "Abono parcial a cuenta"
}
```

### Abono 2 - Hotel paga más deuda
```json
{
  "id_cliente": 3,
  "id_usuario": 2,
  "id_medio_pago": 1,
  "monto": 500.00,
  "observaciones": "Segundo abono en efectivo"
}
```

---

## ENDPOINTS PARA PROBAR (GET)

Después de insertar los datos, prueba estos endpoints:

- `GET http://localhost:8080/categorias` - Ver todas las categorías
- `GET http://localhost:8080/productos` - Ver todos los productos ACTIVOS
- `GET http://localhost:8080/sucursales` - Ver todas las sucursales ACTIVAS
- `GET http://localhost:8080/usuarios` - Ver todos los usuarios ACTIVOS (sin passwords)
- `GET http://localhost:8080/clientes` - Ver todos los clientes ACTIVOS
- `GET http://localhost:8080/inventario` - Ver todo el inventario
- `GET http://localhost:8080/ventas` - Ver todas las ventas
- `GET http://localhost:8080/productos/1` - Ver un producto específico
- `GET http://localhost:8080/clientes/3` - Ver el cliente Hotel con su saldo

---

## ENDPOINTS PARA PROBAR (UPDATE)

**Ejemplo:** Actualizar precio de un producto

`PUT http://localhost:8080/productos/1`
```json
{
  "codigo": "CARNE-001",
  "nombre": "Carne Molida de Res Premium",
  "id_categoria": 1,
  "precio_venta": 135.00,
  "precio_costo": 90.00,
  "unidad_medida": "KG",
  "stock_minimo": 10.000,
  "activo": true
}
```

---

## ENDPOINTS PARA PROBAR (DELETE - Soft Delete)

**Ejemplo:** "Eliminar" un producto (marcarlo como inactivo)

`DELETE http://localhost:8080/productos/1`

Luego verifica con `GET /productos` que ya no aparece (porque solo muestra activos).

---

## NOTAS IMPORTANTES

1. **IDs Autogenerados:** Los IDs que ves en los ejemplos (1, 2, 3) son referenciales. Usa los IDs REALES que PostgreSQL generó en tu base de datos.

2. **Orden de Inserción:** Respeta el orden indicado al inicio para evitar errores de Foreign Key.

3. **Soft Delete:** Las entidades con campo `activo`/`activa` usan soft delete. El DELETE las marca como inactivas en vez de eliminarlas físicamente.

4. **Hard Delete:** Categorías, Inventario, Movimientos, Ventas, Detalles, Pagos y Abonos usan DELETE físico (se eliminan de verdad de la BD).

5. **Campos Nullable:** Algunos campos son opcionales y puedes omitirlos del JSON si quieres usar los valores DEFAULT de la BD.

6. **Passwords:** En producción, SIEMPRE hashea las contraseñas con bcrypt antes de guardarlas.
