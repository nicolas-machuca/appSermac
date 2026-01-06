# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

This is a **full-stack butcher shop (carnicería) management system** consisting of:

- **Backend**: Production-ready Go REST API with Gin framework and PostgreSQL
- **Frontend**: Angular 21 SPA with Tailwind CSS and standalone components
- **Architecture**: JWT authentication, RBAC, real-time POS system

The system manages inventory, sales, customers, payments, and reporting for a multi-location butcher shop business.

## Quick Start

### Initial Setup

From the root directory (`C:\Users\nicol\Desktop\appSermac`):

1. **Start the entire application** (easiest method):
   ```bash
   INICIAR_APLICACION.bat
   ```
   This opens two CMD windows (backend + frontend) and launches the browser.

2. **Stop the entire application**:
   ```bash
   DETENER_APLICACION.bat
   ```
   Or press Ctrl+C in each CMD window.

### Manual Startup

**Backend (Terminal 1):**
```bash
cd crud-carniceria
cp .env.example .env    # First time only - configure database credentials
go run main.go
```
Server starts on http://localhost:8080

**Frontend (Terminal 2):**
```bash
cd carniceria-frontend
npm install             # First time only
npm start
```
Server starts on http://localhost:4200

### Development Commands

**Backend (Go):**
```bash
cd crud-carniceria

go run main.go                  # Run backend server
go build -o crud-carniceria.exe # Build executable
go test ./...                   # Run all tests
go test -v ./controllers        # Test specific package
go mod tidy                     # Clean dependencies
go mod download                 # Download dependencies
```

**Frontend (Angular):**
```bash
cd carniceria-frontend

npm start                       # Start dev server (same as ng serve)
ng serve                        # Start dev server
ng build                        # Build for production
ng test                         # Run Vitest tests
ng generate component <name>    # Generate new component
ng generate service <name>      # Generate new service
```

## Architecture

### Overall System Architecture

```
┌──────────────────────────────────────────────────────────────────┐
│                     Browser (localhost:4200)                     │
│                      Angular 21 Frontend                         │
│  ┌────────────┐  ┌────────────┐  ┌──────────────────────────┐  │
│  │   Guards   │  │Interceptors│  │   Signals (State Mgmt)   │  │
│  └────────────┘  └────────────┘  └──────────────────────────┘  │
└────────────────────────┬─────────────────────────────────────────┘
                         │ HTTP (JWT in Authorization header)
                         ↓
┌──────────────────────────────────────────────────────────────────┐
│                 Go Backend API (localhost:8080)                  │
│  ┌────────────────────────────────────────────────────────────┐ │
│  │  Security Middlewares: CORS, Rate Limiting, Headers        │ │
│  ├────────────────────────────────────────────────────────────┤ │
│  │  Auth Middleware: JWT Validation, RBAC                     │ │
│  ├────────────────────────────────────────────────────────────┤ │
│  │  Routes → Controllers → Models                             │ │
│  └────────────────────────────────────────────────────────────┘ │
└────────────────────────┬─────────────────────────────────────────┘
                         │ pgx/v5 driver (database/sql)
                         ↓
┌──────────────────────────────────────────────────────────────────┐
│                 PostgreSQL Database (TEST1)                      │
└──────────────────────────────────────────────────────────────────┘
```

### Backend Architecture (Go + Gin)

**Location**: `crud-carniceria/`

**Key Files:**
- `main.go` - Entry point; initializes middlewares, database, routes
- `config/database.go` - PostgreSQL connection with pgx/v5; exports global `config.DB`
- `routes/routes.go` - All route definitions with middleware protection
- `middleware/auth.go` - JWT authentication and RBAC enforcement
- `middleware/security.go` - CORS, security headers, rate limiting, size limits
- `controllers/` - Business logic for each resource (products, sales, customers, etc.)
- `models/` - Go structs with JSON tags matching database schema

**Database Connection Pattern:**
- Global `config.DB` variable used across all controllers
- Connection pool: 25 max open, 5 max idle, 5min lifetime
- **ALWAYS use parameterized queries** with `$1, $2, ...` placeholders for SQL injection protection

**Request Flow:**
1. Request → Gin Router (routes/routes.go)
2. Security Middlewares (CORS, headers, rate limiting)
3. Auth Middleware (JWT validation) - if route requires authentication
4. RBAC Middleware (role check) - if route requires specific role
5. Controller function (bind JSON, execute SQL, return response)

**Authentication:**
- JWT tokens with 24-hour expiration
- Login: `POST /auth/login` returns token + user info
- Protected routes require `Authorization: Bearer <token>` header
- Three roles: ADMIN (full access), VENDEDOR (sales), CAJERO (cashier)

**Security Features:**
- Rate limiting: 100 req/min general, 5 req/min login
- CORS configured for `http://localhost:4200`
- Security headers: X-Frame-Options, CSP, XSS-Protection
- bcrypt password hashing
- Soft deletes (set `activo = false` instead of DELETE)

**Important Backend Patterns:**
- Controllers use `c.ShouldBindJSON()` to parse request body
- All SQL queries use positional parameters (`$1, $2, ...`)
- Use `RETURNING id` to get auto-generated IDs after INSERT
- JSON fields use snake_case to match database columns
- Timestamps (`created_at`, `updated_at`) auto-managed by database
- All seed/test data is for development only - not production data

### Frontend Architecture (Angular 21)

**Location**: `carniceria-frontend/`

**Structure:**
```
src/
├── app/
│   ├── core/                    # Core services, guards, interceptors
│   │   ├── guards/              # authGuard, roleGuard
│   │   ├── interceptors/        # authInterceptor (adds JWT), errorInterceptor
│   │   ├── services/            # authService, notificationService
│   │   └── models/              # Shared interfaces (auth, user, api-response)
│   ├── features/                # Feature modules (standalone components)
│   │   ├── auth/login/          # Login page
│   │   ├── dashboard/           # Main dashboard
│   │   ├── products/            # Product management
│   │   ├── categories/          # Category management
│   │   ├── inventory/           # Inventory management
│   │   ├── pos/                 # Point of Sale system
│   │   ├── customers/           # Customer management
│   │   ├── sales/               # Sales history
│   │   ├── reports/             # Reports (ADMIN only)
│   │   └── admin/               # Admin panel (ADMIN only)
│   ├── layouts/                 # Layout components
│   │   ├── main-layout/         # Main app layout with sidebar
│   │   └── auth-layout/         # Login layout
│   ├── shared/                  # Shared components, directives, pipes
│   ├── app.routes.ts            # Route definitions with guards
│   └── app.config.ts            # App-level providers (HttpClient, interceptors)
└── environments/                # Environment configs
```

**Key Technologies:**
- **Angular 21** with standalone components (no NgModules)
- **Signals** for reactive state management (not RxJS Observables for state)
- **Tailwind CSS** for styling
- **Chart.js + ng2-charts** for dashboard charts
- **date-fns** for date manipulation
- **Vitest** for unit testing

**State Management Pattern:**
- `AuthService` uses **signals** for reactive state (currentUser, token, isAuthenticated)
- Other services follow similar signal-based patterns
- No external state management library (Redux/NgRx) - signals are sufficient

**Authentication Flow:**
1. User logs in → `AuthService.login()` called
2. Backend returns JWT token + user info
3. Token stored in localStorage and signal updated
4. `authInterceptor` automatically adds token to all HTTP requests
5. `authGuard` protects routes requiring authentication
6. `roleGuard` restricts routes by user role (ADMIN, VENDEDOR, CAJERO)

**HTTP Communication:**
- Base API URL: `http://localhost:8080` (configured in `environment.development.ts`)
- `authInterceptor` adds JWT token to all requests automatically
- `errorInterceptor` handles API errors globally
- All feature services inject `HttpClient` and return Observables

**Routing Pattern:**
- Lazy-loaded routes for better performance
- Guards applied at route level in `app.routes.ts`
- Role-based route protection with `data: { roles: ['ADMIN'] }`

**Component Architecture:**
- Standalone components (no `declarations` in modules)
- Signal-based reactive state within components
- Dependency injection using `inject()` function (not constructor DI)

## Default Credentials

**ADMIN:**
- Username: `admin.matriz`
- Password: `admin123`

**VENDEDOR:**
- Username: `vendedor1`
- Password: `vendedor123`

**ENCARGADO:**
- Username: `encargado1`
- Password: `encargado123`

## Environment Configuration

**Backend (.env file):**
```bash
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=your_password
DB_NAME=TEST1
JWT_SECRET=your_jwt_secret_here      # CHANGE in production!
CORS_ORIGIN=http://localhost:4200
PORT=8080
GIN_MODE=debug                       # Set to "release" in production
```

**Frontend (environment files):**
- `src/environments/environment.development.ts` - Development config
- API URL defaults to `http://localhost:8080`
- Token stored in localStorage with keys: `jwt_token`, `user_data`

## Common Development Workflows

### Adding a New Backend Endpoint

1. Define model struct in `models/<resource>.go`
2. Create controller function in `controllers/<resource>.go`
   - Bind JSON with `c.ShouldBindJSON()`
   - Use parameterized SQL queries with `config.DB`
   - Return JSON with `c.JSON(status, response)`
3. Add route in `routes/routes.go`
   - Apply `middleware.AuthMiddleware()` if protected
   - Apply `middleware.RequireRole("ADMIN")` if role-restricted
4. Test with Postman or frontend

### Adding a New Frontend Feature

1. Generate feature module/component:
   ```bash
   ng generate component features/<feature-name>
   ```
2. Create service for API calls:
   ```bash
   ng generate service features/<feature-name>/services/<feature-name>
   ```
3. Define model interfaces in `models/<feature-name>.model.ts`
4. Implement service methods (inject HttpClient, return Observables)
5. Add route in `app.routes.ts` with appropriate guards
6. Build UI with Tailwind CSS classes

### Database Schema Changes

1. Modify PostgreSQL schema directly (no ORM migrations)
2. Update Go model structs to match new schema
3. Update Angular interfaces to match API responses
4. Test CRUD operations end-to-end

## Key Patterns to Follow

### Backend (Go)

**SQL Injection Prevention:**
```go
// CORRECT - Parameterized query
query := "SELECT * FROM productos WHERE id_producto = $1"
config.DB.QueryRow(query, idProducto).Scan(...)

// INCORRECT - String concatenation
query := "SELECT * FROM productos WHERE id_producto = " + idProducto  // NEVER DO THIS
```

**Error Handling:**
```go
if err := config.DB.QueryRow(query, id).Scan(&product); err != nil {
    c.JSON(http.StatusNotFound, gin.H{"error": "Product not found"})
    return
}
```

**Soft Deletes:**
```go
// Set activo = false instead of DELETE
query := "UPDATE productos SET activo = false WHERE id_producto = $1"
```

### Frontend (Angular)

**Signal Usage (State Management):**
```typescript
// In service
private userSignal = signal<User | null>(null);
public user = this.userSignal.asReadonly();
public isLoggedIn = computed(() => !!this.userSignal());

// In component
user = this.authService.user;  // Automatic reactivity
```

**HTTP Calls:**
```typescript
// Service
getProducts(): Observable<Product[]> {
  return this.http.get<Product[]>(`${this.apiUrl}/productos`);
}

// Component
this.productsService.getProducts().subscribe({
  next: (products) => this.products.set(products),
  error: (err) => console.error(err)
});
```

**Route Guards:**
```typescript
// In app.routes.ts
{
  path: 'admin',
  canActivate: [authGuard, roleGuard],
  data: { roles: ['ADMIN'] },
  loadComponent: () => import('./features/admin/admin.component')
}
```

## Testing

**Backend:**
```bash
cd crud-carniceria
go test ./...                    # All tests
go test -v ./controllers         # Specific package
go test -cover ./...             # With coverage
```

**Frontend:**
```bash
cd carniceria-frontend
ng test                          # Run Vitest tests
```

## Troubleshooting

**Port already in use (8080 or 4200):**
```bash
# Windows
netstat -ano | findstr :8080
taskkill /F /PID <process_id>

# Or use the batch file
DETENER_APLICACION.bat
```

**Database connection failed:**
- Verify PostgreSQL is running
- Check credentials in `crud-carniceria/.env`
- Ensure database `TEST1` exists

**Frontend can't connect to backend:**
- Verify backend is running on port 8080
- Check CORS configuration in `crud-carniceria/middleware/security.go`
- Verify API URL in `carniceria-frontend/src/environments/environment.development.ts`

## Additional Documentation

- **Backend API Reference**: `crud-carniceria/API_REFERENCE.md` - Complete endpoint documentation
- **Backend Security**: `crud-carniceria/SECURITY.md` - Security measures and best practices
- **Backend Development**: `crud-carniceria/CLAUDE.md` - Detailed backend architecture
- **User Guide**: `COMO_USAR_LA_APLICACION.txt` - Spanish user guide for running the app

## Production Deployment Checklist

**Backend:**
- [ ] Generate secure JWT_SECRET: `openssl rand -hex 64`
- [ ] Set `GIN_MODE=release`
- [ ] Configure production database credentials
- [ ] Update `CORS_ORIGIN` to production frontend URL
- [ ] Enable HTTPS
- [ ] Uncomment HSTS header in `middleware/security.go`
- [ ] Configure firewall rules for database access
- [ ] Set up automated database backups
- [ ] Implement application logging to files

**Frontend:**
- [ ] Build for production: `ng build`
- [ ] Update `environment.ts` with production API URL
- [ ] Configure CDN for static assets
- [ ] Enable HTTPS
- [ ] Set up error tracking (e.g., Sentry)
