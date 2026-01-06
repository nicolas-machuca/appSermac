import { Injectable, inject, signal } from '@angular/core';
import { HttpClient } from '@angular/common/http';
import { Observable, tap } from 'rxjs';
import { environment } from '../../../../environments/environment';
import {
  Product,
  ProductWithCategory,
  ProductStock,
  CreateProductRequest,
  UpdateProductRequest
} from '../models/product.model';

@Injectable({
  providedIn: 'root'
})
export class ProductsService {
  private http = inject(HttpClient);
  private apiUrl = environment.apiUrl;

  // Signals for reactive state
  private productsSignal = signal<ProductWithCategory[]>([]);
  private loadingSignal = signal(false);

  // Read-only public signals
  readonly products = this.productsSignal.asReadonly();
  readonly loading = this.loadingSignal.asReadonly();

  /**
   * Get all products enriched with category information
   */
  getAllProductsEnriched(): Observable<ProductWithCategory[]> {
    this.loadingSignal.set(true);
    return this.http.get<ProductWithCategory[]>(`${this.apiUrl}/productos/enriquecidos`).pipe(
      tap({
        next: (products) => {
          this.productsSignal.set(products);
          this.loadingSignal.set(false);
        },
        error: () => {
          this.loadingSignal.set(false);
        }
      })
    );
  }

  /**
   * Get a single product by ID
   */
  getProduct(id: number): Observable<Product> {
    return this.http.get<Product>(`${this.apiUrl}/productos/${id}`);
  }

  /**
   * Get product stock information across all branches
   */
  getProductStock(id: number): Observable<ProductStock> {
    return this.http.get<ProductStock>(`${this.apiUrl}/productos/${id}/stock`);
  }

  /**
   * Create a new product (ADMIN only)
   */
  createProduct(product: CreateProductRequest): Observable<Product> {
    return this.http.post<Product>(`${this.apiUrl}/productos`, product).pipe(
      tap(() => {
        // Refresh the product list after creation
        this.getAllProductsEnriched().subscribe();
      })
    );
  }

  /**
   * Update an existing product (ADMIN only)
   */
  updateProduct(id: number, product: UpdateProductRequest): Observable<any> {
    return this.http.put<any>(`${this.apiUrl}/productos/${id}`, product).pipe(
      tap(() => {
        // Refresh the product list after update to get updated enriched data
        this.getAllProductsEnriched().subscribe();
      })
    );
  }

  /**
   * Delete a product (soft delete - sets activo = false) (ADMIN only)
   */
  deleteProduct(id: number): Observable<any> {
    return this.http.delete(`${this.apiUrl}/productos/${id}`).pipe(
      tap(() => {
        // Update local state: mark product as inactive
        const current = this.productsSignal();
        const updated = current.map(p =>
          p.id_producto === id ? { ...p, activo: false } : p
        );
        this.productsSignal.set(updated);
      })
    );
  }

  /**
   * Search products locally (client-side filtering)
   * For server-side search, use a separate endpoint if available
   */
  searchProducts(term: string): ProductWithCategory[] {
    const searchTerm = term.toLowerCase().trim();
    if (!searchTerm) {
      return this.productsSignal();
    }

    return this.productsSignal().filter(product =>
      product.nombre.toLowerCase().includes(searchTerm) ||
      product.codigo.toLowerCase().includes(searchTerm) ||
      product.categoria.nombre.toLowerCase().includes(searchTerm)
    );
  }

  /**
   * Filter products by category
   */
  filterByCategory(categoryId: number | null): ProductWithCategory[] {
    if (!categoryId) {
      return this.productsSignal();
    }

    return this.productsSignal().filter(product =>
      product.categoria.id_categoria === categoryId
    );
  }

  /**
   * Get products with low stock
   */
  getLowStockProducts(): ProductWithCategory[] {
    return this.productsSignal().filter(product => {
      // Note: This is a simplified check. For accurate low stock info,
      // we would need to check against actual inventory levels
      return true; // Placeholder - will be implemented when inventory data is available
    });
  }
}
