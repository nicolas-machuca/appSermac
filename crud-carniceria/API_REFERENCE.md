# API Reference - Backend Carnicería

Documentación de la API REST para el frontend Angular.

## URL Base

```
http://localhost:8080
```

---

## Autenticación JWT

La API utiliza **JSON Web Tokens (JWT)** para autenticación.

### 1. Login

**Endpoint:** `POST /auth/login`

**Body:**
```json
{
  "username": "admin.matriz",
  "password": "admin123"
}
```

**Response exitoso (200):**
```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "usuario": {
    "id_usuario": 1,
    "username": "admin.matriz",
    "nombre": "Administrador Matriz",
    "rol": "ADMIN",
    "id_sucursal": 1
  },
  "message": "Login successful",
  "expires_at": 1735987200
}
```

**Errores comunes:**
- `401 Unauthorized` - Credenciales inválidas
- `401 Unauthorized` - Cuenta inactiva
- `429 Too Many Requests` - Demasiados intentos (límite: 5/minuto)

### 2. Usar el token en las peticiones

Todas las rutas protegidas requieren el token en el header **Authorization**:

```http
Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...
```

**Ejemplo en Angular (HttpClient):**
```typescript
const headers = new HttpHeaders({
  'Authorization': `Bearer ${token}`,
  'Content-Type': 'application/json'
});

this.http.get('http://localhost:8080/productos', { headers })
```

### 3. Verificar usuario autenticado

**Endpoint:** `GET /auth/me`

**Headers:** `Authorization: Bearer <token>`

**Response (200):**
```json
{
  "id_usuario": 1,
  "username": "admin.matriz",
  "nombre": "Administrador Matriz",
  "rol": "ADMIN",
  "id_sucursal": 1
}
```

---

## Roles y Permisos

### Roles disponibles:
- **ADMIN** - Acceso total
- **VENDEDOR** - Ventas, clientes, consultas
- **CAJERO** - Ventas, pagos, abonos

### Matriz de permisos por endpoint:

| Recurso | GET (listar/ver) | POST (crear) | PUT (actualizar) | DELETE (eliminar) |
|---------|------------------|--------------|------------------|-------------------|
| **Categorías** | Autenticado | ADMIN | ADMIN | ADMIN |
| **Productos** | Autenticado | ADMIN | ADMIN | ADMIN |
| **Sucursales** | Autenticado | ADMIN | ADMIN | ADMIN |
| **Usuarios** | ADMIN | ADMIN | ADMIN | ADMIN |
| **Clientes** | Autenticado | ADMIN, VENDEDOR | ADMIN, VENDEDOR | ADMIN |
| **Medios de Pago** | Autenticado | ADMIN | ADMIN | ADMIN |
| **Inventario** | Autenticado | ADMIN | ADMIN, VENDEDOR | ADMIN |
| **Movimientos Inventario** | Autenticado | ADMIN, VENDEDOR | ADMIN | ADMIN |
| **Ventas** | Autenticado | ADMIN, VENDEDOR, CAJERO | ADMIN | ADMIN |
| **Detalles Venta** | Autenticado | ADMIN, VENDEDOR, CAJERO | ADMIN | ADMIN |
| **Pagos Venta** | Autenticado | ADMIN, VENDEDOR, CAJERO | ADMIN | ADMIN |
| **Abonos** | Autenticado | ADMIN, CAJERO | ADMIN | ADMIN |
| **Reportes** | ADMIN | - | - | - |

---

## Códigos de Error HTTP

| Código | Significado | Cuándo ocurre |
|--------|-------------|---------------|
| **200 OK** | Éxito | Operación exitosa |
| **201 Created** | Creado | Recurso creado exitosamente |
| **400 Bad Request** | Petición inválida | JSON mal formado, validación fallida |
| **401 Unauthorized** | No autorizado | Token ausente/inválido/expirado |
| **403 Forbidden** | Prohibido | Sin permisos para esta acción |
| **404 Not Found** | No encontrado | Recurso no existe |
| **413 Request Entity Too Large** | Muy grande | Body > 10MB |
| **429 Too Many Requests** | Límite excedido | Rate limit superado |
| **500 Internal Server Error** | Error servidor | Error interno |

---

## Rate Limiting

La API tiene límites de peticiones por IP:

- **General:** 100 peticiones/minuto
- **Login:** 5 intentos/minuto

Cuando se supera el límite, responde con `429 Too Many Requests`.

---

## CORS

El backend acepta peticiones desde:
- **Desarrollo:** `http://localhost:4200` (Angular dev server)
- **Producción:** Configurar en variable de entorno `CORS_ORIGIN`

---

## Endpoints Principales

### Productos

```
GET    /productos                    # Listar todos
GET    /productos/:id                # Ver uno
GET    /productos/enriquecidos       # Con categoría (JOIN)
GET    /productos/:id/stock          # Stock por sucursal
POST   /productos                    # Crear (ADMIN)
PUT    /productos/:id                # Actualizar (ADMIN)
DELETE /productos/:id                # Eliminar (ADMIN)
```

### Ventas

```
GET    /ventas                       # Listar todas
GET    /ventas/:id                   # Ver una
GET    /ventas/:id/completa          # Venta completa (con JOINs)
POST   /ventas                       # Crear (ADMIN, VENDEDOR, CAJERO)
POST   /ventas/completar             # Crear venta transaccional completa
PUT    /ventas/:id                   # Actualizar (ADMIN)
DELETE /ventas/:id                   # Eliminar (ADMIN)
```

### Clientes

```
GET    /clientes                     # Listar todos
GET    /clientes/:id                 # Ver uno
GET    /clientes/:id/cuenta-corriente # Cuenta corriente con deuda
POST   /clientes                     # Crear (ADMIN, VENDEDOR)
PUT    /clientes/:id                 # Actualizar (ADMIN, VENDEDOR)
DELETE /clientes/:id                 # Eliminar (ADMIN)
```

### Reportes (Solo ADMIN)

```
GET    /reportes/ventas-diarias      # Query: ?fecha=YYYY-MM-DD&id_sucursal=1
GET    /reportes/inventario-bajo     # Productos bajo stock mínimo
GET    /reportes/clientes-deudores   # Clientes con saldo pendiente
```

---

## Ejemplos de Uso en Angular

### Servicio de Autenticación

```typescript
@Injectable({ providedIn: 'root' })
export class AuthService {
  private apiUrl = 'http://localhost:8080';
  private tokenKey = 'jwt_token';

  constructor(private http: HttpClient) {}

  login(username: string, password: string) {
    return this.http.post<LoginResponse>(`${this.apiUrl}/auth/login`, {
      username,
      password
    }).pipe(
      tap(response => {
        localStorage.setItem(this.tokenKey, response.token);
        localStorage.setItem('user', JSON.stringify(response.usuario));
      })
    );
  }

  logout() {
    localStorage.removeItem(this.tokenKey);
    localStorage.removeItem('user');
  }

  getToken(): string | null {
    return localStorage.getItem(this.tokenKey);
  }

  isAuthenticated(): boolean {
    return !!this.getToken();
  }

  getUser() {
    const user = localStorage.getItem('user');
    return user ? JSON.parse(user) : null;
  }

  hasRole(roles: string[]): boolean {
    const user = this.getUser();
    return user && roles.includes(user.rol);
  }
}
```

### HTTP Interceptor para agregar token automáticamente

```typescript
@Injectable()
export class AuthInterceptor implements HttpInterceptor {
  constructor(private authService: AuthService) {}

  intercept(req: HttpRequest<any>, next: HttpHandler) {
    const token = this.authService.getToken();

    if (token) {
      const cloned = req.clone({
        headers: req.headers.set('Authorization', `Bearer ${token}`)
      });
      return next.handle(cloned);
    }

    return next.handle(req);
  }
}
```

### Guard para rutas protegidas

```typescript
@Injectable({ providedIn: 'root' })
export class AuthGuard implements CanActivate {
  constructor(
    private authService: AuthService,
    private router: Router
  ) {}

  canActivate(): boolean {
    if (this.authService.isAuthenticated()) {
      return true;
    }

    this.router.navigate(['/login']);
    return false;
  }
}
```

### Guard para roles específicos

```typescript
@Injectable({ providedIn: 'root' })
export class RoleGuard implements CanActivate {
  constructor(
    private authService: AuthService,
    private router: Router
  ) {}

  canActivate(route: ActivatedRouteSnapshot): boolean {
    const requiredRoles = route.data['roles'] as string[];

    if (this.authService.hasRole(requiredRoles)) {
      return true;
    }

    this.router.navigate(['/unauthorized']);
    return false;
  }
}
```

### Ejemplo de uso en rutas

```typescript
const routes: Routes = [
  { path: 'login', component: LoginComponent },
  {
    path: 'productos',
    component: ProductosComponent,
    canActivate: [AuthGuard]
  },
  {
    path: 'usuarios',
    component: UsuariosComponent,
    canActivate: [AuthGuard, RoleGuard],
    data: { roles: ['ADMIN'] }
  },
  {
    path: 'ventas',
    component: VentasComponent,
    canActivate: [AuthGuard, RoleGuard],
    data: { roles: ['ADMIN', 'VENDEDOR', 'CAJERO'] }
  }
];
```

---

## Manejo de Errores

Ejemplo de manejo de errores en Angular:

```typescript
this.http.get('/productos').subscribe({
  next: (data) => console.log(data),
  error: (error: HttpErrorResponse) => {
    switch (error.status) {
      case 401:
        // Token expirado o inválido
        this.authService.logout();
        this.router.navigate(['/login']);
        break;
      case 403:
        // Sin permisos
        alert('No tienes permisos para esta acción');
        break;
      case 429:
        // Rate limit excedido
        alert('Demasiadas peticiones. Espera un momento.');
        break;
      default:
        alert('Error: ' + (error.error?.error || 'Error desconocido'));
    }
  }
});
```

---

## Configuración Inicial

### 1. Crear archivo .env

Copiar `.env.example` a `.env` y configurar:

```bash
cp .env.example .env
```

Editar valores según tu configuración local.

### 2. Iniciar servidor

```bash
go run main.go
```

### 3. Verificar que CORS esté configurado

Por defecto, el backend acepta peticiones desde `http://localhost:4200`.

Si usas otro puerto, configurar en `.env`:
```
CORS_ORIGIN=http://localhost:XXXX
```

---

## Seguridad Implementada

- **JWT Authentication** con expiración de 24h
- **RBAC (Role-Based Access Control)** - Permisos por rol
- **Rate Limiting** - Prevención de brute force y DoS
- **CORS** configurado
- **Security Headers** (X-Frame-Options, CSP, etc.)
- **Request Size Limit** - Máximo 10MB
- **SQL Injection Protection** - Queries parametrizadas
- **Password Hashing** con bcrypt
- **Environment Variables** - Credenciales en .env

---

## Usuarios de Prueba

Consultar la base de datos para usuarios activos. Ejemplo típico:

```
Username: admin.matriz
Password: admin123
Rol: ADMIN
```

---

## Soporte

Para más detalles sobre los modelos de datos y estructura de la base de datos, consultar:
- `models/*.go` - Estructuras de datos
- `CLAUDE.md` - Documentación del proyecto
