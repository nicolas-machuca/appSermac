@echo off
echo ===============================================
echo   SISTEMA DE GESTION - CARNICERIA
echo ===============================================
echo.
echo Iniciando Backend (Go - Puerto 8080)...
echo.

REM Abrir nueva ventana para el Backend
start "Backend - Go Server" cmd /k "cd /d C:\Users\nicol\Desktop\crud-carniceria && echo. && echo ========================================== && echo   BACKEND - GO SERVER (Puerto 8080) && echo ========================================== && echo. && go run main.go"

echo Esperando 3 segundos para que inicie el backend...
timeout /t 3 /nobreak >nul

echo.
echo Iniciando Frontend (Angular - Puerto 4200)...
echo.

REM Abrir nueva ventana para el Frontend
start "Frontend - Angular" cmd /k "cd /d C:\Users\nicol\Desktop\carniceria-frontend && echo. && echo ========================================== && echo   FRONTEND - ANGULAR (Puerto 4200) && echo ========================================== && echo. && npm start"

echo.
echo ========================================
echo   APLICACION INICIADA!
echo ========================================
echo.
echo Backend:  http://localhost:8080
echo Frontend: http://localhost:4200
echo.
echo Presiona cualquier tecla para abrir el navegador...
pause >nul

REM Abrir navegador
start http://localhost:4200

echo.
echo Para detener los servicios, cierra las ventanas de CMD
echo que se abrieron (Backend y Frontend).
echo.
pause
