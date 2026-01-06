@echo off
echo ===============================================
echo   DETENIENDO SERVICIOS
echo ===============================================
echo.

echo Buscando procesos en puerto 8080 (Backend)...
for /f "tokens=5" %%a in ('netstat -ano ^| findstr :8080 ^| findstr LISTENING') do (
    echo Deteniendo proceso %%a...
    taskkill /F /PID %%a >nul 2>&1
)

echo Buscando procesos en puerto 4200 (Frontend)...
for /f "tokens=5" %%a in ('netstat -ano ^| findstr :4200 ^| findstr LISTENING') do (
    echo Deteniendo proceso %%a...
    taskkill /F /PID %%a >nul 2>&1
)

echo.
echo ========================================
echo   SERVICIOS DETENIDOS
echo ========================================
echo.
pause
