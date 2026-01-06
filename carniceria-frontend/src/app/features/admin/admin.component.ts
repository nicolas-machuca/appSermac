import { Component } from '@angular/core';
import { CommonModule } from '@angular/common';

@Component({
  selector: 'app-admin',
  standalone: true,
  imports: [CommonModule],
  template: `
    <div class="space-y-6">
      <div class="flex items-center justify-between">
        <h1 class="text-3xl font-bold text-gray-900">Administración</h1>
      </div>

      <div class="bg-white rounded-lg shadow-md p-6">
        <div class="space-y-4">
          <div class="border-b border-gray-200 pb-4">
            <h3 class="font-semibold text-gray-900 mb-2">Usuarios</h3>
            <p class="text-sm text-gray-600">Gestión de usuarios del sistema</p>
            <button class="mt-2 bg-primary-600 hover:bg-primary-700 text-white px-4 py-2 rounded-lg text-sm">
              Gestionar Usuarios
            </button>
          </div>
          <div class="border-b border-gray-200 pb-4">
            <h3 class="font-semibold text-gray-900 mb-2">Sucursales</h3>
            <p class="text-sm text-gray-600">Gestión de sucursales</p>
            <button class="mt-2 bg-primary-600 hover:bg-primary-700 text-white px-4 py-2 rounded-lg text-sm">
              Gestionar Sucursales
            </button>
          </div>
          <div class="pb-4">
            <h3 class="font-semibold text-gray-900 mb-2">Medios de Pago</h3>
            <p class="text-sm text-gray-600">Configuración de medios de pago disponibles</p>
            <button class="mt-2 bg-primary-600 hover:bg-primary-700 text-white px-4 py-2 rounded-lg text-sm">
              Gestionar Medios de Pago
            </button>
          </div>
        </div>
        <p class="text-sm text-gray-500 mt-4">Funcionalidad en desarrollo...</p>
      </div>
    </div>
  `
})
export class AdminComponent {}
