import { Component, OnInit, inject, signal, computed } from '@angular/core';
import { CommonModule } from '@angular/common';
import { Router, RouterModule } from '@angular/router';
import { FormsModule } from '@angular/forms';
import { CategoriesService } from '../services/categories.service';
import { NotificationService } from '../../../core/services/notification.service';
import { AuthService } from '../../../core/services/auth.service';
import { Category } from '../models/category.model';

@Component({
  selector: 'app-category-list',
  standalone: true,
  imports: [CommonModule, RouterModule, FormsModule],
  templateUrl: './category-list.component.html',
  styleUrl: './category-list.component.css'
})
export class CategoryListComponent implements OnInit {
  private router = inject(Router);
  private categoriesService = inject(CategoriesService);
  private notificationService = inject(NotificationService);
  authService = inject(AuthService);

  categories = this.categoriesService.categories;
  loading = this.categoriesService.loading;
  searchTerm = signal('');

  // Filtered categories based on search
  filteredCategories = computed(() => {
    const term = this.searchTerm().toLowerCase();
    if (!term) return this.categories();

    return this.categories().filter(cat =>
      cat.nombre.toLowerCase().includes(term)
    );
  });

  ngOnInit(): void {
    this.loadCategories();
  }

  loadCategories(): void {
    this.categoriesService.getAllCategories().subscribe({
      error: (error) => {
        this.notificationService.error('Error al cargar categorías');
        console.error('Error loading categories:', error);
      }
    });
  }

  onSearchChange(event: Event): void {
    const value = (event.target as HTMLInputElement).value;
    this.searchTerm.set(value);
  }

  createCategory(): void {
    this.router.navigate(['/categories/new']);
  }

  editCategory(id: number): void {
    this.router.navigate(['/categories', id, 'edit']);
  }

  deleteCategory(category: Category): void {
    if (!this.canDelete()) {
      this.notificationService.error('No tienes permisos para eliminar categorías');
      return;
    }

    if (!confirm(`¿Estás seguro de eliminar la categoría "${category.nombre}"?\n\nNOTA: No se puede eliminar si tiene productos asociados.`)) {
      return;
    }

    this.categoriesService.deleteCategory(category.id_categoria).subscribe({
      next: () => {
        this.notificationService.success('Categoría eliminada exitosamente');
      },
      error: (error) => {
        console.error('Error deleting category:', error);

        // Handle specific error cases
        if (error.status === 409) {
          this.notificationService.error('No se puede eliminar: la categoría tiene productos asociados');
        } else if (error.status === 404) {
          this.notificationService.error('Categoría no encontrada');
        } else if (error.status === 403) {
          this.notificationService.error('No tienes permisos para eliminar esta categoría');
        } else {
          const errorMsg = error.error?.error || 'Error al eliminar categoría';
          this.notificationService.error(errorMsg);
        }
      }
    });
  }

  canCreate(): boolean {
    return this.authService.hasRole(['ADMIN']);
  }

  canEdit(): boolean {
    return this.authService.hasRole(['ADMIN']);
  }

  canDelete(): boolean {
    return this.authService.hasRole(['ADMIN']);
  }
}
