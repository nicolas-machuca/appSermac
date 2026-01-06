import { Routes } from '@angular/router';
import { roleGuard } from '../../core/guards/role.guard';

export const INVENTORY_ROUTES: Routes = [
  {
    path: '',
    loadComponent: () => import('./inventory.component').then(m => m.InventoryComponent)
  },
  {
    path: 'ajustar',
    canActivate: [roleGuard],
    data: { roles: ['ADMIN', 'VENDEDOR'] },
    loadComponent: () => import('./components/ajuste-inventario/ajuste-inventario.component').then(m => m.AjusteInventarioComponent)
  },
  {
    path: 'movimientos',
    loadComponent: () => import('./components/movimientos/movimientos.component').then(m => m.MovimientosComponent)
  }
];
