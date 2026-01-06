import { Component, inject, signal, computed, OnInit } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { ProductsService } from '../products/services/products.service';
import { SalesService } from '../sales/services/sales.service';
import { AuthService } from '../../core/services/auth.service';
import { InventoryService } from '../inventory/services/inventory.service';
import {
  Product,
  CompleteSaleRequest,
  SaleDetailItem,
  PaymentItem,
  DualUnitHelper
} from '../../core/models/dual-unit.model';

interface CartItem {
  product: Product;
  cantidad: number;
  unidad_vendida: string; // La unidad en la que se está vendiendo (KG, PIEZAS, etc)
  precio_unitario: number;
  subtotal: number;
}

@Component({
  selector: 'app-pos',
  standalone: true,
  imports: [CommonModule, FormsModule],
  templateUrl: './pos.component.html',
  styleUrl: './pos.component.css'
})
export class PosComponent implements OnInit {
  private productsService = inject(ProductsService);
  private salesService = inject(SalesService);
  private authService = inject(AuthService);
  private inventoryService = inject(InventoryService);

  // Signals
  products = this.productsService.products;
  loading = this.productsService.loading;
  currentUser = this.authService.currentUser;

  cart = signal<CartItem[]>([]);
  searchTerm = signal('');
  selectedCategory = signal<number | null>(null);
  descuento = signal(0);
  tipoVenta = signal<'CONTADO' | 'CREDITO'>('CONTADO');
  idCliente = signal<number | null>(null);
  processing = signal(false);

  // Computed
  filteredProducts = computed(() => {
    let products = this.products();

    // Filter by search term
    const term = this.searchTerm().toLowerCase();
    if (term) {
      products = products.filter(p =>
        p.nombre.toLowerCase().includes(term) ||
        p.codigo.toLowerCase().includes(term)
      );
    }

    // Filter by category
    const categoryId = this.selectedCategory();
    if (categoryId) {
      products = products.filter(p => p.categoria.id_categoria === categoryId);
    }

    // Only active products
    return products.filter(p => p.activo);
  });

  categories = computed(() => {
    const products = this.products();
    const categoriesMap = new Map();
    products.forEach(p => {
      if (!categoriesMap.has(p.categoria.id_categoria)) {
        categoriesMap.set(p.categoria.id_categoria, p.categoria);
      }
    });
    return Array.from(categoriesMap.values());
  });

  subtotal = computed(() => {
    return this.cart().reduce((sum, item) => sum + item.subtotal, 0);
  });

  totalDescuento = computed(() => {
    return this.descuento();
  });

  total = computed(() => {
    return Math.max(0, this.subtotal() - this.totalDescuento());
  });

  cartItemCount = computed(() => {
    return this.cart().length;
  });

  // Helper para dual unit
  DualUnitHelper = DualUnitHelper;

  ngOnInit(): void {
    // Load products
    this.productsService.getAllProductsEnriched().subscribe();

    // Load inventory
    this.inventoryService.getAllInventory().subscribe();
  }

  /**
   * Add product to cart
   */
  addToCart(product: Product): void {
    const existingItemIndex = this.cart().findIndex(
      item => item.product.id_producto === product.id_producto
    );

    if (existingItemIndex >= 0) {
      // Product already in cart - increment quantity
      const updatedCart = [...this.cart()];
      const item = updatedCart[existingItemIndex];
      item.cantidad += this.getDefaultQuantity(item.unidad_vendida);
      item.subtotal = item.cantidad * item.precio_unitario;
      this.cart.set(updatedCart);
    } else {
      // New product - add to cart
      const unidad_vendida = product.unidad_medida || 'UNIDAD';
      const cantidad = this.getDefaultQuantity(unidad_vendida);

      const cartItem: CartItem = {
        product,
        cantidad,
        unidad_vendida,
        precio_unitario: product.precio_venta,
        subtotal: cantidad * product.precio_venta
      };

      this.cart.set([...this.cart(), cartItem]);
    }
  }

  /**
   * Remove item from cart
   */
  removeFromCart(index: number): void {
    const updatedCart = this.cart().filter((_, i) => i !== index);
    this.cart.set(updatedCart);
  }

  /**
   * Update item quantity
   */
  updateQuantity(index: number, newQuantity: number): void {
    const updatedCart = [...this.cart()];
    const item = updatedCart[index];

    // Validate quantity
    if (newQuantity <= 0) {
      this.removeFromCart(index);
      return;
    }

    if (!DualUnitHelper.validarCantidad(newQuantity, item.unidad_vendida)) {
      alert('Cantidad inválida para esta unidad de medida');
      return;
    }

    item.cantidad = newQuantity;
    item.subtotal = item.cantidad * item.precio_unitario;
    this.cart.set(updatedCart);
  }

  /**
   * Change selling unit for a cart item (switch between KG and PIEZAS for dual unit products)
   */
  changeSellingUnit(index: number, newUnit: string): void {
    const updatedCart = [...this.cart()];
    const item = updatedCart[index];

    // Convert quantity to new unit if product has dual unit
    if (DualUnitHelper.hasDualUnit(item.product)) {
      const isPrimaryToSecondary = (newUnit !== item.product.unidad_medida);

      if (isPrimaryToSecondary) {
        // Converting from primary to secondary
        const newQuantity = DualUnitHelper.calcularSecundaria(item.product, item.cantidad);
        item.cantidad = newQuantity || 1;
      } else {
        // Converting from secondary to primary
        const newQuantity = DualUnitHelper.calcularPrincipal(item.product, item.cantidad);
        item.cantidad = newQuantity || 0.1;
      }
    }

    item.unidad_vendida = newUnit;
    item.subtotal = item.cantidad * item.precio_unitario;
    this.cart.set(updatedCart);
  }

  /**
   * Get conversion display text
   */
  getConversionText(item: CartItem): string | null {
    if (!DualUnitHelper.hasDualUnit(item.product)) {
      return null;
    }

    const isPrimary = item.unidad_vendida === item.product.unidad_medida;

    if (isPrimary) {
      // Selling by primary unit - show secondary equivalent
      const secundaria = DualUnitHelper.calcularSecundaria(item.product, item.cantidad);
      if (secundaria) {
        return `≈ ${DualUnitHelper.formatearCantidad(secundaria, item.product.unidad_medida_secundaria)}`;
      }
    } else {
      // Selling by secondary unit - show primary equivalent
      const principal = DualUnitHelper.calcularPrincipal(item.product, item.cantidad);
      if (principal) {
        return `≈ ${DualUnitHelper.formatearCantidad(principal, item.product.unidad_medida)}`;
      }
    }

    return null;
  }

  /**
   * Get input step for quantity input
   */
  getInputStep(unidad: string): number {
    return DualUnitHelper.getInputStep(unidad);
  }

  /**
   * Get default quantity when adding product to cart
   */
  getDefaultQuantity(unidad: string): number {
    return unidad === 'PIEZAS' || unidad === 'UNIDAD' || unidad === 'UN' ? 1 : 0.1;
  }

  /**
   * Clear entire cart
   */
  clearCart(): void {
    if (confirm('¿Está seguro de que desea vaciar el carrito?')) {
      this.cart.set([]);
      this.descuento.set(0);
    }
  }

  /**
   * Process sale
   */
  processSale(): void {
    const user = this.currentUser();

    if (!user) {
      alert('No hay usuario autenticado');
      return;
    }

    if (this.cart().length === 0) {
      alert('El carrito está vacío');
      return;
    }

    if (this.total() <= 0) {
      alert('El total de la venta debe ser mayor a 0');
      return;
    }

    // Build sale details
    const detalles: SaleDetailItem[] = this.cart().map(item => ({
      id_producto: item.product.id_producto,
      cantidad: item.cantidad,
      precio_unitario: item.precio_unitario,
      unidad_vendida: item.unidad_vendida
    }));

    // Build payment (for CONTADO sales, full amount in efectivo)
    const pagos: PaymentItem[] = this.tipoVenta() === 'CONTADO'
      ? [{ id_medio_pago: 1, monto: this.total() }] // Assuming id_medio_pago 1 is Efectivo
      : [];

    // Generate unique numero_boleta (timestamp-based)
    const numeroBoleta = Date.now();

    const saleRequest: CompleteSaleRequest = {
      id_sucursal: user.id_sucursal,
      id_cliente: this.idCliente(),
      id_usuario: user.id_usuario,
      numero_boleta: numeroBoleta,
      tipo_venta: this.tipoVenta(),
      descuento: this.descuento(),
      detalles,
      pagos
    };

    this.processing.set(true);

    this.salesService.completeSale(saleRequest).subscribe({
      next: (response) => {
        this.processing.set(false);
        alert(`Venta procesada exitosamente!\nBoleta N°: ${response.numero_boleta}\nTotal: $${response.total.toFixed(2)}`);

        // Clear cart and reset form
        this.cart.set([]);
        this.descuento.set(0);
        this.idCliente.set(null);
        this.tipoVenta.set('CONTADO');

        // Reload inventory to reflect updated stock
        this.inventoryService.getAllInventory().subscribe();
      },
      error: (error) => {
        this.processing.set(false);
        console.error('Error processing sale:', error);
        alert(`Error al procesar la venta: ${error.error?.error || 'Error desconocido'}`);
      }
    });
  }

  /**
   * Filter products by category
   */
  filterByCategory(categoryId: number | null): void {
    this.selectedCategory.set(categoryId);
  }
}
