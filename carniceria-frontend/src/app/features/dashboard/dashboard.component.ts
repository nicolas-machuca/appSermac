import { Component, computed, inject } from '@angular/core';
import { CommonModule } from '@angular/common';
import { Router } from '@angular/router';
import { AuthService } from '../../core/services/auth.service';

interface StatCard {
  title: string;
  value: string;
  icon: string;
  color: string;
  bgColor: string;
}

interface QuickAction {
  label: string;
  route: string;
  icon: string;
  color: string;
  roles: string[];
}

@Component({
  selector: 'app-dashboard',
  standalone: true,
  imports: [CommonModule],
  templateUrl: './dashboard.component.html',
  styleUrl: './dashboard.component.css'
})
export class DashboardComponent {
  private router = inject(Router);
  authService = inject(AuthService);

  stats: StatCard[] = [
    {
      title: 'Ventas del Día',
      value: '$0',
      icon: 'currency',
      color: 'text-success-600',
      bgColor: 'bg-success-100'
    },
    {
      title: 'Stock Bajo',
      value: '0',
      icon: 'alert',
      color: 'text-warning-600',
      bgColor: 'bg-warning-100'
    },
    {
      title: 'Clientes con Deuda',
      value: '0',
      icon: 'users',
      color: 'text-danger-600',
      bgColor: 'bg-danger-100'
    },
    {
      title: 'Última Venta',
      value: '--:--',
      icon: 'clock',
      color: 'text-blue-600',
      bgColor: 'bg-blue-100'
    }
  ];

  private allQuickActions: QuickAction[] = [
    {
      label: 'Nueva Venta',
      route: '/pos',
      icon: 'calculator',
      color: 'btn-primary',
      roles: ['ADMIN', 'VENDEDOR', 'CAJERO']
    },
    {
      label: 'Agregar Producto',
      route: '/products/new',
      icon: 'plus',
      color: 'btn-success',
      roles: ['ADMIN', 'VENDEDOR']
    },
    {
      label: 'Ver Inventario',
      route: '/inventory',
      icon: 'clipboard',
      color: 'btn-info',
      roles: ['*']
    },
    {
      label: 'Reportes',
      route: '/reports',
      icon: 'chart',
      color: 'btn-warning',
      roles: ['ADMIN']
    }
  ];

  quickActions = computed(() => {
    const userRole = this.authService.userRole();
    if (!userRole) return [];

    return this.allQuickActions.filter(action =>
      action.roles.includes('*') || action.roles.includes(userRole)
    );
  });

  navigateTo(route: string): void {
    this.router.navigate([route]);
  }
}
