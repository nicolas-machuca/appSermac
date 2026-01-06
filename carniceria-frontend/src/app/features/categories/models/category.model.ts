export interface Category {
  id_categoria: number;
  nombre: string;
  dias_vida_util: number | null;
  created_at?: string;
  updated_at?: string;
}

export interface CreateCategoryRequest {
  nombre: string;
  dias_vida_util: number | null;
}

export interface UpdateCategoryRequest {
  nombre: string;
  dias_vida_util: number | null;
}
