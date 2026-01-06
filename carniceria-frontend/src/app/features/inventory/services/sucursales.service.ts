import { Injectable, inject, signal } from '@angular/core';
import { HttpClient } from '@angular/common/http';
import { Observable, tap } from 'rxjs';
import { environment } from '../../../../environments/environment';

export interface Sucursal {
  id_sucursal: number;
  codigo: string;
  nombre: string;
  direccion: string | null;
  telefono: string | null;
  activa: boolean | null;
  created_at?: string;
}

@Injectable({
  providedIn: 'root'
})
export class SucursalesService {
  private http = inject(HttpClient);
  private apiUrl = environment.apiUrl;

  // Signals for reactive state
  private sucursalesSignal = signal<Sucursal[]>([]);
  private loadingSignal = signal(false);

  // Read-only public signals
  readonly sucursales = this.sucursalesSignal.asReadonly();
  readonly loading = this.loadingSignal.asReadonly();

  /**
   * Get all sucursales
   */
  getAllSucursales(): Observable<Sucursal[]> {
    this.loadingSignal.set(true);
    return this.http.get<Sucursal[]>(`${this.apiUrl}/sucursales`).pipe(
      tap({
        next: (sucursales) => {
          this.sucursalesSignal.set(sucursales);
          this.loadingSignal.set(false);
        },
        error: () => {
          this.loadingSignal.set(false);
        }
      })
    );
  }

  /**
   * Get a single sucursal by ID
   */
  getSucursal(id: number): Observable<Sucursal> {
    return this.http.get<Sucursal>(`${this.apiUrl}/sucursales/${id}`);
  }

  /**
   * Get active sucursales only
   */
  getActiveSucursales(): Sucursal[] {
    return this.sucursalesSignal().filter(s => s.activa !== false);
  }

  /**
   * Get sucursal name by ID
   */
  getSucursalName(id: number): string {
    const sucursal = this.sucursalesSignal().find(s => s.id_sucursal === id);
    return sucursal?.nombre || `Sucursal ${id}`;
  }
}
