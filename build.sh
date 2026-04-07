#!/bin/bash

echo "========================================"
echo "Building claude-nvidia-proxy"
echo "========================================"
echo ""

# Build optimized binary
echo "[1/2] Building optimized binary..."
go build -trimpath -ldflags "-s -w -buildid=" -o proxy.exe ./cmd/proxy/main.go
if [ $? -ne 0 ]; then
    echo "Build failed!"
    exit 1
fi
echo "Build successful!"
echo ""
echo "Binary size:"
ls -lh proxy.exe
echo ""

# Check if UPX is available
if command -v upx &> /dev/null; then
    echo "[2/2] Compressing with UPX..."
    upx --best --lzma proxy.exe
    echo ""
    echo "Final compressed size:"
    ls -lh proxy.exe
else
    echo "[2/2] UPX not found - skipping compression"
    echo ""
    echo "To install UPX:"
    echo "  Ubuntu/Debian: sudo apt install upx"
    echo "  macOS: brew install upx"
    echo "  Or download from: https://upx.github.io/"
fi

echo ""
echo "========================================"
echo "Build complete!"
echo "========================================"
