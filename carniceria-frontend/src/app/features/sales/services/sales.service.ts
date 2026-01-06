import { Injectable, inject } from '@angular/core';
import { HttpClient } from '@angular/common/http';
import { Observable } from 'rxjs';
import { environment } from '../../../../environments/environment';
import { CompleteSaleRequest } from '../../../core/models/dual-unit.model';

export interface CompleteSaleResponse {
  id_venta: number;
  numero_boleta: number;
  subtotal: number;
  descuento: number;
  total: number;
  tipo_venta: string;
  estado: string;
  cantidad_detalles: number;
  cantidad_pagos: number;
  message: string;
}

@Injectable({
  providedIn: 'root'
})
export class SalesService {
  private http = inject(HttpClient);
  private apiUrl = environment.apiUrl;

  /**
   * Process a complete sale with products, payments, and inventory deduction
   */
  completeSale(saleData: CompleteSaleRequest): Observable<CompleteSaleResponse> {
    return this.http.post<CompleteSaleResponse>(`${this.apiUrl}/ventas/completar`, saleData);
  }

  /**
   * Get all sales
   */
  getAllSales(): Observable<any[]> {
    return this.http.get<any[]>(`${this.apiUrl}/ventas`);
  }

  /**
   * Get a single sale by ID
   */
  getSale(id: number): Observable<any> {
    return this.http.get<any>(`${this.apiUrl}/ventas/${id}`);
  }

  /**
   * Get sales by date range
   */
  getSalesByDateRange(fechaInicio: string, fechaFin: string): Observable<any[]> {
    return this.http.get<any[]>(`${this.apiUrl}/ventas/rango`, {
      params: { fecha_inicio: fechaInicio, fecha_fin: fechaFin }
    });
  }

  /**
   * Get sales by sucursal
   */
  getSalesBySucursal(idSucursal: number): Observable<any[]> {
    return this.http.get<any[]>(`${this.apiUrl}/ventas/sucursal/${idSucursal}`);
  }
}
