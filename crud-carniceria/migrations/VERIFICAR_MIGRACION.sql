-- ============================================================================
-- SCRIPT DE VERIFICACIÓN: Migration 001 - Dual Unit Support
-- ============================================================================
-- Ejecuta este script después de la migración para verificar que todo está OK

\echo '========================================'
\echo 'VERIFICANDO MIGRACIÓN DE DUAL UNIT'
\echo '========================================'
\echo ''

-- ============================================================================
-- 1. Verificar columnas de productos
-- ============================================================================
\echo '1. Verificando columnas en tabla productos...'
SELECT
    CASE
        WHEN COUNT(*) = 3 THEN '✅ OK: productos tiene 3 nuevas columnas'
        ELSE '❌ ERROR: productos NO tiene las columnas esperadas'
    END as resultado
FROM information_schema.columns
WHERE table_name = 'productos'
  AND column_name IN ('unidad_medida_secundaria', 'factor_conversion', 'conversion_es_aproximada');

-- ============================================================================
-- 2. Verificar columnas de inventario
-- ============================================================================
\echo ''
\echo '2. Verificando columnas en tabla inventario...'
SELECT
    CASE
        WHEN COUNT(*) >= 1 THEN '✅ OK: inventario tiene cantidad_principal y cantidad_secundaria'
        ELSE '❌ ERROR: inventario NO tiene las columnas esperadas'
    END as resultado
FROM information_schema.columns
WHERE table_name = 'inventario'
  AND column_name IN ('cantidad_principal', 'cantidad_secundaria');

-- ============================================================================
-- 3. Verificar tabla alertas_inventario
-- ============================================================================
\echo ''
\echo '3. Verificando tabla alertas_inventario...'
SELECT
    CASE
        WHEN COUNT(*) = 1 THEN '✅ OK: tabla alertas_inventario existe'
        ELSE '❌ ERROR: tabla alertas_inventario NO existe'
    END as resultado
FROM information_schema.tables
WHERE table_name = 'alertas_inventario';

-- ============================================================================
-- 4. Verificar triggers
-- ============================================================================
\echo ''
\echo '4. Verificando trigger validate_inventario_dual...'
SELECT
    CASE
        WHEN COUNT(*) >= 1 THEN '✅ OK: trigger validate_inventario_dual existe'
        ELSE '❌ ERROR: trigger NO existe'
    END as resultado
FROM information_schema.triggers
WHERE trigger_name = 'trg_validate_inventario_dual';

-- ============================================================================
-- 5. Verificar productos de prueba con dual unit
-- ============================================================================
\echo ''
\echo '5. Productos de prueba con dual unit:'
SELECT
    codigo,
    nombre,
    unidad_medida as unidad_principal,
    unidad_medida_secundaria,
    factor_conversion,
    conversion_es_aproximada
FROM productos
WHERE unidad_medida_secundaria IS NOT NULL
ORDER BY codigo;

-- ============================================================================
-- 6. Verificar inventario con cantidades duales
-- ============================================================================
\echo ''
\echo '6. Inventario con cantidades duales:'
SELECT
    p.codigo,
    p.nombre,
    i.cantidad_principal,
    p.unidad_medida,
    i.cantidad_secundaria,
    p.unidad_medida_secundaria,
    s.nombre as sucursal
FROM inventario i
JOIN productos p ON i.id_producto = p.id_producto
JOIN sucursales s ON i.id_sucursal = s.id_sucursal
WHERE p.unidad_medida_secundaria IS NOT NULL
ORDER BY p.codigo, s.nombre;

-- ============================================================================
-- 7. Verificar constraints
-- ============================================================================
\echo ''
\echo '7. Verificando constraints...'
SELECT
    CASE
        WHEN COUNT(*) >= 2 THEN '✅ OK: constraints de productos creados'
        ELSE '❌ ERROR: faltan constraints'
    END as resultado
FROM information_schema.table_constraints
WHERE table_name = 'productos'
  AND constraint_name IN ('chk_dual_unit_consistency', 'chk_different_units');

-- ============================================================================
-- 8. Contar detalle_ventas con unidad_vendida poblada
-- ============================================================================
\echo ''
\echo '8. Verificando migración de datos históricos (detalle_ventas):'
SELECT
    COUNT(*) as total_detalles,
    COUNT(unidad_vendida) as con_unidad_vendida,
    CASE
        WHEN COUNT(*) = COUNT(unidad_vendida) THEN '✅ OK: todos los detalles tienen unidad_vendida'
        ELSE '⚠️  ADVERTENCIA: algunos detalles no tienen unidad_vendida'
    END as resultado
FROM detalle_ventas;

-- ============================================================================
-- RESUMEN
-- ============================================================================
\echo ''
\echo '========================================'
\echo 'RESUMEN DE VERIFICACIÓN'
\echo '========================================'
\echo ''
\echo 'Si todos los checks muestran ✅ OK, la migración fue exitosa.'
\echo ''
\echo 'Próximos pasos:'
\echo '1. Actualizar el código del backend (models, controllers)'
\echo '2. Actualizar el código del frontend (interfaces, componentes)'
\echo '3. Ejecutar tests'
\echo ''
\echo 'Documentación completa en: migrations/README.md'
\echo '========================================'
