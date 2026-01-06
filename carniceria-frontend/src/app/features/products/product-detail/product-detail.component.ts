import { Component, OnInit, inject, signal } from '@angular/core';
import { CommonModule } from '@angular/common';
import { Router, ActivatedRoute, RouterModule } from '@angular/router';
import { ProductsService } from '../services/products.service';
import { NotificationService } from '../../../core/services/notification.service';
import { AuthService } from '../../../core/services/auth.service';
import { Product, ProductStock } from '../models/product.model';

@Component({
  selector: 'app-product-detail',
  standalone: true,
  imports: [CommonModule, RouterModule],
  templateUrl: './product-detail.component.html',
  styleUrls: ['./product-detail.component.css']
})
export class ProductDetailComponent implements OnInit {
  private router = inject(Router);
  private route = inject(ActivatedRoute);
  private productsService = inject(ProductsService);
  private notificationService = inject(NotificationService);
  authService = inject(AuthService);

  product = signal<Product | null>(null);
  productStock = signal<ProductStock | null>(null);
  loading = signal(true);
  loadingStock = signal(true);

  ngOnInit(): void {
    const id = this.route.snapshot.paramMap.get('id');
    if (id) {
      this.loadProduct(parseInt(id));
      this.loadProductStock(parseInt(id));
    } else {
      this.router.navigate(['/products']);
    }
  }

  loadProduct(id: number): void {
    this.loading.set(true);
    this.productsService.getProduct(id).subscribe({
      next: (product) => {
        this.product.set(product);
        this.loading.set(false);
      },
      error: (error) => {
        this.notificationService.error('Error al cargar producto');
        console.error('Error loading product:', error);
        this.loading.set(false);
        this.router.navigate(['/products']);
      }
    });
  }

  loadProductStock(id: number): void {
    this.loadingStock.set(true);
    this.productsService.getProductStock(id).subscribe({
      next: (stock) => {
        this.productStock.set(stock);
        this.loadingStock.set(false);
      },
      error: (error) => {
        console.error('Error loading product stock:', error);
        this.loadingStock.set(false);
      }
    });
  }

  editProduct(): void {
    if (this.product()) {
      this.router.navigate(['/products', this.product()!.id_producto, 'edit']);
    }
  }

  deleteProduct(): void {
    if (!this.product()) return;

    if (!confirm(`¿Estás seguro de eliminar el producto "${this.product()!.nombre}"?`)) {
      return;
    }

    this.productsService.deleteProduct(this.product()!.id_producto).subscribe({
      next: () => {
        this.notificationService.success('Producto eliminado exitosamente');
        this.router.navigate(['/products']);
      },
      error: (error) => {
        this.notificationService.error('Error al eliminar producto');
        console.error('Error deleting product:', error);
      }
    });
  }

  goBack(): void {
    this.router.navigate(['/products']);
  }

  canEdit(): boolean {
    return this.authService.hasRole(['ADMIN', 'VENDEDOR']);
  }

  canDelete(): boolean {
    return this.authService.hasRole(['ADMIN']);
  }

  formatCurrency(value: number): string {
    return new Intl.NumberFormat('es-CL', {
      style: 'currency',
      currency: 'CLP'
    }).format(value);
  }

  calculateMargin(): string {
    const prod = this.product();
    if (!prod || prod.precio_costo === 0) return '0%';

    const margin = ((prod.precio_venta - prod.precio_costo) / prod.precio_costo) * 100;
    return margin.toFixed(2) + '%';
  }
}
