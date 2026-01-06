# Database Migrations - Sistema Dual Unit

Este directorio contiene scripts de migración para actualizar la base de datos del sistema de carnicería.

## Migration 001: Add Dual Unit Support

**Archivo**: `001_add_dual_unit_support.sql`

**Descripción**: Agrega soporte para manejar productos con unidades duales (peso + piezas) en todo el sistema.

### Qué hace esta migración:

1. **Tabla `productos`**: Agrega campos para definir unidad secundaria y factor de conversión
2. **Tabla `inventario`**: Permite mantener dos cantidades independientes (principal + secundaria)
3. **Tabla `movimientos_inventario`**: Rastrea ambas unidades en movimientos
4. **Tabla `detalle_ventas`**: Registra en qué unidad se vendió cada item
5. **Nueva tabla `alertas_inventario`**: Para detectar discrepancias automáticamente
6. **Constraints y Triggers**: Validaciones de integridad
7. **Índices**: Para optimizar consultas
8. **Migración de datos históricos**: Pobla campos nuevos en registros existentes

### Cómo ejecutar la migración

#### Opción 1: Usando psql (Recomendado)

```bash
# 1. Asegúrate de tener la base de datos TEST1 corriendo
# 2. Navega al directorio de migrations
cd C:\Users\nicol\Desktop\appSermac\crud-carniceria\migrations

# 3. IMPORTANTE: Haz un backup primero
pg_dump -U postgres -d TEST1 > backup_before_migration_$(date +%Y%m%d).sql

# 4. Ejecuta la migración
psql -U postgres -d TEST1 -f 001_add_dual_unit_support.sql

# Si todo sale bien, verás el mensaje de éxito
```

#### Opción 2: Usando pgAdmin

1. Abre pgAdmin
2. Conecta a tu base de datos `TEST1`
3. Abre el Query Tool (Tools > Query Tool)
4. Abre el archivo `001_add_dual_unit_support.sql`
5. Ejecuta el script (F5 o botón Execute)
6. Verifica que veas el mensaje de éxito

#### Opción 3: Copiar y pegar en cualquier cliente SQL

1. Abre el archivo `001_add_dual_unit_support.sql`
2. Copia todo el contenido
3. Pégalo en tu cliente SQL favorito
4. Ejecuta

### Verificar que la migración fue exitosa

```sql
-- Verificar que productos tiene las nuevas columnas
SELECT column_name, data_type
FROM information_schema.columns
WHERE table_name = 'productos'
  AND column_name IN ('unidad_medida_secundaria', 'factor_conversion', 'conversion_es_aproximada');
-- Deberías ver 3 filas

-- Verificar que inventario tiene cantidad_principal y cantidad_secundaria
SELECT column_name, data_type
FROM information_schema.columns
WHERE table_name = 'inventario'
  AND column_name IN ('cantidad_principal', 'cantidad_secundaria');
-- Deberías ver 2 filas

-- Verificar que tabla alertas_inventario existe
SELECT table_name FROM information_schema.tables WHERE table_name = 'alertas_inventario';
-- Deberías ver: alertas_inventario

-- Ver productos de prueba con dual unit
SELECT codigo, nombre, unidad_medida, unidad_medida_secundaria, factor_conversion
FROM productos
WHERE unidad_medida_secundaria IS NOT NULL;
-- Deberías ver al menos 2 productos (Carne Molida y Bistec)

-- Ver inventario con cantidades duales
SELECT p.nombre, i.cantidad_principal, i.cantidad_secundaria, p.unidad_medida, p.unidad_medida_secundaria
FROM inventario i
JOIN productos p ON i.id_producto = p.id_producto
WHERE p.unidad_medida_secundaria IS NOT NULL;
```

### Rollback (Revertir cambios)

Si necesitas revertir la migración:

```bash
# ADVERTENCIA: Esto eliminará todos los cambios de dual unit
psql -U postgres -d TEST1 -f 001_add_dual_unit_support_rollback.sql
```

**IMPORTANTE**: El rollback eliminará:
- Tabla `alertas_inventario` COMPLETA (con todos sus datos)
- Columnas de dual unit en `productos`, `inventario`, `movimientos_inventario`, `detalle_ventas`
- Los datos históricos NO se perderán, pero las columnas sí

### Problemas comunes

#### Error: "relation does not exist"
- **Causa**: La base de datos no tiene las tablas base
- **Solución**: Asegúrate de haber ejecutado primero el seed_data.sql

#### Error: "duplicate column name"
- **Causa**: La migración ya fue ejecutada
- **Solución**: No necesitas volver a ejecutarla, o ejecuta el rollback primero

#### Error: "permission denied"
- **Causa**: El usuario de PostgreSQL no tiene permisos
- **Solución**: Conéctate como superusuario (postgres) o con un usuario que tenga permisos de ALTER TABLE

#### Error en trigger o constraint
- **Causa**: Probablemente hay datos inconsistentes
- **Solución**: La migración hace ROLLBACK automático. Revisa los datos y ajusta la migración si es necesario

### Próximos pasos después de la migración

1. ✅ Verificar que las tablas tienen las nuevas columnas
2. ✅ Actualizar el código del backend (models, controllers)
3. ✅ Actualizar el código del frontend (interfaces, componentes)
4. ✅ Ejecutar tests end-to-end

### Datos de prueba incluidos

La migración actualiza automáticamente estos productos para usar dual unit:

| Producto | Unidad Principal | Unidad Secundaria | Factor |
|----------|------------------|-------------------|--------|
| Carne Molida de Res | KG | PIEZAS | 20.0 (porciones de 50g) |
| Bistec de Res | KG | PIEZAS | 4.5 (bistecs de ~220g) |

Puedes agregar más productos con dual unit mediante:

```sql
UPDATE productos
SET unidad_medida_secundaria = 'PIEZAS',
    factor_conversion = 18.0,
    conversion_es_aproximada = true
WHERE codigo = 'TU-CODIGO-AQUI';
```

## Contacto y Soporte

Si tienes problemas con la migración, verifica:
1. Que tienes PostgreSQL 12 o superior
2. Que la base de datos TEST1 existe y está accesible
3. Que tienes permisos de ALTER TABLE
4. Que hiciste backup antes de ejecutar

Para más información, revisa el plan de implementación completo en:
`C:\Users\nicol\.claude\plans\atomic-baking-wombat.md`
