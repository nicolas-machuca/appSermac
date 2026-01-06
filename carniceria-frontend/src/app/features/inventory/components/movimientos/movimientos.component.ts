import { Component, OnInit, inject, signal, computed } from '@angular/core';
import { CommonModule } from '@angular/common';
import { RouterModule } from '@angular/router';
import { FormsModule } from '@angular/forms';
import { MovimientosService } from '../../services/movimientos.service';
import { ProductsService } from '../../../products/services/products.service';
import { SucursalesService } from '../../services/sucursales.service';
import { NotificationService } from '../../../../core/services/notification.service';
import { MovimientoInventario } from '../../models/inventory.model';

interface MovimientoEnriched {
  id_movimiento: number;
  sucursal_nombre: string;
  producto_codigo: string;
  producto_nombre: string;
  unidad_medida: string;
  usuario_nombre: string;
  tipo: 'ENTRADA' | 'SALIDA' | 'AJUSTE' | 'TRASPASO';
  cantidad: number;
  observaciones: string | null;
  fecha_movimiento: string;
  id_sucursal: number;
  id_producto: number;
}

@Component({
  selector: 'app-movimientos',
  standalone: true,
  imports: [CommonModule, RouterModule, FormsModule],
  templateUrl: './movimientos.component.html',
  styleUrl: './movimientos.component.css'
})
export class MovimientosComponent implements OnInit {
  private movimientosService = inject(MovimientosService);
  private productsService = inject(ProductsService);
  private sucursalesService = inject(SucursalesService);
  private notificationService = inject(NotificationService);

  movimientos = this.movimientosService.movimientos;
  products = this.productsService.products;
  loading = this.movimientosService.loading;

  searchTerm = signal('');
  selectedTipo = signal<string | null>(null);
  selectedSucursalId = signal<number | null>(null);
  selectedProductId = signal<number | null>(null);

  // Available movement types
  tiposMovimiento = [
    { value: 'ENTRADA', label: 'Entrada', color: 'green' },
    { value: 'SALIDA', label: 'Salida', color: 'red' },
    { value: 'AJUSTE', label: 'Ajuste', color: 'yellow' },
    { value: 'TRASPASO', label: 'Traspaso', color: 'blue' }
  ];

  // Computed enriched movimientos
  enrichedMovimientos = computed(() => {
    const movimientos = this.movimientos();
    const products = this.products();

    return movimientos.map(mov => {
      const product = products.find(p => p.id_producto === mov.id_producto);

      return {
        id_movimiento: mov.id_movimiento,
        sucursal_nombre: this.sucursalesService.getSucursalName(mov.id_sucursal),
        producto_codigo: product?.codigo || '-',
        producto_nombre: product?.nombre || 'Producto Desconocido',
        unidad_medida: product?.unidad_medida || '-',
        usuario_nombre: `Usuario ${mov.id_usuario}`, // TODO: Get from usuarios service
        tipo: mov.tipo,
        cantidad: mov.cantidad,
        observaciones: mov.observaciones,
        fecha_movimiento: mov.fecha_movimiento || '',
        id_sucursal: mov.id_sucursal,
        id_producto: mov.id_producto
      } as MovimientoEnriched;
    });
  });

  // Filtered movimientos
  filteredMovimientos = computed(() => {
    let items = this.enrichedMovimientos();
    const term = this.searchTerm().toLowerCase();
    const tipo = this.selectedTipo();
    const sucursalId = this.selectedSucursalId();
    const productId = this.selectedProductId();

    // Filter by search term
    if (term) {
      items = items.filter(item =>
        item.producto_nombre.toLowerCase().includes(term) ||
        item.producto_codigo.toLowerCase().includes(term) ||
        (item.observaciones && item.observaciones.toLowerCase().includes(term))
      );
    }

    // Filter by tipo
    if (tipo) {
      items = items.filter(item => item.tipo === tipo);
    }

    // Filter by sucursal
    if (sucursalId) {
      items = items.filter(item => item.id_sucursal === sucursalId);
    }

    // Filter by product
    if (productId) {
      items = items.filter(item => item.id_producto === productId);
    }

    return items;
  });

  // Get unique sucursales from movimientos
  sucursales = computed(() => {
    const ids = [...new Set(this.movimientos().map(mov => mov.id_sucursal))];
    return ids.map(id => ({
      id_sucursal: id,
      nombre: this.sucursalesService.getSucursalName(id)
    }));
  });

  ngOnInit(): void {
    this.loadData();
  }

  loadData(): void {
    // Load movimientos
    this.movimientosService.getAllMovimientos().subscribe({
      error: (error) => {
        this.notificationService.error('Error al cargar movimientos');
        console.error('Error loading movimientos:', error);
      }
    });

    // Load products for enrichment
    this.productsService.getAllProductsEnriched().subscribe({
      error: (error) => {
        this.notificationService.error('Error al cargar productos');
        console.error('Error loading products:', error);
      }
    });

    // Load sucursales for enrichment
    this.sucursalesService.getAllSucursales().subscribe({
      error: (error) => {
        this.notificationService.error('Error al cargar sucursales');
        console.error('Error loading sucursales:', error);
      }
    });
  }

  onSearchChange(event: Event): void {
    const value = (event.target as HTMLInputElement).value;
    this.searchTerm.set(value);
  }

  onTipoChange(event: Event): void {
    const value = (event.target as HTMLSelectElement).value;
    this.selectedTipo.set(value || null);
  }

  onSucursalChange(event: Event): void {
    const value = (event.target as HTMLSelectElement).value;
    this.selectedSucursalId.set(value ? parseInt(value) : null);
  }

  onProductChange(event: Event): void {
    const value = (event.target as HTMLSelectElement).value;
    this.selectedProductId.set(value ? parseInt(value) : null);
  }

  clearFilters(): void {
    this.searchTerm.set('');
    this.selectedTipo.set(null);
    this.selectedSucursalId.set(null);
    this.selectedProductId.set(null);
  }

  getTipoColor(tipo: string): string {
    const tipoConfig = this.tiposMovimiento.find(t => t.value === tipo);
    return tipoConfig?.color || 'gray';
  }

  getTipoLabel(tipo: string): string {
    const tipoConfig = this.tiposMovimiento.find(t => t.value === tipo);
    return tipoConfig?.label || tipo;
  }

  formatNumber(value: number): string {
    return new Intl.NumberFormat('es-CL', {
      minimumFractionDigits: 0,
      maximumFractionDigits: 3
    }).format(value);
  }
}
