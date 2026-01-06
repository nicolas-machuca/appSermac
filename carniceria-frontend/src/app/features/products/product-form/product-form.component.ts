import { Component, OnInit, inject, signal } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormBuilder, FormGroup, ReactiveFormsModule, Validators } from '@angular/forms';
import { Router, ActivatedRoute, RouterModule } from '@angular/router';
import { ProductsService } from '../services/products.service';
import { CategoriesService } from '../services/categories.service';
import { NotificationService } from '../../../core/services/notification.service';
import { Product } from '../models/product.model';

@Component({
  selector: 'app-product-form',
  standalone: true,
  imports: [CommonModule, ReactiveFormsModule, RouterModule],
  templateUrl: './product-form.component.html',
  styleUrls: ['./product-form.component.css']
})
export class ProductFormComponent implements OnInit {
  private fb = inject(FormBuilder);
  private router = inject(Router);
  private route = inject(ActivatedRoute);
  private productsService = inject(ProductsService);
  categoriesService = inject(CategoriesService);
  private notificationService = inject(NotificationService);

  productForm!: FormGroup;
  isEditMode = signal(false);
  productId = signal<number | null>(null);
  isSubmitting = signal(false);
  pageTitle = signal('Crear Producto');

  // Available units of measurement
  unidades = [
    { value: 'kg', label: 'Kilogramo (kg)' },
    { value: 'g', label: 'Gramo (g)' },
    { value: 'un', label: 'Unidad (un)' },
    { value: 'lt', label: 'Litro (lt)' },
    { value: 'ml', label: 'Mililitro (ml)' },
    { value: 'caja', label: 'Caja' },
    { value: 'pack', label: 'Pack' }
  ];

  ngOnInit(): void {
    this.initializeForm();
    this.loadCategories();
    this.checkRouteParams();
  }

  initializeForm(): void {
    this.productForm = this.fb.group({
      codigo: ['', [Validators.required, Validators.maxLength(50)]],
      nombre: ['', [Validators.required, Validators.maxLength(200)]],
      id_categoria: [null, [Validators.required]],
      precio_venta: [0, [Validators.required, Validators.min(0)]],
      precio_costo: [0, [Validators.required, Validators.min(0)]],
      unidad_medida: ['kg', [Validators.required]],
      stock_minimo: [0, [Validators.required, Validators.min(0)]],
      activo: [true]
    });
  }

  loadCategories(): void {
    this.categoriesService.getAllCategories().subscribe({
      error: (error) => {
        this.notificationService.error('Error al cargar categorías');
        console.error('Error loading categories:', error);
      }
    });
  }

  checkRouteParams(): void {
    const id = this.route.snapshot.paramMap.get('id');
    if (id) {
      this.isEditMode.set(true);
      this.productId.set(parseInt(id));
      this.pageTitle.set('Editar Producto');
      this.loadProduct(parseInt(id));
    }
  }

  loadProduct(id: number): void {
    this.productsService.getProduct(id).subscribe({
      next: (product: Product) => {
        this.productForm.patchValue({
          codigo: product.codigo,
          nombre: product.nombre,
          id_categoria: product.id_categoria,
          precio_venta: product.precio_venta,
          precio_costo: product.precio_costo,
          unidad_medida: product.unidad_medida,
          stock_minimo: product.stock_minimo,
          activo: product.activo
        });
      },
      error: (error) => {
        this.notificationService.error('Error al cargar producto');
        console.error('Error loading product:', error);
        this.router.navigate(['/products']);
      }
    });
  }

  onSubmit(): void {
    if (this.productForm.invalid) {
      this.markFormGroupTouched(this.productForm);
      this.notificationService.error('Por favor completa todos los campos requeridos');
      return;
    }

    this.isSubmitting.set(true);
    const formValue = this.productForm.value;

    // Ensure numeric values are properly converted
    const id_categoria = parseInt(formValue.id_categoria, 10);
    const precio_venta = parseFloat(formValue.precio_venta);
    const precio_costo = parseFloat(formValue.precio_costo);
    const stock_minimo = parseInt(formValue.stock_minimo, 10);

    if (this.isEditMode()) {
      // Update existing product
      const updateRequest = {
        codigo: formValue.codigo.trim(),
        nombre: formValue.nombre.trim(),
        id_categoria,
        precio_venta,
        precio_costo,
        unidad_medida: formValue.unidad_medida,
        stock_minimo,
        activo: formValue.activo
      };

      this.productsService.updateProduct(this.productId()!, updateRequest).subscribe({
        next: () => {
          this.notificationService.success('Producto actualizado exitosamente');
          this.router.navigate(['/products']);
        },
        error: (error) => {
          this.notificationService.error('Error al actualizar producto');
          console.error('Error updating product:', error);
          this.isSubmitting.set(false);
        }
      });
    } else {
      // Create new product
      const createRequest = {
        codigo: formValue.codigo.trim(),
        nombre: formValue.nombre.trim(),
        id_categoria,
        precio_venta,
        precio_costo,
        unidad_medida: formValue.unidad_medida,
        stock_minimo
      };

      this.productsService.createProduct(createRequest).subscribe({
        next: () => {
          this.notificationService.success('Producto creado exitosamente');
          this.router.navigate(['/products']);
        },
        error: (error) => {
          this.notificationService.error('Error al crear producto');
          console.error('Error creating product:', error);
          this.isSubmitting.set(false);
        }
      });
    }
  }

  onCancel(): void {
    this.router.navigate(['/products']);
  }

  private markFormGroupTouched(formGroup: FormGroup): void {
    Object.keys(formGroup.controls).forEach(key => {
      const control = formGroup.get(key);
      control?.markAsTouched();
    });
  }

  // Helper method to check if a field has an error
  hasError(fieldName: string, errorType: string): boolean {
    const field = this.productForm.get(fieldName);
    return !!(field && field.hasError(errorType) && field.touched);
  }

  // Helper method to get all categories
  getCategories() {
    return this.categoriesService.categories();
  }

  // Helper method to get active categories
  getActiveCategories() {
    return this.categoriesService.getActiveCategories();
  }
}
