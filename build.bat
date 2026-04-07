@echo off
echo ========================================
echo Building claude-nvidia-proxy
echo ========================================
echo.

REM Build optimized binary
echo [1/2] Building optimized binary...
go build -trimpath -ldflags "-s -w -buildid=" -o proxy.exe cmd/proxy/main.go
if errorlevel 1 (
    echo Build failed!
    exit /b 1
)
echo Build successful!
echo.
echo Binary size:
dir proxy.exe | findstr proxy.exe
echo.

REM Check if UPX is available
where upx >nul 2>&1
if %errorlevel% equ 0 (
    echo [2/2] Compressing with UPX...
    upx --best --lzma proxy.exe
    echo.
    echo Final compressed size:
    dir proxy.exe | findstr proxy.exe
) else (
    echo [2/2] UPX not found - skipping compression
    echo.
    echo To install UPX, download from: https://upx.github.io/
)

echo.
echo ========================================
echo Build complete!
echo ========================================
