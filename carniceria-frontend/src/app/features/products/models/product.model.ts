export interface Product {
  id_producto: number;
  codigo: string;
  nombre: string;
  id_categoria: number;
  precio_venta: number;
  precio_costo: number;
  unidad_medida: string;
  stock_minimo: number;
  activo: boolean;
  created_at?: string;
  updated_at?: string;
}

export interface Category {
  id_categoria: number;
  nombre: string;
  dias_vida_util: number | null;
  created_at?: string;
}

export interface ProductWithCategory {
  id_producto: number;
  codigo: string;
  nombre: string;
  precio_venta: number;
  precio_costo: number;
  unidad_medida: string;
  stock_minimo: number;
  activo: boolean;
  categoria: {
    id_categoria: number;
    nombre: string;
    dias_vida_util: number | null;
  };
  created_at?: string;
  updated_at?: string;
}

export interface ProductStock {
  id_producto: number;
  codigo_producto: string;
  nombre_producto: string;
  stock_por_sucursal: Array<{
    id_sucursal: number;
    nombre_sucursal: string;
    stock_actual: number;
    stock_minimo: number;
    bajo_stock_minimo: boolean;
  }>;
}

export interface CreateProductRequest {
  codigo: string;
  nombre: string;
  id_categoria: number;
  precio_venta: number;
  precio_costo: number;
  unidad_medida: string;
  stock_minimo: number;
}

export interface UpdateProductRequest {
  codigo?: string;
  nombre?: string;
  id_categoria?: number;
  precio_venta?: number;
  precio_costo?: number;
  unidad_medida?: string;
  stock_minimo?: number;
  activo?: boolean;
}
