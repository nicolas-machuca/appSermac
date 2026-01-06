import { Injectable, signal, computed, inject } from '@angular/core';
import { HttpClient } from '@angular/common/http';
import { Router } from '@angular/router';
import { Observable, tap } from 'rxjs';
import { environment } from '../../../environments/environment.development';
import { LoginRequest, LoginResponse, UsuarioInfo } from '../models/auth.model';

@Injectable({
  providedIn: 'root'
})
export class AuthService {
  private http = inject(HttpClient);
  private router = inject(Router);

  // Signals for reactive state
  private currentUserSignal = signal<UsuarioInfo | null>(this.getUserFromStorage());
  private tokenSignal = signal<string | null>(this.getTokenFromStorage());

  // Public readonly signals
  currentUser = this.currentUserSignal.asReadonly();
  token = this.tokenSignal.asReadonly();

  // Computed signals
  isAuthenticated = computed(() => !!this.tokenSignal());
  userRole = computed(() => this.currentUserSignal()?.rol || null);
  userName = computed(() => this.currentUserSignal()?.nombre || '');

  private apiUrl = environment.apiUrl;

  constructor() {
    this.initializeAuth();
  }

  private initializeAuth(): void {
    const token = this.getTokenFromStorage();
    const user = this.getUserFromStorage();

    if (token && user) {
      this.tokenSignal.set(token);
      this.currentUserSignal.set(user);
    }
  }

  login(username: string, password: string): Observable<LoginResponse> {
    return this.http.post<LoginResponse>(`${this.apiUrl}/auth/login`, {
      username,
      password
    }).pipe(
      tap(response => {
        // Store token and user
        localStorage.setItem(environment.tokenKey, response.token);
        localStorage.setItem(environment.userKey, JSON.stringify(response.usuario));

        // Update signals
        this.tokenSignal.set(response.token);
        this.currentUserSignal.set(response.usuario);
      })
    );
  }

  logout(): void {
    // Clear storage
    localStorage.removeItem(environment.tokenKey);
    localStorage.removeItem(environment.userKey);

    // Clear signals
    this.tokenSignal.set(null);
    this.currentUserSignal.set(null);

    // Navigate to login
    this.router.navigate(['/login']);
  }

  getCurrentUserFromAPI(): Observable<UsuarioInfo> {
    return this.http.get<UsuarioInfo>(`${this.apiUrl}/auth/me`).pipe(
      tap(user => {
        localStorage.setItem(environment.userKey, JSON.stringify(user));
        this.currentUserSignal.set(user);
      })
    );
  }

  hasRole(roles: string[]): boolean {
    const userRole = this.userRole();
    return userRole ? roles.includes(userRole) : false;
  }

  hasAnyRole(...roles: string[]): boolean {
    return this.hasRole(roles);
  }

  private getTokenFromStorage(): string | null {
    if (typeof window !== 'undefined' && window.localStorage) {
      return localStorage.getItem(environment.tokenKey);
    }
    return null;
  }

  private getUserFromStorage(): UsuarioInfo | null {
    if (typeof window !== 'undefined' && window.localStorage) {
      const userJson = localStorage.getItem(environment.userKey);
      return userJson ? JSON.parse(userJson) : null;
    }
    return null;
  }
}
