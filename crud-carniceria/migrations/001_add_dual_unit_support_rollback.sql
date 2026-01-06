-- Rollback Migration: 001_add_dual_unit_support_rollback.sql
-- Description: Revertir cambios de dual unit system
-- Author: Claude Code
-- Date: 2026-01-05
-- Database: TEST1 (PostgreSQL)

-- ADVERTENCIA: Este script ELIMINA los cambios del sistema dual.
-- Solo ejecutar si necesitas revertir completamente la migración.

BEGIN;

-- ============================================================================
-- PASO 1: ELIMINAR TRIGGER Y FUNCIÓN
-- ============================================================================

DROP TRIGGER IF EXISTS trg_validate_inventario_dual ON inventario;
DROP FUNCTION IF EXISTS validate_inventario_dual();

-- ============================================================================
-- PASO 2: ELIMINAR ÍNDICES
-- ============================================================================

DROP INDEX IF EXISTS idx_productos_dual_unit;
DROP INDEX IF EXISTS idx_alertas_pendientes;
DROP INDEX IF EXISTS idx_alertas_por_producto;
DROP INDEX IF EXISTS idx_alertas_por_sucursal;

-- ============================================================================
-- PASO 3: ELIMINAR TABLA alertas_inventario
-- ============================================================================

DROP TABLE IF EXISTS alertas_inventario CASCADE;

-- ============================================================================
-- PASO 4: ELIMINAR CONSTRAINTS
-- ============================================================================

ALTER TABLE productos DROP CONSTRAINT IF EXISTS chk_dual_unit_consistency;
ALTER TABLE productos DROP CONSTRAINT IF EXISTS chk_different_units;
ALTER TABLE movimientos_inventario DROP CONSTRAINT IF EXISTS chk_unidad_afectada;

-- ============================================================================
-- PASO 5: ELIMINAR COLUMNAS DE detalle_ventas
-- ============================================================================

ALTER TABLE detalle_ventas DROP COLUMN IF EXISTS unidad_vendida;

-- ============================================================================
-- PASO 6: REVERTIR CAMBIOS EN movimientos_inventario
-- ============================================================================

ALTER TABLE movimientos_inventario DROP COLUMN IF EXISTS cantidad_secundaria;
ALTER TABLE movimientos_inventario DROP COLUMN IF EXISTS unidad_afectada;

-- Renombrar de vuelta
ALTER TABLE movimientos_inventario
RENAME COLUMN cantidad_principal TO cantidad;

-- ============================================================================
-- PASO 7: REVERTIR CAMBIOS EN inventario
-- ============================================================================

ALTER TABLE inventario DROP COLUMN IF EXISTS cantidad_secundaria;

-- Renombrar de vuelta
ALTER TABLE inventario
RENAME COLUMN cantidad_principal TO cantidad;

-- ============================================================================
-- PASO 8: ELIMINAR COLUMNAS DE productos
-- ============================================================================

ALTER TABLE productos DROP COLUMN IF EXISTS unidad_medida_secundaria;
ALTER TABLE productos DROP COLUMN IF EXISTS factor_conversion;
ALTER TABLE productos DROP COLUMN IF EXISTS conversion_es_aproximada;

-- ============================================================================
-- COMMIT DE LA TRANSACCIÓN
-- ============================================================================

COMMIT;

-- Mensaje de éxito
DO $$
BEGIN
  RAISE NOTICE '========================================';
  RAISE NOTICE 'ROLLBACK 001_add_dual_unit_support';
  RAISE NOTICE 'COMPLETED SUCCESSFULLY';
  RAISE NOTICE '========================================';
  RAISE NOTICE '';
  RAISE NOTICE 'All dual unit changes have been reverted';
  RAISE NOTICE 'Database is back to original state';
  RAISE NOTICE '========================================';
END $$;
