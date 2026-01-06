# Medidas de Seguridad Implementadas

Este documento describe todas las medidas de seguridad implementadas en la API REST.

---

## Autenticación y Autorización

### JWT (JSON Web Tokens)

- **Implementación:** `middleware/auth.go`, `controllers/auth.go`
- **Duración:** 24 horas
- **Algoritmo:** HS256 (HMAC-SHA256)
- **Secret:** Configurable vía variable de entorno `JWT_SECRET`

**Claims incluidos:**
- `id_usuario` - ID del usuario
- `username` - Nombre de usuario
- `rol` - Rol del usuario (ADMIN, VENDEDOR, CAJERO)
- `id_sucursal` - Sucursal asignada
- `exp` - Timestamp de expiración
- `iat` - Timestamp de emisión

### RBAC (Control de Acceso Basado en Roles)

- **Middleware:** `middleware/auth.go:RequireRole()`
- **Roles:** ADMIN, VENDEDOR, CAJERO

**Protección implementada:**
- Todas las rutas requieren autenticación (excepto `/auth/login`)
- Operaciones sensibles restringidas por rol
- Usuarios solo pueden acceder a su nivel de permisos

---

## Protección de Rutas

### Rutas Públicas
- `POST /auth/login` - Login (con rate limiting estricto)

### Rutas Protegidas - Autenticación Requerida
Todas las demás rutas requieren token JWT válido.

### Protección por Rol

| Operación | Permiso Requerido |
|-----------|-------------------|
| Gestión de usuarios | Solo ADMIN |
| Creación de sucursales | Solo ADMIN |
| Creación de productos | Solo ADMIN |
| Eliminación de recursos | Solo ADMIN |
| Reportes | Solo ADMIN |
| Ventas | ADMIN, VENDEDOR, CAJERO |
| Abonos | ADMIN, CAJERO |
| Consultas (GET) | Todos autenticados |

---

## Rate Limiting

**Implementación:** `middleware/security.go`

### Límites por IP

1. **General (toda la API)**
   - 100 peticiones/minuto por IP
   - Protege contra abuso general

2. **Login (/auth/login)**
   - 5 intentos/minuto por IP
   - Protección anti brute-force de contraseñas

**Respuesta cuando se excede:**
- HTTP 429 Too Many Requests
- El cliente debe esperar antes de reintentar

---

## CORS (Cross-Origin Resource Sharing)

**Implementación:** `middleware/security.go:SetupCORS()`

**Configuración:**
- **Origen permitido:** Configurable vía `CORS_ORIGIN` (default: `http://localhost:4200`)
- **Métodos permitidos:** GET, POST, PUT, DELETE, OPTIONS
- **Headers permitidos:** Origin, Content-Type, Authorization, Accept
- **Credentials:** Permitidos
- **Cache:** 12 horas

---

## Security Headers

**Implementación:** `middleware/security.go:SecurityHeaders()`

Headers HTTP de seguridad aplicados a todas las respuestas:

| Header | Valor | Protección |
|--------|-------|------------|
| `X-Frame-Options` | DENY | Previene clickjacking |
| `X-Content-Type-Options` | nosniff | Previene MIME-sniffing |
| `X-XSS-Protection` | 1; mode=block | Protección XSS en navegadores antiguos |
| `Referrer-Policy` | strict-origin-when-cross-origin | Control de información de referrer |
| `Content-Security-Policy` | default-src 'self' | Política de contenido básica |
| `Strict-Transport-Security` | (comentado) | HSTS - Habilitar en producción con HTTPS |

---

## Protección DoS

### Request Size Limit

**Implementación:** `middleware/security.go:RequestSizeLimit()`

- **Tamaño máximo:** 10MB por petición
- **Respuesta:** HTTP 413 Request Entity Too Large
- **Previene:** Ataques de denegación de servicio por peticiones enormes

---

## Protección SQL Injection

**Implementación:** Todos los controllers (`controllers/*.go`)

**Método:** Queries parametrizadas (prepared statements)

Todos los queries SQL usan parámetros posicionales (`$1`, `$2`, etc.):

```go
// SEGURO
query := "SELECT * FROM productos WHERE id_producto = $1"
db.QueryRow(query, id)

// INSEGURO (NO se usa en el código)
query := fmt.Sprintf("SELECT * FROM productos WHERE id_producto = %d", id)
```

**Validación:** 99 instancias de parámetros posicionales encontradas, 0 concatenaciones de strings en queries.

---

## Password Hashing

**Implementación:** `controllers/auth.go`, `controllers/usuarios.go`

- **Algoritmo:** bcrypt
- **Trabajo:** Factor de costo por defecto de bcrypt
- **Comparación segura:** `bcrypt.CompareHashAndPassword()`

**Nunca se almacenan contraseñas en texto plano.**

---

## Variables de Entorno

**Implementación:** `config/database.go`, `.env.example`

**Credenciales sensibles en variables de entorno:**
- `DB_HOST` - Host de base de datos
- `DB_PORT` - Puerto de base de datos
- `DB_USER` - Usuario de base de datos
- `DB_PASSWORD` - **Contraseña de base de datos**
- `DB_NAME` - Nombre de base de datos
- `JWT_SECRET` - **Clave secreta para JWT**
- `CORS_ORIGIN` - Origen permitido para CORS

**Protección:**
- Archivo `.env` en `.gitignore`
- `.env.example` con valores de ejemplo (sin credenciales reales)
- Valores por defecto solo para desarrollo

---

## Configuración del Pool de Conexiones

**Implementación:** `config/database.go:ConnectDatabase()`

```go
DB.SetMaxOpenConns(25)        // Máximo 25 conexiones simultáneas
DB.SetMaxIdleConns(5)         // Máximo 5 conexiones en reposo
DB.SetConnMaxLifetime(5min)   // 5 minutos de vida máxima
```

**Beneficios:**
- Previene agotamiento de conexiones
- Mejor rendimiento
- Protección contra resource exhaustion

---

## Validación de Datos

**Implementación:** Todos los controllers

### Validaciones aplicadas:

1. **Binding JSON:** `c.ShouldBindJSON()` - Valida estructura
2. **Campos requeridos:** Verificación explícita de campos críticos
3. **Tipos de datos:** Validación de rangos (ej: precios no negativos)
4. **Existencia de recursos:** Verificación de FKs antes de insertar

---

## Logging y Auditoría

**Implementación:** `main.go`

- Modo debug/release configurable (`GIN_MODE`)
- Logs de conexión a BD con host y nombre
- Warnings cuando `.env` no existe

---

## Checklist de Seguridad para Producción

Antes de desplegar en producción, asegúrate de:

- [ ] Cambiar `JWT_SECRET` por un valor aleatorio fuerte
- [ ] Configurar `GIN_MODE=release`
- [ ] Usar contraseña fuerte en `DB_PASSWORD`
- [ ] Configurar `CORS_ORIGIN` con la URL real del frontend
- [ ] Habilitar HTTPS en el servidor
- [ ] Descomentar header `Strict-Transport-Security` en `middleware/security.go`
- [ ] Configurar firewall para restringir acceso a la base de datos
- [ ] Implementar backup automático de la base de datos
- [ ] Revisar y ajustar límites de rate limiting según tráfico esperado
- [ ] Configurar logging a archivo en producción
- [ ] Implementar monitoreo de errores y alertas
- [ ] Considerar implementar refresh tokens para JWT
- [ ] Revisar y actualizar dependencias regularmente

---

## Vulnerabilidades Mitigadas

| Vulnerabilidad | Mitigación |
|----------------|------------|
| SQL Injection | Queries parametrizadas |
| XSS | Security headers, validación de entrada |
| CSRF | CORS configurado, tokens en header |
| Clickjacking | X-Frame-Options: DENY |
| Brute Force | Rate limiting en login |
| DoS | Request size limit, rate limiting general |
| Session Hijacking | JWT con expiración, HTTPS (en prod) |
| Privilege Escalation | RBAC, validación de roles |
| Information Disclosure | Errores genéricos, sin stack traces |
| Credential Exposure | Variables de entorno, .gitignore |

---

## Recomendaciones Adicionales

### Para un entorno de alta seguridad:

1. **Refresh Tokens:** Implementar sistema de refresh tokens (JWT de corta duración + refresh token de larga duración)

2. **Auditoría:** Tabla de logs de auditoría para rastrear operaciones críticas

3. **2FA:** Autenticación de dos factores para usuarios ADMIN

4. **IP Whitelisting:** Restringir acceso de usuarios ADMIN a IPs conocidas

5. **Encriptación de datos sensibles:** Encriptar campos sensibles en la base de datos

6. **WAF:** Usar un Web Application Firewall

7. **Monitoring:** Implementar sistema de monitoreo y alertas en tiempo real

8. **Penetration Testing:** Realizar pruebas de penetración regularmente

---

## Contacto

Para reportar vulnerabilidades de seguridad, contactar al equipo de desarrollo.

**NO publicar vulnerabilidades en issues públicos.**
