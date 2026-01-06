import { Component, OnInit, inject, signal } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormBuilder, FormGroup, ReactiveFormsModule, Validators } from '@angular/forms';
import { Router, ActivatedRoute, RouterModule } from '@angular/router';
import { CategoriesService } from '../services/categories.service';
import { NotificationService } from '../../../core/services/notification.service';
import { CreateCategoryRequest, UpdateCategoryRequest } from '../models/category.model';

@Component({
  selector: 'app-category-form',
  standalone: true,
  imports: [CommonModule, ReactiveFormsModule, RouterModule],
  templateUrl: './category-form.component.html',
  styleUrl: './category-form.component.css'
})
export class CategoryFormComponent implements OnInit {
  private fb = inject(FormBuilder);
  private router = inject(Router);
  private route = inject(ActivatedRoute);
  private categoriesService = inject(CategoriesService);
  private notificationService = inject(NotificationService);

  categoryForm!: FormGroup;
  isEditMode = signal(false);
  categoryId = signal<number | null>(null);
  isSubmitting = signal(false);
  pageTitle = signal('Crear Categoría');

  ngOnInit(): void {
    this.initializeForm();
    this.checkEditMode();
  }

  initializeForm(): void {
    this.categoryForm = this.fb.group({
      nombre: ['', [Validators.required, Validators.maxLength(100)]],
      dias_vida_util: [7, [Validators.required, Validators.min(1), Validators.max(365)]]
    });
  }

  checkEditMode(): void {
    const id = this.route.snapshot.paramMap.get('id');
    if (id) {
      this.isEditMode.set(true);
      this.categoryId.set(parseInt(id));
      this.pageTitle.set('Editar Categoría');
      this.loadCategory(parseInt(id));
    }
  }

  loadCategory(id: number): void {
    this.categoriesService.getCategory(id).subscribe({
      next: (category) => {
        this.categoryForm.patchValue({
          nombre: category.nombre,
          dias_vida_util: category.dias_vida_util
        });
      },
      error: (error) => {
        this.notificationService.error('Error al cargar categoría');
        console.error('Error loading category:', error);
        this.router.navigate(['/categories']);
      }
    });
  }

  onSubmit(): void {
    if (this.categoryForm.invalid) {
      this.markFormGroupTouched(this.categoryForm);
      this.notificationService.error('Por favor completa todos los campos requeridos');
      return;
    }

    this.isSubmitting.set(true);
    const formValue = this.categoryForm.value;

    // Ensure dias_vida_util is a number, not a string
    const diasVidaUtil = formValue.dias_vida_util ? parseInt(formValue.dias_vida_util, 10) : null;

    if (this.isEditMode()) {
      const updateRequest: UpdateCategoryRequest = {
        nombre: formValue.nombre.trim(),
        dias_vida_util: diasVidaUtil
      };

      this.categoriesService.updateCategory(this.categoryId()!, updateRequest).subscribe({
        next: () => {
          this.notificationService.success('Categoría actualizada exitosamente');
          this.router.navigate(['/categories']);
        },
        error: (error) => {
          this.notificationService.error('Error al actualizar categoría');
          console.error('Error updating category:', error);
          this.isSubmitting.set(false);
        }
      });
    } else {
      const createRequest: CreateCategoryRequest = {
        nombre: formValue.nombre.trim(),
        dias_vida_util: diasVidaUtil
      };

      this.categoriesService.createCategory(createRequest).subscribe({
        next: () => {
          this.notificationService.success('Categoría creada exitosamente');
          this.router.navigate(['/categories']);
        },
        error: (error) => {
          this.notificationService.error('Error al crear categoría');
          console.error('Error creating category:', error);
          this.isSubmitting.set(false);
        }
      });
    }
  }

  cancel(): void {
    this.router.navigate(['/categories']);
  }

  private markFormGroupTouched(formGroup: FormGroup): void {
    Object.keys(formGroup.controls).forEach(key => {
      const control = formGroup.get(key);
      control?.markAsTouched();

      if (control instanceof FormGroup) {
        this.markFormGroupTouched(control);
      }
    });
  }

  isFieldInvalid(fieldName: string): boolean {
    const field = this.categoryForm.get(fieldName);
    return !!(field && field.invalid && (field.dirty || field.touched));
  }

  getFieldError(fieldName: string): string {
    const field = this.categoryForm.get(fieldName);
    if (!field) return '';

    if (field.hasError('required')) {
      return 'Este campo es requerido';
    }
    if (field.hasError('maxlength')) {
      const maxLength = field.getError('maxlength').requiredLength;
      return `Máximo ${maxLength} caracteres`;
    }
    if (field.hasError('min')) {
      const min = field.getError('min').min;
      return `El valor mínimo es ${min}`;
    }
    if (field.hasError('max')) {
      const max = field.getError('max').max;
      return `El valor máximo es ${max}`;
    }

    return '';
  }
}
