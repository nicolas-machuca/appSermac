@echo off
REM ============================================================================
REM Script para ejecutar la migración 001_add_dual_unit_support.sql
REM ============================================================================

echo ========================================
echo MIGRACION: Sistema Dual Unit
echo ========================================
echo.

REM Variables de conexión (cambiar si es necesario)
set PGHOST=localhost
set PGPORT=5432
set PGUSER=postgres
set PGDATABASE=TEST1
set PGPASSWORD=1234

echo Verificando conexion a PostgreSQL...
echo.

REM Intentar varias ubicaciones comunes de psql.exe
set PSQL_PATH=""

REM PostgreSQL 16
if exist "C:\Program Files\PostgreSQL\16\bin\psql.exe" (
    set PSQL_PATH="C:\Program Files\PostgreSQL\16\bin\psql.exe"
)

REM PostgreSQL 15
if exist "C:\Program Files\PostgreSQL\15\bin\psql.exe" (
    set PSQL_PATH="C:\Program Files\PostgreSQL\15\bin\psql.exe"
)

REM PostgreSQL 14
if exist "C:\Program Files\PostgreSQL\14\bin\psql.exe" (
    set PSQL_PATH="C:\Program Files\PostgreSQL\14\bin\psql.exe"
)

REM PostgreSQL 13
if exist "C:\Program Files\PostgreSQL\13\bin\psql.exe" (
    set PSQL_PATH="C:\Program Files\PostgreSQL\13\bin\psql.exe"
)

REM PostgreSQL 12
if exist "C:\Program Files\PostgreSQL\12\bin\psql.exe" (
    set PSQL_PATH="C:\Program Files\PostgreSQL\12\bin\psql.exe"
)

if %PSQL_PATH%=="" (
    echo ERROR: No se encontro psql.exe en las ubicaciones comunes.
    echo.
    echo Por favor, ejecuta manualmente desde tu cliente SQL preferido:
    echo 1. Abre pgAdmin, DBeaver, o tu cliente SQL favorito
    echo 2. Conectate a la base de datos TEST1
    echo 3. Abre y ejecuta el archivo: 001_add_dual_unit_support.sql
    echo.
    pause
    exit /b 1
)

echo Usando psql en: %PSQL_PATH%
echo.

echo ========================================
echo IMPORTANTE: Esto va a modificar la base de datos
echo ========================================
echo Se agregaran las siguientes tablas/columnas:
echo - productos: +3 columnas (dual unit)
echo - inventario: +1 columna (cantidad_secundaria)
echo - movimientos_inventario: +2 columnas
echo - detalle_ventas: +1 columna (unidad_vendida)
echo - alertas_inventario: NUEVA TABLA
echo.
echo Presiona Ctrl+C para cancelar, o
pause

echo.
echo Ejecutando migracion...
echo.

%PSQL_PATH% -h %PGHOST% -p %PGPORT% -U %PGUSER% -d %PGDATABASE% -f 001_add_dual_unit_support.sql

if %ERRORLEVEL% EQU 0 (
    echo.
    echo ========================================
    echo MIGRACION EXITOSA!
    echo ========================================
    echo.
    echo La base de datos ha sido actualizada correctamente.
    echo Ahora puedes continuar con el backend y frontend.
    echo.
) else (
    echo.
    echo ========================================
    echo ERROR EN LA MIGRACION
    echo ========================================
    echo.
    echo Revisa los errores arriba. La transaccion fue revertida automaticamente.
    echo No se hicieron cambios en la base de datos.
    echo.
)

pause
