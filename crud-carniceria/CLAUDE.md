# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

This is a **production-ready** Go-based REST API for a butcher shop (carniceria) management system, built with Gin web framework and PostgreSQL database using pgx driver.

**Security Status:** ✅ Full JWT authentication, RBAC, rate limiting, CORS, and security headers implemented.

## Quick Start

### Initial Setup

1. **Copy environment variables:**
```bash
cp .env.example .env
```

2. **Configure `.env` file** with your database credentials and JWT secret.

3. **Run the application:**
```bash
go run main.go
```
Server starts on port 8080 (or `PORT` from `.env`).

### Development Commands

#### Managing dependencies
```bash
go mod download      # Download dependencies
go mod tidy         # Clean up dependencies
```

#### Building
```bash
go build -o crud-carniceria.exe
```

#### Testing
```bash
go test ./...                    # Run all tests
go test -v ./...                # Verbose output
go test ./controllers           # Test specific package
```

## Architecture

### Project Structure
- `main.go` - Entry point; loads environment variables, initializes security middlewares, database, and starts Gin server
- `config/database.go` - Database connection management with environment variables; exports global `DB` variable
- `models/` - Data models (struct definitions with JSON tags)
- `controllers/` - Request handlers; business logic for CRUD operations
- `middleware/` - Security and authentication middlewares
  - `auth.go` - JWT authentication and RBAC (Role-Based Access Control)
  - `security.go` - CORS, security headers, rate limiting, request size limits
- `routes/routes.go` - Route definitions; maps HTTP endpoints to controllers with role-based protection
- `.env` - Environment variables (credentials, secrets) - **NOT in git**
- `.env.example` - Example environment configuration
- `API_REFERENCE.md` - Complete API documentation for frontend integration
- `SECURITY.md` - Security measures documentation

### Database Architecture
- **Database**: PostgreSQL (pgx/v5 driver with database/sql interface)
- **Connection**: Global `config.DB` variable used across controllers
- **Configuration**: Environment variables (`.env` file)
  - `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, `DB_NAME`
- **Connection Pool**: 25 max open connections, 5 max idle, 5min lifetime

### Data Flow
1. Request arrives at Gin router (routes/routes.go)
2. **Security middlewares** process request (CORS, headers, rate limiting, size limits)
3. **Authentication middleware** validates JWT token (if required by route)
4. **Authorization middleware** checks user role/permissions (if required by route)
5. Router directs to appropriate controller function
6. Controller binds JSON input to model struct
7. Controller executes SQL query using `config.DB` with **parameterized queries**
8. Controller returns JSON response

### Current Implementation Status

**✅ COMPLETE - Ready for Angular Frontend Development**

#### Authentication & Security
- **JWT Authentication**: Login, token generation, token validation
- **RBAC**: Role-Based Access Control (ADMIN, VENDEDOR, CAJERO)
- **Rate Limiting**: 100 req/min general, 5 req/min login
- **CORS**: Configured for Angular (localhost:4200)
- **Security Headers**: X-Frame-Options, CSP, XSS protection, etc.
- **Password Hashing**: bcrypt
- **Environment Variables**: All credentials in .env

#### CRUD Endpoints (All Protected)
- **Categorías**: Complete CRUD (ADMIN only for modifications)
- **Productos**: Complete CRUD with enriched data (JOIN categoría)
- **Sucursales**: Complete CRUD (ADMIN only for modifications)
- **Usuarios**: Complete CRUD (ADMIN only)
- **Clientes**: Complete CRUD with cuenta corriente
- **Medios de Pago**: Complete CRUD (ADMIN only for modifications)
- **Inventario**: Complete CRUD with stock by sucursal
- **Movimientos de Inventario**: Complete CRUD
- **Ventas**: Complete CRUD with transactional endpoint
- **Detalles de Venta**: Complete CRUD
- **Pagos de Venta**: Complete CRUD
- **Abonos**: Complete CRUD

#### Reports (ADMIN only)
- Ventas diarias (by fecha, sucursal)
- Inventario bajo stock mínimo
- Clientes deudores

### Key Patterns

#### Security Patterns
- **All routes protected**: Except `/auth/login`, all endpoints require valid JWT token
- **RBAC enforcement**: Routes protected by role using `middleware.RequireRole()`
- **SQL Injection protection**: All queries use parameterized statements ($1, $2, etc.)
- **Password security**: bcrypt hashing, never stored in plain text
- **Environment-based config**: Credentials in `.env`, never hardcoded

#### Data Patterns
- Controllers use `c.ShouldBindJSON()` for request binding
- SQL queries use positional parameters ($1, $2, etc.) - **ALWAYS**
- RETURNING clause retrieves auto-generated IDs
- JSON field names use snake_case to match database columns
- Timestamps (created_at, updated_at) auto-managed by database
- **Soft Delete**: DELETE operations set `activo = false` instead of physically removing records

#### Authentication Flow
1. User sends `POST /auth/login` with username/password
2. Server validates credentials and generates JWT token (24h expiration)
3. Client stores token and sends in `Authorization: Bearer <token>` header
4. `AuthMiddleware` validates token and extracts user data
5. `RequireRole` middleware checks user permissions for protected routes

### Important Notes
- **All database data is seed/test data** - Does not correspond to real production data. Data exists solely for testing purposes during development.
- **Frontend documentation**: See `API_REFERENCE.md` for complete Angular integration guide
- **Security documentation**: See `SECURITY.md` for all security measures implemented

### Environment Variables Required

Create `.env` file from `.env.example`:

```bash
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=your_password
DB_NAME=TEST1
JWT_SECRET=your_jwt_secret_here
CORS_ORIGIN=http://localhost:4200
PORT=8080
GIN_MODE=debug
```

**Production Checklist:**
- Change `JWT_SECRET` to cryptographically secure random string
- Set `GIN_MODE=release`
- Configure `CORS_ORIGIN` to frontend production URL
- Use strong database password
- Enable HTTPS and uncomment HSTS header in `middleware/security.go`
