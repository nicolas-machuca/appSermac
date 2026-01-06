-- Migration: 001_add_dual_unit_support.sql
-- Description: Agregar soporte para unidades duales (peso + piezas) en el sistema de inventario
-- Author: Claude Code
-- Date: 2026-01-05
-- Database: TEST1 (PostgreSQL)

-- IMPORTANTE: Este script se ejecuta en una transacción.
-- Si hay algún error, se hace ROLLBACK automático y no se aplica ningún cambio.

BEGIN;

-- ============================================================================
-- PASO 1: AGREGAR COLUMNAS A TABLA productos
-- ============================================================================

-- Agregar campos para definir unidad dual
ALTER TABLE productos
ADD COLUMN unidad_medida_secundaria VARCHAR(10) DEFAULT NULL,
ADD COLUMN factor_conversion NUMERIC(12,6) DEFAULT NULL,
ADD COLUMN conversion_es_aproximada BOOLEAN DEFAULT true;

-- Comentarios para documentación
COMMENT ON COLUMN productos.unidad_medida_secundaria IS 'Unidad secundaria opcional (ej: PIEZAS cuando principal es KG). NULL si no usa dual unit.';
COMMENT ON COLUMN productos.factor_conversion IS 'Factor de conversión: cuántas unidades secundarias hay por unidad principal (ej: 4.5 piezas por kg). NULL si no usa dual unit.';
COMMENT ON COLUMN productos.conversion_es_aproximada IS 'true si el factor varía entre entregas, false si es exacto. Afecta umbrales de alertas.';

-- ============================================================================
-- PASO 2: AGREGAR COLUMNA A TABLA inventario
-- ============================================================================

-- Renombrar campo actual para claridad
ALTER TABLE inventario
RENAME COLUMN cantidad TO cantidad_principal;

-- Agregar campo para cantidad secundaria
ALTER TABLE inventario
ADD COLUMN cantidad_secundaria NUMERIC(12,3) DEFAULT NULL;

-- Comentarios para documentación
COMMENT ON COLUMN inventario.cantidad_principal IS 'Cantidad en unidad principal del producto (ej: kilogramos). Antes llamado "cantidad".';
COMMENT ON COLUMN inventario.cantidad_secundaria IS 'Cantidad en unidad secundaria si el producto tiene dual unit (ej: piezas). NULL si producto no usa dual unit.';

-- ============================================================================
-- PASO 3: AGREGAR COLUMNAS A TABLA movimientos_inventario
-- ============================================================================

-- Renombrar campo actual
ALTER TABLE movimientos_inventario
RENAME COLUMN cantidad TO cantidad_principal;

-- Agregar campos para dual tracking
ALTER TABLE movimientos_inventario
ADD COLUMN cantidad_secundaria NUMERIC(12,3) DEFAULT NULL,
ADD COLUMN unidad_afectada VARCHAR(20) DEFAULT 'PRINCIPAL';

-- Comentarios para documentación
COMMENT ON COLUMN movimientos_inventario.cantidad_principal IS 'Cantidad movida en unidad principal. Antes llamado "cantidad".';
COMMENT ON COLUMN movimientos_inventario.cantidad_secundaria IS 'Cantidad movida en unidad secundaria (si aplica). NULL si solo afecta principal.';
COMMENT ON COLUMN movimientos_inventario.unidad_afectada IS 'Indica qué unidad fue afectada: PRINCIPAL, SECUNDARIA o AMBAS. Útil para mermas específicas.';

-- ============================================================================
-- PASO 4: AGREGAR COLUMNA A TABLA detalle_ventas
-- ============================================================================

-- Agregar campo para registrar en qué unidad se vendió
ALTER TABLE detalle_ventas
ADD COLUMN unidad_vendida VARCHAR(10) DEFAULT NULL;

COMMENT ON COLUMN detalle_ventas.unidad_vendida IS 'Unidad en la que se realizó la venta (KG, PIEZAS, etc.). Para saber si vendió por peso o por pieza.';

-- ============================================================================
-- PASO 5: CREAR NUEVA TABLA alertas_inventario
-- ============================================================================

CREATE TABLE alertas_inventario (
  id_alerta SERIAL PRIMARY KEY,
  id_sucursal INTEGER NOT NULL REFERENCES sucursales(id_sucursal) ON DELETE CASCADE,
  id_producto INTEGER NOT NULL REFERENCES productos(id_producto) ON DELETE CASCADE,
  tipo_alerta VARCHAR(50) NOT NULL, -- DISCREPANCIA_CONVERSION, STOCK_NEGATIVO, etc.
  severidad VARCHAR(20) DEFAULT 'MEDIA', -- BAJA, MEDIA, ALTA

  -- Datos de la discrepancia
  cantidad_principal NUMERIC(12,3),
  cantidad_secundaria NUMERIC(12,3),
  factor_esperado NUMERIC(12,6),
  factor_real NUMERIC(12,6),
  porcentaje_diferencia NUMERIC(5,2),

  -- Metadatos
  fecha_deteccion TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  resuelta BOOLEAN DEFAULT false,
  fecha_resolucion TIMESTAMP,
  id_usuario_resolucion INTEGER REFERENCES usuarios(id_usuario),
  observaciones_resolucion TEXT,

  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Comentarios para documentación
COMMENT ON TABLE alertas_inventario IS 'Alertas automáticas de discrepancias en inventario dual. Detecta diferencias significativas entre peso y piezas.';
COMMENT ON COLUMN alertas_inventario.tipo_alerta IS 'Tipo de alerta generada. DISCREPANCIA_CONVERSION es la más común.';
COMMENT ON COLUMN alertas_inventario.severidad IS 'Nivel de severidad: BAJA (10-15%), MEDIA (15-20%), ALTA (>20% diferencia).';
COMMENT ON COLUMN alertas_inventario.porcentaje_diferencia IS 'Diferencia porcentual entre factor real y esperado. Positivo = más piezas, Negativo = menos piezas.';
COMMENT ON COLUMN alertas_inventario.resuelta IS 'false si alerta pendiente, true si ya fue resuelta por un usuario.';

-- ============================================================================
-- PASO 6: AGREGAR CONSTRAINTS
-- ============================================================================

-- Constraint: Si hay unidad secundaria, DEBE haber factor de conversión
ALTER TABLE productos
ADD CONSTRAINT chk_dual_unit_consistency
CHECK (
  (unidad_medida_secundaria IS NULL AND factor_conversion IS NULL) OR
  (unidad_medida_secundaria IS NOT NULL AND factor_conversion IS NOT NULL AND factor_conversion > 0)
);

-- Constraint: No permitir unidad principal = secundaria
ALTER TABLE productos
ADD CONSTRAINT chk_different_units
CHECK (
  unidad_medida_secundaria IS NULL OR
  unidad_medida != unidad_medida_secundaria
);

-- Constraint: Validar valores de unidad_afectada
ALTER TABLE movimientos_inventario
ADD CONSTRAINT chk_unidad_afectada
CHECK (unidad_afectada IN ('PRINCIPAL', 'SECUNDARIA', 'AMBAS'));

-- Constraint: Validar valores de severidad
ALTER TABLE alertas_inventario
ADD CONSTRAINT chk_severidad
CHECK (severidad IN ('BAJA', 'MEDIA', 'ALTA'));

-- ============================================================================
-- PASO 7: CREAR ÍNDICES
-- ============================================================================

-- Índice para productos con dual unit (búsquedas rápidas)
CREATE INDEX idx_productos_dual_unit ON productos(unidad_medida_secundaria)
WHERE unidad_medida_secundaria IS NOT NULL;

-- Índices para alertas (optimizar queries de alertas pendientes)
CREATE INDEX idx_alertas_pendientes ON alertas_inventario(resuelta, fecha_deteccion DESC)
WHERE resuelta = false;

CREATE INDEX idx_alertas_por_producto ON alertas_inventario(id_producto, fecha_deteccion DESC);

CREATE INDEX idx_alertas_por_sucursal ON alertas_inventario(id_sucursal, resuelta, severidad);

-- ============================================================================
-- PASO 8: CREAR TRIGGER PARA VALIDACIÓN DE INVENTARIO DUAL
-- ============================================================================

-- Función del trigger: validar que solo productos con dual unit tengan cantidad_secundaria
CREATE OR REPLACE FUNCTION validate_inventario_dual()
RETURNS TRIGGER AS $$
DECLARE
  tiene_unidad_sec BOOLEAN;
BEGIN
  -- Verificar si el producto tiene unidad secundaria
  SELECT (unidad_medida_secundaria IS NOT NULL) INTO tiene_unidad_sec
  FROM productos
  WHERE id_producto = NEW.id_producto;

  -- Si el producto NO tiene unidad secundaria, cantidad_secundaria DEBE ser NULL
  IF NOT tiene_unidad_sec AND NEW.cantidad_secundaria IS NOT NULL THEN
    RAISE EXCEPTION 'Product ID % does not support secondary unit. cantidad_secundaria must be NULL.', NEW.id_producto;
  END IF;

  -- Si el producto SÍ tiene unidad secundaria y se está insertando cantidad_secundaria,
  -- validar que no sea negativa
  IF tiene_unidad_sec AND NEW.cantidad_secundaria IS NOT NULL AND NEW.cantidad_secundaria < 0 THEN
    RAISE EXCEPTION 'cantidad_secundaria cannot be negative for product ID %', NEW.id_producto;
  END IF;

  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Aplicar trigger en INSERT y UPDATE de inventario
CREATE TRIGGER trg_validate_inventario_dual
BEFORE INSERT OR UPDATE ON inventario
FOR EACH ROW EXECUTE FUNCTION validate_inventario_dual();

-- ============================================================================
-- PASO 9: MIGRAR DATOS HISTÓRICOS
-- ============================================================================

-- Poblar unidad_vendida en detalle_ventas históricos
-- Se asume que se vendió en la unidad principal del producto
UPDATE detalle_ventas dv
SET unidad_vendida = p.unidad_medida
FROM productos p
WHERE dv.id_producto = p.id_producto
  AND dv.unidad_vendida IS NULL;

-- ============================================================================
-- PASO 10: POBLAR DATOS DE PRUEBA (OPCIONAL - SOLO DESARROLLO)
-- ============================================================================

-- Actualizar producto "Carne Molida de Res" para usar dual unit
-- Asumiendo que existe con id_producto = 1 (basado en seed_data.sql)
UPDATE productos
SET unidad_medida_secundaria = 'PIEZAS',
    factor_conversion = 20.0,  -- 1 kg = 20 porciones de 50g
    conversion_es_aproximada = true
WHERE codigo = 'CARNE-001' AND nombre LIKE '%Carne Molida%';

-- Actualizar producto "Bistec de Res" para usar dual unit
UPDATE productos
SET unidad_medida_secundaria = 'PIEZAS',
    factor_conversion = 4.5,   -- 1 kg = ~4.5 bistecs de 220g
    conversion_es_aproximada = true
WHERE nombre LIKE '%Bistec%' AND unidad_medida = 'KG';

-- Actualizar inventario de productos con dual unit
-- Solo si el producto fue actualizado con dual unit
UPDATE inventario i
SET cantidad_secundaria = (
  SELECT i.cantidad_principal * p.factor_conversion
  FROM productos p
  WHERE p.id_producto = i.id_producto
    AND p.unidad_medida_secundaria IS NOT NULL
)
WHERE EXISTS (
  SELECT 1 FROM productos p
  WHERE p.id_producto = i.id_producto
    AND p.unidad_medida_secundaria IS NOT NULL
);

-- ============================================================================
-- VERIFICACIÓN FINAL
-- ============================================================================

-- Verificar que las tablas tienen las nuevas columnas
DO $$
DECLARE
  col_count INTEGER;
BEGIN
  -- Verificar productos
  SELECT COUNT(*) INTO col_count
  FROM information_schema.columns
  WHERE table_name = 'productos'
    AND column_name IN ('unidad_medida_secundaria', 'factor_conversion', 'conversion_es_aproximada');

  IF col_count != 3 THEN
    RAISE EXCEPTION 'Migration failed: productos table missing dual unit columns';
  END IF;

  -- Verificar inventario
  SELECT COUNT(*) INTO col_count
  FROM information_schema.columns
  WHERE table_name = 'inventario'
    AND column_name IN ('cantidad_principal', 'cantidad_secundaria');

  IF col_count != 2 THEN
    RAISE EXCEPTION 'Migration failed: inventario table missing dual quantity columns';
  END IF;

  -- Verificar alertas_inventario existe
  SELECT COUNT(*) INTO col_count
  FROM information_schema.tables
  WHERE table_name = 'alertas_inventario';

  IF col_count != 1 THEN
    RAISE EXCEPTION 'Migration failed: alertas_inventario table not created';
  END IF;

  RAISE NOTICE 'Migration validation successful: All tables and columns created correctly';
END $$;

-- ============================================================================
-- COMMIT DE LA TRANSACCIÓN
-- ============================================================================

-- Si llegamos aquí, todo salió bien
COMMIT;

-- Mensaje de éxito
DO $$
BEGIN
  RAISE NOTICE '========================================';
  RAISE NOTICE 'MIGRATION 001_add_dual_unit_support.sql';
  RAISE NOTICE 'COMPLETED SUCCESSFULLY';
  RAISE NOTICE '========================================';
  RAISE NOTICE '';
  RAISE NOTICE 'Changes applied:';
  RAISE NOTICE '- productos: +3 columns (unidad_medida_secundaria, factor_conversion, conversion_es_aproximada)';
  RAISE NOTICE '- inventario: renamed cantidad -> cantidad_principal, +1 column (cantidad_secundaria)';
  RAISE NOTICE '- movimientos_inventario: renamed cantidad -> cantidad_principal, +2 columns';
  RAISE NOTICE '- detalle_ventas: +1 column (unidad_vendida)';
  RAISE NOTICE '- alertas_inventario: NEW TABLE created';
  RAISE NOTICE '- Constraints: 4 added';
  RAISE NOTICE '- Indexes: 4 created';
  RAISE NOTICE '- Triggers: 1 created (validate_inventario_dual)';
  RAISE NOTICE '- Historical data: detalle_ventas.unidad_vendida populated';
  RAISE NOTICE '';
  RAISE NOTICE 'You can now use dual unit system!';
  RAISE NOTICE '========================================';
END $$;
