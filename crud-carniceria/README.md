# 🥩 CRUD Carnicería - REST API

Sistema de gestión para carnicerías desarrollado con Go, Gin Framework y PostgreSQL.

## 🚀 Estado del Proyecto

**✅ Backend Production-Ready** - Listo para integración con frontend Angular

### Características Implementadas

- ✅ JWT Authentication con expiración de 24h
- ✅ RBAC (Control de acceso basado en roles: ADMIN, VENDEDOR, CAJERO)
- ✅ Rate Limiting (anti brute-force y DoS)
- ✅ CORS configurado para Angular
- ✅ Security Headers (XSS, Clickjacking, CSP)
- ✅ SQL Injection Protection
- ✅ Password Hashing con bcrypt
- ✅ Variables de entorno para credenciales
- ✅ CRUD completo para todos los módulos
- ✅ Reportes y consultas avanzadas
- ✅ Transacciones de ventas completas

---

## 📋 Tabla de Contenidos

- [Requisitos](#-requisitos)
- [Instalación](#-instalación)
- [Configuración](#-configuración)
- [Uso](#-uso)
- [Estructura del Proyecto](#-estructura-del-proyecto)
- [API Reference](#-api-reference)
- [Seguridad](#-seguridad)
- [Testing](#-testing)
- [Despliegue](#-despliegue)

---

## 💻 Requisitos

- **Go**: 1.21 o superior
- **PostgreSQL**: 14 o superior
- **Git**: Para clonar el repositorio

---

## 🔧 Instalación

### 1. Clonar el repositorio

```bash
git clone <repository-url>
cd crud-carniceria
```

### 2. Instalar dependencias

```bash
go mod download
```

### 3. Configurar base de datos

Crear la base de datos PostgreSQL y ejecutar el script de schema (ver documentación de BD).

### 4. Configurar variables de entorno

```bash
cp .env.example .env
```

Editar `.env` con tus credenciales:

```env
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=tu_password
DB_NAME=TEST1
JWT_SECRET=tu_secret_seguro_aqui
CORS_ORIGIN=http://localhost:4200
PORT=8080
GIN_MODE=debug
```

**⚠️ IMPORTANTE:** Cambiar `JWT_SECRET` por un valor aleatorio seguro en producción.

### 5. Ejecutar la aplicación

```bash
go run main.go
```

El servidor iniciará en `http://localhost:8080`

---

## ⚙️ Configuración

### Variables de Entorno

| Variable | Descripción | Valor por Defecto |
|----------|-------------|-------------------|
| `DB_HOST` | Host de PostgreSQL | `localhost` |
| `DB_PORT` | Puerto de PostgreSQL | `5432` |
| `DB_USER` | Usuario de BD | `postgres` |
| `DB_PASSWORD` | Contraseña de BD | `1234` |
| `DB_NAME` | Nombre de la BD | `TEST1` |
| `JWT_SECRET` | Clave secreta para JWT | ⚠️ Cambiar en producción |
| `CORS_ORIGIN` | Origen permitido para CORS | `http://localhost:4200` |
| `PORT` | Puerto del servidor | `8080` |
| `GIN_MODE` | Modo de Gin (debug/release) | `debug` |

### Generar JWT Secret Seguro

```bash
openssl rand -hex 64
```

---

## 🎯 Uso

### Autenticación

**1. Login:**

```bash
curl -X POST http://localhost:8080/auth/login \
  -H "Content-Type: application/json" \
  -d '{"username":"admin.matriz","password":"admin123"}'
```

**Response:**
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

**2. Usar el token en peticiones:**

```bash
curl -X GET http://localhost:8080/productos \
  -H "Authorization: Bearer <tu_token_aqui>"
```

### Endpoints Principales

Consultar [`API_REFERENCE.md`](API_REFERENCE.md) para documentación completa.

**Ejemplos:**

- `GET /productos` - Listar productos
- `GET /ventas` - Listar ventas
- `GET /clientes/:id/cuenta-corriente` - Cuenta corriente de cliente
- `POST /ventas/completar` - Crear venta transaccional completa
- `GET /reportes/ventas-diarias?fecha=2025-01-01` - Reporte de ventas

---

## 📁 Estructura del Proyecto

```
crud-carniceria/
├── main.go                 # Entry point
├── go.mod                  # Dependencias
├── .env.example            # Plantilla de configuración
├── .gitignore              # Git ignore
├── README.md               # Este archivo
├── API_REFERENCE.md        # Documentación de API
├── SECURITY.md             # Documentación de seguridad
├── CLAUDE.md               # Guía para desarrollo
├── config/
│   └── database.go         # Conexión a BD
├── models/
│   ├── products.go         # Modelos de datos
│   ├── sales.go
│   ├── auth.go
│   └── ...
├── controllers/
│   ├── products.go         # Lógica de negocio
│   ├── sales.go
│   ├── auth.go
│   └── ...
├── middleware/
│   ├── auth.go             # JWT & RBAC
│   └── security.go         # CORS, headers, rate limiting
└── routes/
    └── routes.go           # Definición de rutas
```

---

## 📖 API Reference

### Documentación Completa

Ver [`API_REFERENCE.md`](API_REFERENCE.md) para:
- Todos los endpoints disponibles
- Ejemplos de requests/responses
- Códigos de error
- Matriz de permisos por rol
- Ejemplos de integración con Angular

### Roles y Permisos

| Rol | Permisos |
|-----|----------|
| **ADMIN** | Acceso total a todos los recursos |
| **VENDEDOR** | Ventas, clientes, inventario, consultas |
| **CAJERO** | Ventas, pagos, abonos, consultas |

---

## 🔒 Seguridad

### Medidas Implementadas

- ✅ **JWT Authentication** - Tokens con expiración de 24h
- ✅ **RBAC** - Control de acceso basado en roles
- ✅ **Rate Limiting** - 100 req/min general, 5 req/min login
- ✅ **CORS** - Cross-origin configurado
- ✅ **Security Headers** - X-Frame-Options, CSP, XSS Protection
- ✅ **SQL Injection Protection** - Queries parametrizadas
- ✅ **Password Hashing** - bcrypt
- ✅ **Request Size Limit** - Máximo 10MB
- ✅ **Environment Variables** - Credenciales fuera del código

### Documentación Completa

Ver [`SECURITY.md`](SECURITY.md) para detalles completos de seguridad.

---

## 🧪 Testing

### Ejecutar Tests

```bash
# Todos los tests
go test ./...

# Con salida verbose
go test -v ./...

# Test específico de un paquete
go test ./controllers

# Con coverage
go test -cover ./...
```

---

## 🚀 Despliegue

### Build de Producción

```bash
go build -o crud-carniceria.exe
```

### Checklist Pre-Producción

- [ ] Cambiar `JWT_SECRET` a valor aleatorio seguro
- [ ] Configurar `GIN_MODE=release`
- [ ] Usar contraseña fuerte en `DB_PASSWORD`
- [ ] Configurar `CORS_ORIGIN` con URL real del frontend
- [ ] Habilitar HTTPS
- [ ] Descomentar header `Strict-Transport-Security` en `middleware/security.go`
- [ ] Configurar firewall para restringir acceso a BD
- [ ] Implementar backup automático de BD
- [ ] Configurar logs a archivo
- [ ] Implementar monitoreo y alertas

---

## 📚 Documentación Adicional

- **[API_REFERENCE.md](API_REFERENCE.md)** - Documentación completa de la API para frontend
- **[SECURITY.md](SECURITY.md)** - Medidas de seguridad implementadas
- **[CLAUDE.md](CLAUDE.md)** - Guía de desarrollo y arquitectura

---

## 🛠️ Stack Tecnológico

- **Backend Framework:** [Gin](https://gin-gonic.com/) - HTTP web framework
- **Database:** [PostgreSQL](https://www.postgresql.org/) - Base de datos relacional
- **Database Driver:** [pgx/v5](https://github.com/jackc/pgx) - PostgreSQL driver
- **Authentication:** [JWT](https://github.com/golang-jwt/jwt) - JSON Web Tokens
- **Password Hashing:** [bcrypt](https://pkg.go.dev/golang.org/x/crypto/bcrypt)
- **CORS:** [gin-contrib/cors](https://github.com/gin-contrib/cors)
- **Rate Limiting:** [ulule/limiter](https://github.com/ulule/limiter)
- **Environment Variables:** [godotenv](https://github.com/joho/godotenv)

---

## 👥 Contribución

1. Fork el proyecto
2. Crear feature branch (`git checkout -b feature/nueva-funcionalidad`)
3. Commit cambios (`git commit -m 'Agregar nueva funcionalidad'`)
4. Push al branch (`git push origin feature/nueva-funcionalidad`)
5. Abrir Pull Request

---

## 📄 Licencia

Este proyecto es privado y de uso exclusivo para el cliente.

---

## 📧 Contacto

Para preguntas o soporte, contactar al equipo de desarrollo.

---

## ✨ Próximos Pasos

### Para el Desarrollador Frontend (Angular)

1. **Leer documentación:**
   - [`API_REFERENCE.md`](API_REFERENCE.md) - Guía completa de integración

2. **Configurar servicios Angular:**
   - AuthService (login, token, roles)
   - HttpInterceptor (agregar token automáticamente)
   - AuthGuard y RoleGuard para rutas

3. **Consumir endpoints:**
   - Base URL: `http://localhost:8080`
   - Token en header: `Authorization: Bearer <token>`

4. **Ejemplo de código Angular incluido en `API_REFERENCE.md`**

---

**🎉 Backend 100% Completo - Ready for Angular Integration!**
