import { Component, computed, inject, signal } from '@angular/core';
import { CommonModule } from '@angular/common';
import { RouterModule, Router } from '@angular/router';
import { AuthService } from '../../core/services/auth.service';

interface MenuItem {
  label: string;
  icon: string;
  route: string;
  roles: string[];
}

@Component({
  selector: 'app-main-layout',
  standalone: true,
  imports: [CommonModule, RouterModule],
  templateUrl: './main-layout.component.html',
  styleUrl: './main-layout.component.css'
})
export class MainLayoutComponent {
  authService = inject(AuthService);
  private router = inject(Router);

  sidebarOpen = signal(true);
  userMenuOpen = signal(false);

  private allMenuItems: MenuItem[] = [
    { label: 'Dashboard', icon: 'home', route: '/dashboard', roles: ['*'] },
    { label: 'Productos', icon: 'cube', route: '/products', roles: ['*'] },
    { label: 'Categorías', icon: 'folder', route: '/categories', roles: ['ADMIN', 'VENDEDOR'] },
    { label: 'Inventario', icon: 'clipboard', route: '/inventory', roles: ['*'] },
    { label: 'POS', icon: 'calculator', route: '/pos', roles: ['ADMIN', 'VENDEDOR', 'CAJERO'] },
    { label: 'Clientes', icon: 'users', route: '/customers', roles: ['*'] },
    { label: 'Ventas', icon: 'shopping-cart', route: '/sales', roles: ['*'] },
    { label: 'Reportes', icon: 'chart-bar', route: '/reports', roles: ['ADMIN'] },
    { label: 'Administración', icon: 'cog', route: '/admin', roles: ['ADMIN'] },
  ];

  menuItems = computed(() => {
    const userRole = this.authService.userRole();
    if (!userRole) return [];

    return this.allMenuItems.filter(item =>
      item.roles.includes('*') || item.roles.includes(userRole)
    );
  });

  toggleSidebar(): void {
    this.sidebarOpen.update(value => !value);
  }

  toggleUserMenu(): void {
    this.userMenuOpen.update(value => !value);
  }

  logout(): void {
    this.authService.logout();
    this.router.navigate(['/login']);
  }

  isActiveRoute(route: string): boolean {
    return this.router.url.startsWith(route);
  }
}
