import { Injectable, inject, signal } from '@angular/core';
import { HttpClient } from '@angular/common/http';
import { Observable, tap } from 'rxjs';
import { environment } from '../../../../environments/environment';
import {
  MovimientoInventario,
  CreateMovimientoRequest
} from '../models/inventory.model';

@Injectable({
  providedIn: 'root'
})
export class MovimientosService {
  private http = inject(HttpClient);
  private apiUrl = environment.apiUrl;

  // Signals for reactive state
  private movimientosSignal = signal<MovimientoInventario[]>([]);
  private loadingSignal = signal(false);

  // Read-only public signals
  readonly movimientos = this.movimientosSignal.asReadonly();
  readonly loading = this.loadingSignal.asReadonly();

  /**
   * Get all movimientos
   */
  getAllMovimientos(): Observable<MovimientoInventario[]> {
    this.loadingSignal.set(true);
    return this.http.get<MovimientoInventario[]>(`${this.apiUrl}/movimientos_inventario`).pipe(
      tap({
        next: (movimientos) => {
          this.movimientosSignal.set(movimientos);
          this.loadingSignal.set(false);
        },
        error: () => {
          this.loadingSignal.set(false);
        }
      })
    );
  }

  /**
   * Get a single movimiento by ID
   */
  getMovimiento(id: number): Observable<MovimientoInventario> {
    return this.http.get<MovimientoInventario>(`${this.apiUrl}/movimientos_inventario/${id}`);
  }

  /**
   * Create a new movimiento
   */
  createMovimiento(movimiento: CreateMovimientoRequest): Observable<MovimientoInventario> {
    return this.http.post<MovimientoInventario>(`${this.apiUrl}/movimientos_inventario`, movimiento).pipe(
      tap((newMovimiento) => {
        // Add to local state
        const current = this.movimientosSignal();
        this.movimientosSignal.set([newMovimiento, ...current]); // Add at beginning (most recent first)
      })
    );
  }

  /**
   * Filter movimientos by tipo
   */
  filterByTipo(tipo: string | null): MovimientoInventario[] {
    if (!tipo) {
      return this.movimientosSignal();
    }
    return this.movimientosSignal().filter(m => m.tipo === tipo);
  }

  /**
   * Filter movimientos by sucursal
   */
  filterBySucursal(id_sucursal: number | null): MovimientoInventario[] {
    if (!id_sucursal) {
      return this.movimientosSignal();
    }
    return this.movimientosSignal().filter(m => m.id_sucursal === id_sucursal);
  }

  /**
   * Filter movimientos by producto
   */
  filterByProducto(id_producto: number | null): MovimientoInventario[] {
    if (!id_producto) {
      return this.movimientosSignal();
    }
    return this.movimientosSignal().filter(m => m.id_producto === id_producto);
  }
}
