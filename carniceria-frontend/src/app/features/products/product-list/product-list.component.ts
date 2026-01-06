import { Component, computed, inject, OnInit, signal } from '@angular/core';
import { CommonModule } from '@angular/common';
import { Router, RouterModule } from '@angular/router';
import { FormsModule } from '@angular/forms';
import { ProductsService } from '../services/products.service';
import { CategoriesService } from '../services/categories.service';
import { AuthService } from '../../../core/services/auth.service';
import { NotificationService } from '../../../core/services/notification.service';
import { ProductWithCategory } from '../models/product.model';

@Component({
  selector: 'app-product-list',
  standalone: true,
  imports: [CommonModule, RouterModule, FormsModule],
  templateUrl: './product-list.component.html',
  styleUrl: './product-list.component.css'
})
export class ProductListComponent implements OnInit {
  productsService = inject(ProductsService);
  categoriesService = inject(CategoriesService);
  authService = inject(AuthService);
  private notificationService = inject(NotificationService);
  private router = inject(Router);

  searchTerm = signal('');
  selectedCategoryId = signal<number | null>(null);
  showInactiveProducts = signal(false);

  // Computed filtered products
  filteredProducts = computed(() => {
    let products = this.productsService.products();
    const term = this.searchTerm().toLowerCase();
    const categoryId = this.selectedCategoryId();
    const showInactive = this.showInactiveProducts();

    // Filter by active status (treat undefined/null as active)
    if (!showInactive) {
      products = products.filter(p => p.activo !== false);
    }

    // Filter by search term
    if (term) {
      products = products.filter(p =>
        p.nombre.toLowerCase().includes(term) ||
        p.codigo.toLowerCase().includes(term) ||
        p.categoria.nombre.toLowerCase().includes(term)
      );
    }

    // Filter by category
    if (categoryId) {
      products = products.filter(p => p.categoria.id_categoria === categoryId);
    }

    return products;
  });

  // Computed categories
  categories = computed(() =>
    this.categoriesService.categories()
  );

  // Computed active categories
  activeCategories = computed(() =>
    this.categoriesService.getActiveCategories()
  );

  ngOnInit(): void {
    // Load products and categories on component init
    this.loadData();
  }

  loadData(): void {
    this.productsService.getAllProductsEnriched().subscribe({
      error: (error) => {
        this.notificationService.error('Error al cargar productos');
        console.error('Error loading products:', error);
      }
    });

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

  onCategoryChange(event: Event): void {
    const value = (event.target as HTMLSelectElement).value;
    this.selectedCategoryId.set(value ? parseInt(value) : null);
  }

  toggleInactiveProducts(): void {
    this.showInactiveProducts.update(value => !value);
  }

  clearFilters(): void {
    this.searchTerm.set('');
    this.selectedCategoryId.set(null);
    this.showInactiveProducts.set(false);
  }

  viewProduct(productId: number): void {
    this.router.navigate(['/products', productId]);
  }

  editProduct(productId: number): void {
    this.router.navigate(['/products', productId, 'edit']);
  }

  deleteProduct(product: ProductWithCategory): void {
    if (!this.canDeleteProducts()) {
      this.notificationService.error('No tienes permisos para eliminar productos');
      return;
    }

    if (!confirm(`¿Estás seguro de eliminar el producto "${product.nombre}"?\n\nNOTA: El producto se marcará como inactivo (soft delete).`)) {
      return;
    }

    this.productsService.deleteProduct(product.id_producto).subscribe({
      next: () => {
        this.notificationService.success('Producto eliminado exitosamente');
      },
      error: (error) => {
        console.error('Error deleting product:', error);

        // Handle specific error cases
        if (error.status === 409) {
          this.notificationService.error('No se puede eliminar: el producto tiene registros asociados');
        } else if (error.status === 404) {
          this.notificationService.error('Producto no encontrado');
        } else if (error.status === 403) {
          this.notificationService.error('No tienes permisos para eliminar este producto');
        } else {
          const errorMsg = error.error?.error || 'Error al eliminar producto';
          this.notificationService.error(errorMsg);
        }
      }
    });
  }

  canEditProducts(): boolean {
    return this.authService.hasRole(['ADMIN', 'VENDEDOR']);
  }

  canDeleteProducts(): boolean {
    return this.authService.hasRole(['ADMIN']);
  }

  formatCurrency(value: number): string {
    return new Intl.NumberFormat('es-CL', {
      style: 'currency',
      currency: 'CLP'
    }).format(value);
  }
}
