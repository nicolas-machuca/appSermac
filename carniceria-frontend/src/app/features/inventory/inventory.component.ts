import { Component, OnInit, inject, signal, computed } from '@angular/core';
import { CommonModule } from '@angular/common';
import { Router, RouterModule } from '@angular/router';
import { FormsModule } from '@angular/forms';
import { InventoryService } from './services/inventory.service';
import { ProductsService } from '../products/services/products.service';
import { AuthService } from '../../core/services/auth.service';
import { NotificationService } from '../../core/services/notification.service';
import { Inventory } from './models/inventory.model';

interface InventoryEnriched {
  id_inventario: number;
  sucursal_nombre: string;
  producto_codigo: string;
  producto_nombre: string;
  unidad_medida: string;
  cantidad: number;
  stock_minimo: number;
  bajo_stock: boolean;
  id_sucursal: number;
  id_producto: number;
  fecha_actualizacion?: string;
}

@Component({
  selector: 'app-inventory',
  standalone: true,
  imports: [CommonModule, RouterModule, FormsModule],
  templateUrl: './inventory.component.html',
  styleUrl: './inventory.component.css'
})
export class InventoryComponent implements OnInit {
  private inventoryService = inject(InventoryService);
  private productsService = inject(ProductsService);
  authService = inject(AuthService);
  private notificationService = inject(NotificationService);
  private router = inject(Router);

  inventories = this.inventoryService.inventories;
  products = this.productsService.products;
  loading = this.inventoryService.loading;

  searchTerm = signal('');
  selectedSucursalId = signal<number | null>(null);
  showOnlyLowStock = signal(false);

  // Computed enriched inventories
  enrichedInventories = computed(() => {
    const inventories = this.inventories();
    const products = this.products();

    if (!inventories || inventories.length === 0) {
      return [];
    }

    if (!products || products.length === 0) {
      return [];
    }

    return inventories.map(inv => {
      const product = products.find(p => p.id_producto === inv.id_producto);

      return {
        id_inventario: inv.id_inventario,
        sucursal_nombre: `Sucursal ${inv.id_sucursal}`, // TODO: Get from sucursales service
        producto_codigo: product?.codigo || '-',
        producto_nombre: product?.nombre || 'Producto Desconocido',
        unidad_medida: product?.unidad_medida || '-',
        cantidad: inv.cantidad ?? 0,
        stock_minimo: product?.stock_minimo || 0,
        bajo_stock: (inv.cantidad ?? 0) < (product?.stock_minimo || 0),
        id_sucursal: inv.id_sucursal,
        id_producto: inv.id_producto,
        fecha_actualizacion: inv.fecha_actualizacion
      } as InventoryEnriched;
    });
  });

  // Filtered inventories
  filteredInventories = computed(() => {
    let items = this.enrichedInventories();
    const term = this.searchTerm().toLowerCase();
    const sucursalId = this.selectedSucursalId();
    const onlyLowStock = this.showOnlyLowStock();

    // Filter by search term
    if (term) {
      items = items.filter(item =>
        item.producto_nombre.toLowerCase().includes(term) ||
        item.producto_codigo.toLowerCase().includes(term)
      );
    }

    // Filter by sucursal
    if (sucursalId) {
      items = items.filter(item => item.id_sucursal === sucursalId);
    }

    // Filter by low stock
    if (onlyLowStock) {
      items = items.filter(item => item.bajo_stock);
    }

    return items;
  });

  // Get unique sucursales from inventory
  sucursales = computed(() => {
    const inventories = this.inventories();
    if (!inventories || inventories.length === 0) {
      return [];
    }
    const ids = [...new Set(inventories.map(inv => inv.id_sucursal))];
    return ids.map(id => ({ id_sucursal: id, nombre: `Sucursal ${id}` }));
  });

  ngOnInit(): void {
    this.loadData();
  }

  loadData(): void {
    // Load inventory
    this.inventoryService.getAllInventory().subscribe({
      error: (error) => {
        this.notificationService.error('Error al cargar inventario');
        console.error('Error loading inventory:', error);
      }
    });

    // Load products for enrichment
    this.productsService.getAllProductsEnriched().subscribe({
      error: (error) => {
        this.notificationService.error('Error al cargar productos');
        console.error('Error loading products:', error);
      }
    });
  }

  onSearchChange(event: Event): void {
    const value = (event.target as HTMLInputElement).value;
    this.searchTerm.set(value);
  }

  onSucursalChange(event: Event): void {
    const value = (event.target as HTMLSelectElement).value;
    this.selectedSucursalId.set(value ? parseInt(value) : null);
  }

  toggleLowStock(): void {
    this.showOnlyLowStock.update(value => !value);
  }

  clearFilters(): void {
    this.searchTerm.set('');
    this.selectedSucursalId.set(null);
    this.showOnlyLowStock.set(false);
  }

  adjustInventory(item: InventoryEnriched): void {
    this.router.navigate(['/inventory/ajustar'], {
      queryParams: {
        id_producto: item.id_producto,
        id_sucursal: item.id_sucursal
      }
    });
  }

  viewMovimientos(item: InventoryEnriched): void {
    this.router.navigate(['/inventory/movimientos'], {
      queryParams: {
        id_producto: item.id_producto,
        id_sucursal: item.id_sucursal
      }
    });
  }

  navigateToAjustar(): void {
    this.router.navigate(['/inventory/ajustar']);
  }

  deleteInventory(item: InventoryEnriched): void {
    if (!this.canManageInventory()) {
      this.notificationService.error('No tienes permisos para eliminar inventario');
      return;
    }

    if (!confirm(`¿Estás seguro de eliminar el registro de inventario de "${item.producto_nombre}"?`)) {
      return;
    }

    this.inventoryService.deleteInventory(item.id_inventario).subscribe({
      next: () => {
        this.notificationService.success('Registro eliminado exitosamente');
      },
      error: (error) => {
        console.error('Error deleting inventory:', error);
        const errorMsg = error.error?.error || 'Error al eliminar registro';
        this.notificationService.error(errorMsg);
      }
    });
  }

  canManageInventory(): boolean {
    return this.authService.hasRole(['ADMIN', 'VENDEDOR']);
  }

  canDeleteInventory(): boolean {
    return this.authService.hasRole(['ADMIN']);
  }

  formatNumber(value: number): string {
    return new Intl.NumberFormat('es-CL', {
      minimumFractionDigits: 0,
      maximumFractionDigits: 3
    }).format(value);
  }
}
