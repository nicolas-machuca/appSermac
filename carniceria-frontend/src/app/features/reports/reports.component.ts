import { Component } from '@angular/core';
import { CommonModule } from '@angular/common';

@Component({
  selector: 'app-reports',
  standalone: true,
  imports: [CommonModule],
  template: `
    <div class="space-y-6">
      <div class="flex items-center justify-between">
        <h1 class="text-3xl font-bold text-gray-900">Reportes</h1>
      </div>

      <div class="bg-white rounded-lg shadow-md p-6">
        <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
          <div class="border border-gray-200 rounded-lg p-4 hover:shadow-md transition-shadow cursor-pointer">
            <h3 class="font-semibold text-gray-900 mb-2">Ventas Diarias</h3>
            <p class="text-sm text-gray-600">Reporte de ventas por fecha y sucursal</p>
          </div>
          <div class="border border-gray-200 rounded-lg p-4 hover:shadow-md transition-shadow cursor-pointer">
            <h3 class="font-semibold text-gray-900 mb-2">Stock Bajo</h3>
            <p class="text-sm text-gray-600">Productos bajo stock mínimo</p>
          </div>
          <div class="border border-gray-200 rounded-lg p-4 hover:shadow-md transition-shadow cursor-pointer">
            <h3 class="font-semibold text-gray-900 mb-2">Clientes Deudores</h3>
            <p class="text-sm text-gray-600">Clientes con cuenta corriente pendiente</p>
          </div>
        </div>
        <p class="text-sm text-gray-500 mt-4">Funcionalidad en desarrollo...</p>
      </div>
    </div>
  `
})
export class ReportsComponent {}
