/**
 * Dual Unit Models
 * Modelos e interfaces para el sistema de inventario dual (peso + piezas)
 */

// ============================================================================
// INTERFACES DE MODELOS
// ============================================================================

/**
 * Product - Producto con soporte para unidad dual
 */
export interface Product {
  id_producto: number;
  codigo: string;
  nombre: string;
  id_categoria: number;
  precio_venta: number;
  precio_costo?: number;
  unidad_medida?: string; // Unidad principal (KG, UNIDAD, etc.)
  stock_minimo?: number;
  activo?: boolean;
  created_at?: string;
  updated_at?: string;

  // Campos de unidad dual
  unidad_medida_secundaria?: string; // Unidad secundaria (PIEZAS, etc.)
  factor_conversion?: number; // Factor de conversión (ej: 4.5 piezas por kg)
  conversion_es_aproximada?: boolean; // true si el factor varía
}

/**
 * Inventory - Inventario con cantidades duales
 */
export interface Inventory {
  id_inventario: number;
  id_sucursal: number;
  id_producto: number;
  cantidad_principal?: number; // Cantidad en unidad principal (ej: kg)
  cantidad_secundaria?: number; // Cantidad en unidad secundaria (ej: piezas)
  fecha_actualizacion?: string;
}

/**
 * MovimientoInventario - Movimiento de inventario con tracking dual
 */
export interface MovimientoInventario {
  id_movimiento: number;
  id_sucursal: number;
  id_producto: number;
  id_usuario: number;
  tipo: 'ENTRADA' | 'SALIDA' | 'AJUSTE' | 'TRASPASO';
  cantidad_principal: number;
  cantidad_secundaria?: number;
  unidad_afectada: 'PRINCIPAL' | 'SECUNDARIA' | 'AMBAS';
  observaciones?: string;
  fecha_movimiento?: string;
}

/**
 * SaleDetail - Detalle de venta con unidad vendida
 */
export interface SaleDetail {
  id_detalle: number;
  id_venta: number;
  id_producto: number;
  cantidad: number;
  precio_unitario: number;
  subtotal: number;
  unidad_vendida?: string; // Unidad en la que se vendió (KG, PIEZAS, etc.)
  created_at?: string;
}

/**
 * AlertaInventario - Alerta de discrepancia en inventario dual
 */
export interface AlertaInventario {
  id_alerta: number;
  id_sucursal: number;
  id_producto: number;
  tipo_alerta: string;
  severidad: 'BAJA' | 'MEDIA' | 'ALTA';

  // Datos de discrepancia
  cantidad_principal?: number;
  cantidad_secundaria?: number;
  factor_esperado?: number;
  factor_real?: number;
  porcentaje_diferencia?: number;

  // Metadatos
  fecha_deteccion?: string;
  resuelta: boolean;
  fecha_resolucion?: string;
  id_usuario_resolucion?: number;
  observaciones_resolucion?: string;
  created_at?: string;

  // Campos enriquecidos (del JOIN en backend)
  producto_nombre?: string;
  sucursal_nombre?: string;
}

// ============================================================================
// REQUEST/RESPONSE TYPES
// ============================================================================

/**
 * CompleteSaleRequest - Request para procesar una venta completa
 */
export interface CompleteSaleRequest {
  id_sucursal: number;
  id_cliente?: number;
  id_usuario: number;
  numero_boleta: number;
  tipo_venta: 'CONTADO' | 'CREDITO';
  descuento: number;
  detalles: SaleDetailItem[];
  pagos: PaymentItem[];
}

/**
 * SaleDetailItem - Item de producto en el carrito/venta
 */
export interface SaleDetailItem {
  id_producto: number;
  cantidad: number;
  precio_unitario: number;
  unidad_vendida?: string; // NUEVO: KG, PIEZAS, etc.
}

/**
 * PaymentItem - Item de pago en venta
 */
export interface PaymentItem {
  id_medio_pago: number;
  monto: number;
}

/**
 * DiscrepanciaInfo - Información sobre discrepancia detectada
 */
export interface DiscrepanciaInfo {
  tieneDiscrepancia: boolean;
  factorEsperado: number;
  factorReal: number;
  porcentajeDiferencia: number;
  mensaje: string;
}

// ============================================================================
// HELPER CLASS PARA DUAL UNIT
// ============================================================================

/**
 * DualUnitHelper
 * Clase helper con métodos estáticos para trabajar con unidades duales
 */
export class DualUnitHelper {
  /**
   * Verifica si un producto tiene unidad dual configurada
   */
  static hasDualUnit(product: Product): boolean {
    return !!(
      product.unidad_medida_secundaria &&
      product.factor_conversion &&
      product.factor_conversion > 0
    );
  }

  /**
   * Calcula cantidad secundaria a partir de cantidad principal
   * @param product Producto con configuración dual
   * @param cantidadPrincipal Cantidad en unidad principal
   * @returns Cantidad en unidad secundaria o null si no aplica
   * @example
   * // 2.5 kg * 4.5 piezas/kg = 11.25 piezas
   * calcularSecundaria(producto, 2.5) // 11.25
   */
  static calcularSecundaria(
    product: Product,
    cantidadPrincipal: number
  ): number | null {
    if (!this.hasDualUnit(product)) {
      return null;
    }
    return cantidadPrincipal * product.factor_conversion!;
  }

  /**
   * Calcula cantidad principal a partir de cantidad secundaria
   * @param product Producto con configuración dual
   * @param cantidadSecundaria Cantidad en unidad secundaria
   * @returns Cantidad en unidad principal o null si no aplica
   * @example
   * // 9 piezas / 4.5 piezas/kg = 2.0 kg
   * calcularPrincipal(producto, 9) // 2.0
   */
  static calcularPrincipal(
    product: Product,
    cantidadSecundaria: number
  ): number | null {
    if (!this.hasDualUnit(product) || product.factor_conversion === 0) {
      return null;
    }
    return cantidadSecundaria / product.factor_conversion!;
  }

  /**
   * Calcula discrepancia entre cantidades reales y esperadas
   * @param inventory Inventario con ambas cantidades
   * @param product Producto con factor de conversión
   * @returns Información de discrepancia o null si no aplica
   */
  static calcularDiscrepancia(
    inventory: Inventory,
    product: Product
  ): DiscrepanciaInfo | null {
    // Solo aplicable a productos con dual unit
    if (!this.hasDualUnit(product)) {
      return null;
    }

    // Ambas cantidades deben existir
    if (
      !inventory.cantidad_principal ||
      !inventory.cantidad_secundaria ||
      inventory.cantidad_principal === 0
    ) {
      return null;
    }

    // Factor real = cantidad_secundaria / cantidad_principal
    const factorReal =
      inventory.cantidad_secundaria / inventory.cantidad_principal;
    const factorEsperado = product.factor_conversion!;

    // Diferencia porcentual
    const diferencia = ((factorReal - factorEsperado) / factorEsperado) * 100;

    // Determinar umbral según si es aproximado o exacto
    const umbral = product.conversion_es_aproximada ? 10 : 5;

    const tieneDiscrepancia = Math.abs(diferencia) > umbral;

    let mensaje = '';
    if (tieneDiscrepancia) {
      if (diferencia > 0) {
        mensaje = `Hay más piezas de lo esperado (${diferencia.toFixed(
          1
        )}% más)`;
      } else {
        mensaje = `Hay menos piezas de lo esperado (${Math.abs(
          diferencia
        ).toFixed(1)}% menos)`;
      }
    }

    return {
      tieneDiscrepancia,
      factorEsperado,
      factorReal,
      porcentajeDiferencia: diferencia,
      mensaje,
    };
  }

  /**
   * Formatea cantidad con unidad apropiada
   * @param cantidad Cantidad a formatear
   * @param unidad Unidad de medida
   * @param decimales Número de decimales (default: 2 para peso, 0 para piezas)
   */
  static formatearCantidad(
    cantidad: number,
    unidad?: string,
    decimales?: number
  ): string {
    // Determinar decimales según unidad
    if (decimales === undefined) {
      decimales =
        unidad === 'PIEZAS' || unidad === 'UNIDAD' || unidad === 'UN' ? 0 : 2;
    }

    const cantidadFormateada = cantidad.toFixed(decimales);
    return unidad ? `${cantidadFormateada} ${unidad}` : cantidadFormateada;
  }

  /**
   * Obtiene el step apropiado para input según unidad
   * Para peso: 0.1 (permite decimales)
   * Para piezas: 1 (solo enteros)
   */
  static getInputStep(unidad?: string): number {
    return unidad === 'PIEZAS' || unidad === 'UNIDAD' || unidad === 'UN'
      ? 1
      : 0.1;
  }

  /**
   * Valida que la cantidad sea apropiada para la unidad
   */
  static validarCantidad(cantidad: number, unidad?: string): boolean {
    if (cantidad <= 0) {
      return false;
    }

    // Si es unidad de piezas, verificar que sea entero
    if (unidad === 'PIEZAS' || unidad === 'UNIDAD' || unidad === 'UN') {
      return Number.isInteger(cantidad);
    }

    return true;
  }
}

// ============================================================================
// CONSTANTS
// ============================================================================

/**
 * Unidades de medida disponibles en el sistema
 */
export const UNIDADES_MEDIDA = [
  { value: 'KG', label: 'Kilogramo (kg)' },
  { value: 'G', label: 'Gramo (g)' },
  { value: 'UNIDAD', label: 'Unidad (un)' },
  { value: 'PIEZAS', label: 'Piezas' },
  { value: 'LT', label: 'Litro (lt)' },
  { value: 'ML', label: 'Mililitro (ml)' },
  { value: 'CAJA', label: 'Caja' },
  { value: 'PACK', label: 'Pack' },
] as const;

/**
 * Tipos de alerta de inventario
 */
export const TIPOS_ALERTA = {
  DISCREPANCIA_CONVERSION: 'Discrepancia de conversión',
  STOCK_NEGATIVO: 'Stock negativo',
} as const;

/**
 * Colores por severidad de alerta
 */
export const COLORES_SEVERIDAD = {
  BAJA: {
    bg: 'bg-green-100',
    text: 'text-green-800',
    border: 'border-green-500',
  },
  MEDIA: {
    bg: 'bg-yellow-100',
    text: 'text-yellow-800',
    border: 'border-yellow-500',
  },
  ALTA: {
    bg: 'bg-red-100',
    text: 'text-red-800',
    border: 'border-red-500',
  },
} as const;
