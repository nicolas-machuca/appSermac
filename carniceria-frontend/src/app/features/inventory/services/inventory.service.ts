import { Injectable, inject, signal } from '@angular/core';
import { HttpClient } from '@angular/common/http';
import { Observable, tap } from 'rxjs';
import { environment } from '../../../../environments/environment';
import {
  Inventory,
  CreateInventoryRequest,
  UpdateInventoryRequest
} from '../models/inventory.model';

@Injectable({
  providedIn: 'root'
})
export class InventoryService {
  private http = inject(HttpClient);
  private apiUrl = environment.apiUrl;

  // Signals for reactive state
  private inventoriesSignal = signal<Inventory[]>([]);
  private loadingSignal = signal(false);

  // Read-only public signals
  readonly inventories = this.inventoriesSignal.asReadonly();
  readonly loading = this.loadingSignal.asReadonly();

  /**
   * Get all inventory records
   */
  getAllInventory(): Observable<Inventory[]> {
    this.loadingSignal.set(true);
    return this.http.get<Inventory[]>(`${this.apiUrl}/inventario`).pipe(
      tap({
        next: (inventories) => {
          this.inventoriesSignal.set(inventories);
          this.loadingSignal.set(false);
        },
        error: () => {
          this.loadingSignal.set(false);
        }
      })
    );
  }

  /**
   * Get a single inventory record by ID
   */
  getInventory(id: number): Observable<Inventory> {
    return this.http.get<Inventory>(`${this.apiUrl}/inventario/${id}`);
  }

  /**
   * Create a new inventory record
   */
  createInventory(inventory: CreateInventoryRequest): Observable<Inventory> {
    return this.http.post<Inventory>(`${this.apiUrl}/inventario`, inventory).pipe(
      tap((newInventory) => {
        // Add to local state
        const current = this.inventoriesSignal();
        this.inventoriesSignal.set([...current, newInventory]);
      })
    );
  }

  /**
   * Update an existing inventory record
   */
  updateInventory(id: number, inventory: UpdateInventoryRequest): Observable<any> {
    return this.http.put<any>(`${this.apiUrl}/inventario/${id}`, inventory).pipe(
      tap(() => {
        // Refresh to get updated data
        this.getAllInventory().subscribe();
      })
    );
  }

  /**
   * Delete an inventory record
   */
  deleteInventory(id: number): Observable<any> {
    return this.http.delete(`${this.apiUrl}/inventario/${id}`).pipe(
      tap(() => {
        // Remove from local state
        const current = this.inventoriesSignal();
        const filtered = current.filter(inv => inv.id_inventario !== id);
        this.inventoriesSignal.set(filtered);
      })
    );
  }

  /**
   * Get inventory by sucursal
   */
  getInventoryBySucursal(id_sucursal: number): Inventory[] {
    return this.inventoriesSignal().filter(inv => inv.id_sucursal === id_sucursal);
  }

  /**
   * Get inventory by producto
   */
  getInventoryByProducto(id_producto: number): Inventory[] {
    return this.inventoriesSignal().filter(inv => inv.id_producto === id_producto);
  }
}
