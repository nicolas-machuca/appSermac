# Gestión de Usuarios - Guía de Solución de Problemas

## Problema Identificado

### Descripción
Los usuarios del sistema no podían iniciar sesión debido a un desajuste entre cómo se almacenaban las contraseñas en la base de datos y cómo el sistema las validaba.

### Causa Raíz
El archivo `seed_data.sql` original insertaba contraseñas **en texto plano** en la columna `password_hash`:

```sql
-- ❌ INCORRECTO (versión antigua)
INSERT INTO usuarios (id_sucursal, username, password_hash, nombre, rol, activo) VALUES
(1, 'admin.matriz', 'admin123', 'Carlos Administrador', 'ADMIN', true);
```

Sin embargo, el código de autenticación en `controllers/auth.go` esperaba que las contraseñas estuvieran **hasheadas con bcrypt**:

```go
// El login compara usando bcrypt
err = bcrypt.CompareHashAndPassword([]byte(usuario.PasswordHash), []byte(loginReq.Password))
```

Cuando un usuario intentaba hacer login con la contraseña `admin123`:
- El sistema hasheaba la contraseña ingresada: `admin123` → `$2a$10$...`
- Intentaba compararla con el texto plano en la DB: `admin123`
- bcrypt fallaba porque `admin123` no es un hash bcrypt válido

## Solución Implementada

### 1. Actualización de `seed_data.sql`
El archivo ahora inserta contraseñas correctamente hasheadas:

```sql
-- ✓ CORRECTO (versión actualizada)
INSERT INTO usuarios (id_sucursal, username, password_hash, nombre, rol, activo) VALUES
(1, 'admin.matriz', '$2a$10$B4KniNf5pRjyZekC4POxfuq.sBbFQhdCfXjLd0o95n6l1obwGjMve', 'Carlos Administrador', 'ADMIN', true);
```

### 2. Scripts de Utilidad Creados

#### `create_valid_users.go`
Crea usuarios de prueba con contraseñas correctamente hasheadas:
```bash
go run create_valid_users.go
```

#### `check_users.go`
Lista todos los usuarios en la base de datos:
```bash
go run check_users.go
```

#### `quick_check.go`
Verifica si las contraseñas están hasheadas correctamente:
```bash
go run quick_check.go
```

#### `generate_hashes.go`
Genera hashes bcrypt para nuevas contraseñas:
```bash
go run generate_hashes.go
```

#### `user_manager.go`
Herramienta interactiva completa para gestión de usuarios:
```bash
go run user_manager.go
```

## Credenciales Actuales del Sistema

### Usuarios de Prueba Disponibles

| Username      | Password       | Rol       | Descripción                |
|---------------|----------------|-----------|----------------------------|
| admin         | [tu password]  | ADMIN     | Usuario creado manualmente |
| admin.matriz  | admin123       | ADMIN     | Administrador de prueba    |
| vendedor1     | vendedor123    | VENDEDOR  | Vendedor de prueba         |
| encargado1    | encargado123   | ENCARGADO | Encargado de prueba        |

## Roles Permitidos

El sistema tiene un constraint en la base de datos que **solo permite estos roles**:
- `ADMIN` - Acceso completo al sistema
- `VENDEDOR` - Gestión de ventas y productos
- `ENCARGADO` - Gestión de inventario y reportes

**Nota**: El rol `CAJERO` mencionado en documentación antigua ya no es válido.

## Cómo Crear Nuevos Usuarios

### Opción 1: Desde el Backend (API)
```bash
POST /usuarios
Content-Type: application/json
Authorization: Bearer <token>

{
  "id_sucursal": 1,
  "username": "nuevo.usuario",
  "password_hash": "password123",  // El backend lo hasheará automáticamente
  "nombre": "Usuario Nuevo",
  "rol": "VENDEDOR",
  "activo": true
}
```

**Importante**: Cuando creas un usuario vía API (usando `CreateUsuario` en `controllers/usuarios.go`), el backend automáticamente hashea la contraseña con bcrypt antes de guardarla.

### Opción 2: Usando el Script de Utilidad
```bash
go run user_manager.go
# Selecciona opción 4: Create new user
```

### Opción 3: Directamente en SQL (NO RECOMENDADO)
Si necesitas crear un usuario directamente en la base de datos, **debes hashear la contraseña primero**:

1. Genera el hash con el script:
```bash
go run generate_hashes.go
```

2. Usa el hash generado en tu INSERT:
```sql
INSERT INTO usuarios (id_sucursal, username, password_hash, nombre, rol, activo)
VALUES (1, 'nuevo.usuario', '$2a$10$...', 'Usuario Nuevo', 'VENDEDOR', true);
```

## Verificación del Sistema

### Comprobar que un Usuario Puede Iniciar Sesión

1. **Verifica que el usuario existe**:
```bash
go run check_users.go
```

2. **Verifica que la contraseña está hasheada**:
```bash
go run quick_check.go
```

3. **Prueba el login desde el frontend o con curl**:
```bash
curl -X POST http://localhost:8080/auth/login \
  -H "Content-Type: application/json" \
  -d '{"username":"admin.matriz","password":"admin123"}'
```

## Troubleshooting

### Problema: "Invalid credentials" aunque la contraseña es correcta

**Causa**: La contraseña en la base de datos está en texto plano, no hasheada.

**Solución**:
```bash
go run user_manager.go
# Opción 3: Fix password hash for user
# Ingresa el username y sigue las instrucciones
```

### Problema: "User account is inactive"

**Causa**: El campo `activo` del usuario está en `false`.

**Solución**:
```sql
UPDATE usuarios SET activo = true WHERE username = 'usuario';
```

### Problema: Error al crear usuario - "violates check constraint usuarios_rol_check"

**Causa**: Estás intentando usar un rol no permitido (ej: `CAJERO`).

**Solución**: Usa solo roles permitidos: `ADMIN`, `VENDEDOR`, o `ENCARGADO`.

### Problema: Error al crear usuario - "violates foreign key constraint usuarios_id_sucursal_fkey"

**Causa**: El `id_sucursal` que estás usando no existe en la tabla `sucursales`.

**Solución**:
```bash
go run check_branches.go  # Ver sucursales disponibles
```
Usa un ID de sucursal que exista (actualmente solo existe ID: 1).

## Mejores Prácticas

### Para Desarrollo
- ✅ Usa `go run create_valid_users.go` para crear usuarios de prueba
- ✅ Usa el endpoint `/usuarios` del API para crear usuarios programáticamente
- ✅ Las contraseñas se hashean automáticamente en el backend

### Para Producción
- ✅ Cambia el `JWT_SECRET` en `.env` a un valor aleatorio seguro
- ✅ Usa contraseñas fuertes (mínimo 12 caracteres, combinación de letras, números y símbolos)
- ✅ Elimina o deshabilita usuarios de prueba
- ✅ Implementa una política de rotación de contraseñas
- ✅ Habilita logs de auditoría para cambios de usuarios

### Para Base de Datos
- ✅ **NUNCA** insertes contraseñas en texto plano en la base de datos
- ✅ Si necesitas ejecutar SQL manual, hashea primero con `generate_hashes.go`
- ✅ Verifica los hashes después de insertar con `quick_check.go`

## Comandos Rápidos de Referencia

```bash
# Listar usuarios
go run check_users.go

# Verificar hashes de contraseñas
go run quick_check.go

# Crear usuarios de prueba
go run create_valid_users.go

# Gestión interactiva completa
go run user_manager.go

# Generar hash para una contraseña
go run generate_hashes.go

# Verificar sucursales disponibles
go run check_branches.go
```

## Resumen del Fix

El problema raíz era que las contraseñas se almacenaban en texto plano pero el código esperaba hashes bcrypt. La solución consistió en:

1. ✅ Actualizar `seed_data.sql` con contraseñas hasheadas
2. ✅ Crear scripts de utilidad para gestión de usuarios
3. ✅ Documentar el proceso correcto de creación de usuarios
4. ✅ Identificar constraintsdel sistema (roles permitidos, sucursales existentes)

Con estos cambios, el sistema de autenticación ahora funciona correctamente y es seguro.
