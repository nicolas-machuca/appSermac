import { Injectable, inject, signal } from '@angular/core';
import { HttpClient } from '@angular/common/http';
import { Observable, tap } from 'rxjs';
import { environment } from '../../../../environments/environment';
import { Category } from '../models/product.model';

@Injectable({
  providedIn: 'root'
})
export class CategoriesService {
  private http = inject(HttpClient);
  private apiUrl = environment.apiUrl;

  // Signals for reactive state
  private categoriesSignal = signal<Category[]>([]);
  private loadingSignal = signal(false);

  // Read-only public signals
  readonly categories = this.categoriesSignal.asReadonly();
  readonly loading = this.loadingSignal.asReadonly();

  /**
   * Get all categories
   */
  getAllCategories(): Observable<Category[]> {
    this.loadingSignal.set(true);
    return this.http.get<Category[]>(`${this.apiUrl}/categorias`).pipe(
      tap({
        next: (categories) => {
          this.categoriesSignal.set(categories);
          this.loadingSignal.set(false);
        },
        error: () => {
          this.loadingSignal.set(false);
        }
      })
    );
  }

  /**
   * Get a single category by ID
   */
  getCategory(id: number): Observable<Category> {
    return this.http.get<Category>(`${this.apiUrl}/categorias/${id}`);
  }

  /**
   * Create a new category (ADMIN only)
   */
  createCategory(category: { codigo: string; nombre: string }): Observable<Category> {
    return this.http.post<Category>(`${this.apiUrl}/categorias`, category).pipe(
      tap(() => {
        // Refresh the category list after creation
        this.getAllCategories().subscribe();
      })
    );
  }

  /**
   * Update an existing category (ADMIN only)
   */
  updateCategory(id: number, category: Partial<Category>): Observable<Category> {
    return this.http.put<Category>(`${this.apiUrl}/categorias/${id}`, category).pipe(
      tap(() => {
        // Refresh the category list after update
        this.getAllCategories().subscribe();
      })
    );
  }

  /**
   * Delete a category (soft delete) (ADMIN only)
   */
  deleteCategory(id: number): Observable<any> {
    return this.http.delete(`${this.apiUrl}/categorias/${id}`).pipe(
      tap(() => {
        // Refresh the category list after deletion
        this.getAllCategories().subscribe();
      })
    );
  }

  /**
   * Get all categories (categories are always active, no activo field exists)
   */
  getActiveCategories(): Category[] {
    return this.categoriesSignal();
  }
}
