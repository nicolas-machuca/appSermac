import { Component } from '@angular/core';
import { CommonModule } from '@angular/common';

@Component({
  selector: 'app-sales',
  standalone: true,
  imports: [CommonModule],
  template: `
    <div class="space-y-6">
      <div class="flex items-center justify-between">
        <h1 class="text-3xl font-bold text-gray-900">Ventas</h1>
      </div>

      <div class="bg-white rounded-lg shadow-md p-6">
        <p class="text-gray-600">Historial y gestión de ventas realizadas.</p>
        <p class="text-sm text-gray-500 mt-2">Funcionalidad en desarrollo...</p>
      </div>
    </div>
  `
})
export class SalesComponent {}
