import { Injectable, inject, signal } from '@angular/core';
import { HttpClient } from '@angular/common/http';
import { Observable } from 'rxjs';
import { tap } from 'rxjs/operators';
import { environment } from '../../../../environments/environment';
import { Category, CreateCategoryRequest, UpdateCategoryRequest } from '../models/category.model';

@Injectable({
  providedIn: 'root'
})
export class CategoriesService {
  private http = inject(HttpClient);
  private apiUrl = environment.apiUrl;

  // Reactive state with signals
  private categoriesSignal = signal<Category[]>([]);
  private loadingSignal = signal(false);

  // Read-only signals for components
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
   * Create a new category
   */
  createCategory(category: CreateCategoryRequest): Observable<Category> {
    return this.http.post<Category>(`${this.apiUrl}/categorias`, category).pipe(
      tap((newCategory) => {
        // Add the new category to the local state
        const current = this.categoriesSignal();
        this.categoriesSignal.set([...current, newCategory]);
      })
    );
  }

  /**
   * Update an existing category
   */
  updateCategory(id: number, category: UpdateCategoryRequest): Observable<any> {
    return this.http.put<any>(`${this.apiUrl}/categorias/${id}`, category).pipe(
      tap(() => {
        // Update the category in local state
        const current = this.categoriesSignal();
        const updated = current.map(cat =>
          cat.id_categoria === id
            ? { ...cat, nombre: category.nombre, dias_vida_util: category.dias_vida_util }
            : cat
        );
        this.categoriesSignal.set(updated);
      })
    );
  }

  /**
   * Delete a category (hard delete)
   */
  deleteCategory(id: number): Observable<any> {
    return this.http.delete(`${this.apiUrl}/categorias/${id}`).pipe(
      tap(() => {
        // Remove the category from local state
        const current = this.categoriesSignal();
        const filtered = current.filter(cat => cat.id_categoria !== id);
        this.categoriesSignal.set(filtered);
      })
    );
  }
}
