import { Component, OnInit, inject, signal, computed } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormBuilder, FormGroup, ReactiveFormsModule, Validators } from '@angular/forms';
import { Router, ActivatedRoute, RouterModule } from '@angular/router';
import { InventoryService } from '../../services/inventory.service';
import { MovimientosService } from '../../services/movimientos.service';
import { ProductsService } from '../../../products/services/products.service';
import { SucursalesService } from '../../services/sucursales.service';
import { AuthService } from '../../../../core/services/auth.service';
import { NotificationService } from '../../../../core/services/notification.service';

@Component({
  selector: 'app-ajuste-inventario',
  standalone: true,
  imports: [CommonModule, ReactiveFormsModule, RouterModule],
  templateUrl: './ajuste-inventario.component.html',
  styleUrl: './ajuste-inventario.component.css'
})
export class AjusteInventarioComponent implements OnInit {
  private fb = inject(FormBuilder);
  private router = inject(Router);
  private route = inject(ActivatedRoute);
  private inventoryService = inject(InventoryService);
  private movimientosService = inject(MovimientosService);
  private productsService = inject(ProductsService);
  private sucursalesService = inject(SucursalesService);
  private authService = inject(AuthService);
  private notificationService = inject(NotificationService);

  ajusteForm!: FormGroup;
  isSubmitting = signal(false);

  // Pre-selected values from route params
  preselectedProductId = signal<number | null>(null);
  preselectedSucursalId = signal<number | null>(null);

  // Current inventory for selected product/sucursal
  currentInventory = signal<{ cantidad: number; unidad_medida: string } | null>(null);

  // Computed products and sucursales
  products = computed(() => this.productsService.products());
  sucursales = computed(() => this.sucursalesService.getActiveSucursales());

  ngOnInit(): void {
    this.initializeForm();
    this.loadData();
    this.checkRouteParams();
    this.setupFormListeners();
  }

  initializeForm(): void {
    this.ajusteForm = this.fb.group({
      id_producto: [null, [Validators.required]],
      id_sucursal: [null, [Validators.required]],
      cantidad_nueva: [0, [Validators.required, Validators.min(0)]],
      observaciones: ['', [Validators.maxLength(500)]]
    });
  }

  loadData(): void {
    // Load products
    this.productsService.getAllProductsEnriched().subscribe({
      error: (error) => {
        this.notificationService.error('Error al cargar productos');
        console.error('Error loading products:', error);
      }
    });

    // Load sucursales
    this.sucursalesService.getAllSucursales().subscribe({
      error: (error) => {
        this.notificationService.error('Error al cargar sucursales');
        console.error('Error loading sucursales:', error);
      }
    });

    // Load inventory
    this.inventoryService.getAllInventory().subscribe({
      error: (error) => {
        this.notificationService.error('Error al cargar inventario');
        console.error('Error loading inventory:', error);
      }
    });
  }

  checkRouteParams(): void {
    const productId = this.route.snapshot.queryParamMap.get('id_producto');
    const sucursalId = this.route.snapshot.queryParamMap.get('id_sucursal');

    if (productId) {
      const id = parseInt(productId);
      this.preselectedProductId.set(id);
      this.ajusteForm.patchValue({ id_producto: id });
    }

    if (sucursalId) {
      const id = parseInt(sucursalId);
      this.preselectedSucursalId.set(id);
      this.ajusteForm.patchValue({ id_sucursal: id });
    }

    // Update current inventory if both are selected
    if (productId && sucursalId) {
      this.updateCurrentInventory();
    }
  }

  setupFormListeners(): void {
    // Listen to product and sucursal changes to update current inventory
    this.ajusteForm.get('id_producto')?.valueChanges.subscribe(() => {
      this.updateCurrentInventory();
    });

    this.ajusteForm.get('id_sucursal')?.valueChanges.subscribe(() => {
      this.updateCurrentInventory();
    });
  }

  updateCurrentInventory(): void {
    const productId = this.ajusteForm.get('id_producto')?.value;
    const sucursalId = this.ajusteForm.get('id_sucursal')?.value;

    if (!productId || !sucursalId) {
      this.currentInventory.set(null);
      return;
    }

    // Find inventory record
    const inventory = this.inventoryService.inventories().find(
      inv => inv.id_producto === parseInt(productId) && inv.id_sucursal === parseInt(sucursalId)
    );

    // Find product for unit
    const product = this.products().find(p => p.id_producto === parseInt(productId));

    if (inventory && product) {
      this.currentInventory.set({
        cantidad: inventory.cantidad ?? 0,
        unidad_medida: product.unidad_medida
      });
    } else {
      this.currentInventory.set({
        cantidad: 0,
        unidad_medida: product?.unidad_medida || '-'
      });
    }
  }

  onSubmit(): void {
    if (this.ajusteForm.invalid) {
      this.markFormGroupTouched(this.ajusteForm);
      this.notificationService.error('Por favor completa todos los campos requeridos');
      return;
    }

    this.isSubmitting.set(true);
    const formValue = this.ajusteForm.value;

    const id_producto = parseInt(formValue.id_producto);
    const id_sucursal = parseInt(formValue.id_sucursal);
    const cantidad_nueva = parseFloat(formValue.cantidad_nueva);
    const cantidad_actual = this.currentInventory()?.cantidad ?? 0;
    const diferencia = cantidad_nueva - cantidad_actual;

    // Get current user
    const currentUser = this.authService.currentUser();
    if (!currentUser) {
      this.notificationService.error('No se pudo obtener el usuario actual');
      this.isSubmitting.set(false);
      return;
    }

    // Create movimiento AJUSTE
    const movimiento = {
      id_sucursal,
      id_producto,
      id_usuario: currentUser.id_usuario,
      tipo: 'AJUSTE' as const,
      cantidad: diferencia,
      observaciones: formValue.observaciones || `Ajuste de inventario: ${cantidad_actual} → ${cantidad_nueva}`
    };

    this.movimientosService.createMovimiento(movimiento).subscribe({
      next: () => {
        // Update or create inventory record
        const inventoryRecord = this.inventoryService.inventories().find(
          inv => inv.id_producto === id_producto && inv.id_sucursal === id_sucursal
        );

        if (inventoryRecord) {
          // Update existing
          this.inventoryService.updateInventory(inventoryRecord.id_inventario, {
            cantidad: cantidad_nueva
          }).subscribe({
            next: () => {
              this.notificationService.success('Inventario ajustado exitosamente');
              this.router.navigate(['/inventory']);
            },
            error: (error) => {
              this.notificationService.error('Error al actualizar inventario');
              console.error('Error updating inventory:', error);
              this.isSubmitting.set(false);
            }
          });
        } else {
          // Create new
          this.inventoryService.createInventory({
            id_sucursal,
            id_producto,
            cantidad: cantidad_nueva
          }).subscribe({
            next: () => {
              this.notificationService.success('Inventario registrado exitosamente');
              this.router.navigate(['/inventory']);
            },
            error: (error) => {
              this.notificationService.error('Error al crear inventario');
              console.error('Error creating inventory:', error);
              this.isSubmitting.set(false);
            }
          });
        }
      },
      error: (error) => {
        this.notificationService.error('Error al registrar movimiento');
        console.error('Error creating movimiento:', error);
        this.isSubmitting.set(false);
      }
    });
  }

  onCancel(): void {
    this.router.navigate(['/inventory']);
  }

  private markFormGroupTouched(formGroup: FormGroup): void {
    Object.keys(formGroup.controls).forEach(key => {
      const control = formGroup.get(key);
      control?.markAsTouched();
    });
  }

  hasError(fieldName: string, errorType: string): boolean {
    const field = this.ajusteForm.get(fieldName);
    return !!(field && field.hasError(errorType) && field.touched);
  }

  formatNumber(value: number): string {
    return new Intl.NumberFormat('es-CL', {
      minimumFractionDigits: 0,
      maximumFractionDigits: 3
    }).format(value);
  }
}
