@echo off
set "PROJECT_ROOT=%~dp0.."
cd /d "%PROJECT_ROOT%"

echo ========================================================
echo    WINDOWS RESOURCE AND ICON GENERATOR (.syso)
echo ========================================================
echo.

where go-winres >nul 2>nul
if %ERRORLEVEL% neq 0 (
    echo [ERROR] go-winres.exe not found in PATH.
    echo Make sure that C:\Users\%USERNAME%\go\bin is in PATH.
    exit /b 1
)

echo [*] Generating .syso files for cmd\valhalla-crc...
go-winres make --in assets\winres.json --out cmd\valhalla-crc\rsrc
if %ERRORLEVEL% neq 0 (
    echo [ERROR] Failed to generate resources with go-winres.
    exit /b %ERRORLEVEL%
)

echo.
echo [DONE] rsrc_windows_*.syso files generated in cmd\valhalla-crc!
echo When running 'go build ./cmd/valhalla-crc', the executable gets the icon and metadata automatically.
