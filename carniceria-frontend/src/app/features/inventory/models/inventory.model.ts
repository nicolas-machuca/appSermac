export interface Inventory {
  id_inventario: number;
  id_sucursal: number;
  id_producto: number;
  cantidad: number | null;
  fecha_actualizacion?: string;
}

export interface InventoryEnriched {
  id_inventario: number;
  sucursal: {
    id_sucursal: number;
    nombre: string;
  };
  producto: {
    id_producto: number;
    codigo: string;
    nombre: string;
    unidad_medida: string;
    stock_minimo: number;
  };
  cantidad: number;
  bajo_stock: boolean;
  fecha_actualizacion?: string;
}

export interface MovimientoInventario {
  id_movimiento: number;
  id_sucursal: number;
  id_producto: number;
  id_usuario: number;
  tipo: 'ENTRADA' | 'SALIDA' | 'AJUSTE' | 'TRASPASO';
  cantidad: number;
  observaciones: string | null;
  fecha_movimiento?: string;
}

export interface MovimientoEnriched {
  id_movimiento: number;
  sucursal: {
    id_sucursal: number;
    nombre: string;
  };
  producto: {
    id_producto: number;
    codigo: string;
    nombre: string;
    unidad_medida: string;
  };
  usuario: {
    id_usuario: number;
    nombre: string;
  };
  tipo: 'ENTRADA' | 'SALIDA' | 'AJUSTE' | 'TRASPASO';
  cantidad: number;
  observaciones: string | null;
  fecha_movimiento: string;
}

export interface CreateInventoryRequest {
  id_sucursal: number;
  id_producto: number;
  cantidad: number;
}

export interface UpdateInventoryRequest {
  id_sucursal?: number;
  id_producto?: number;
  cantidad?: number;
}

export interface CreateMovimientoRequest {
  id_sucursal: number;
  id_producto: number;
  id_usuario: number;
  tipo: 'ENTRADA' | 'SALIDA' | 'AJUSTE' | 'TRASPASO';
  cantidad: number;
  observaciones?: string;
}

export interface AjusteInventarioRequest {
  id_sucursal: number;
  id_producto: number;
  cantidad_nueva: number;
  observaciones?: string;
}
