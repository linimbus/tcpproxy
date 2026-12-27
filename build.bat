@echo off
setlocal enabledelayedexpansion

REM Configuration
set "DIR=%~dp0"
if "%1"=="" (
    set "VERSION=dev"
    shift
) else (
    set "VERSION=%1"
    shift
)

echo ========================================
echo Building tcpproxy for multiple platforms
echo Version: !VERSION!
echo ========================================
echo.

if not exist "dist" mkdir dist

REM Platform 1: Windows AMD64
echo [+] Building: windows-amd64
go build -trimpath -ldflags="-s -w" -o temp_staging_windows_amd64\tcpproxy.exe . || goto :cleanup
if exist "config.example.json" copy /y "config.example.json" "temp_staging_windows_amd64\\" >nul 2>&1
if exist "skill.md" copy /y "skill.md" "temp_staging_windows_amd64\\" >nul 2>&1
powershell -NoProfile -ExecutionPolicy Bypass -Command "& { Compress-Archive -Path 'temp_staging_windows_amd64\*' -DestinationPath 'dist\tcpproxy-windows-amd64-!VERSION!.zip' -Force }" 2>nul
if exist "dist\tcpproxy-windows-amd64-!VERSION!.zip" (
    echo [DONE] Created: tcpproxy-windows-amd64-!VERSION!.zip
)

REM Platform 2: Windows ARM64
echo [+] Building: windows-arm64
go build -trimpath -ldflags="-s -w" -o temp_staging_windows_arm64\tcpproxy.exe . || goto :cleanup
if exist "config.example.json" copy /y "config.example.json" "temp_staging_windows_arm64\\" >nul 2>&1
if exist "skill.md" copy /y "skill.md" "temp_staging_windows_arm64\\" >nul 2>&1
powershell -NoProfile -ExecutionPolicy Bypass -Command "& { Compress-Archive -Path 'temp_staging_windows_arm64\*' -DestinationPath 'dist\tcpproxy-windows-arm64-!VERSION!.zip' -Force }" 2>nul
if exist "dist\tcpproxy-windows-arm64-!VERSION!.zip" (
    echo [DONE] Created: tcpproxy-windows-arm64-!VERSION!.zip
)

REM Platform 3: Linux AMD64
echo [+] Building: linux-amd64
go build -trimpath -ldflags="-s -w" -o temp_staging_linux_amd64\tcpproxy.exe . || goto :cleanup
if exist "config.example.json" copy /y "config.example.json" "temp_staging_linux_amd64\\" >nul 2>&1
if exist "skill.md" copy /y "skill.md" "temp_staging_linux_amd64\\" >nul 2>&1
powershell -NoProfile -ExecutionPolicy Bypass -Command "& { Compress-Archive -Path 'temp_staging_linux_amd64\*' -DestinationPath 'dist\tcpproxy-linux-amd64-!VERSION!.zip' -Force }" 2>nul
if exist "dist\tcpproxy-linux-amd64-!VERSION!.zip" (
    echo [DONE] Created: tcpproxy-linux-amd64-!VERSION!.zip
)

REM Platform 4: Darwin ARM64 (macOS)
echo [+] Building: darwin-arm64
go build -trimpath -ldflags="-s -w" -o temp_staging_darwin_arm64\tcpproxy.exe . || goto :cleanup
if exist "config.example.json" copy /y "config.example.json" "temp_staging_darwin_arm64\\" >nul 2>&1
if exist "skill.md" copy /y "skill.md" "temp_staging_darwin_arm64\\" >nul 2>&1
powershell -NoProfile -ExecutionPolicy Bypass -Command "& { Compress-Archive -Path 'temp_staging_darwin_arm64\*' -DestinationPath 'dist\tcpproxy-darwin-arm64-!VERSION!.zip' -Force }" 2>nul
if exist "dist\tcpproxy-darwin-arm64-!VERSION!.zip" (
    echo [DONE] Created: tcpproxy-darwin-arm64-!VERSION!.zip
)

REM Clean up all staging directories
goto :done

:cleanup
echo.
echo ========================================
echo Build failed!
echo ========================================
endlocal
exit /b 1

:done
echo.
echo ========================================
echo Build completed successfully!
echo Output packages are in the 'dist' directory
echo ========================================
endlocal
