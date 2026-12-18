#!/bin/bash
set -e

echo "Building WASM piano demo..."

# Create output directories
mkdir -p web/dist/assets/ir

# Build WASM
echo "Compiling Go to WASM..."
GOOS=js GOARCH=wasm go build -tags pianoweb -o web/dist/piano.wasm ./cmd/piano-wasm

# Copy WASM runtime
echo "Copying wasm_exec.js..."
GOROOT=$(go env GOROOT)
if [ -f "$GOROOT/lib/wasm/wasm_exec.js" ]; then
	cp "$GOROOT/lib/wasm/wasm_exec.js" web/
elif [ -f "$GOROOT/misc/wasm/wasm_exec.js" ]; then
	cp "$GOROOT/misc/wasm/wasm_exec.js" web/
else
	echo "Error: wasm_exec.js not found in GOROOT"
	exit 1
fi

# Keep the original gzip bytes under an opaque extension. The player decodes
# gzip itself, even on hosts that transparently decompress .gz responses.
mkdir -p web/dist/banks
for sound in steinway yamaha-c3 salamander kawai-grand meta-upright rhodes; do
    cp "internal/compact/$sound.bin.gz" "web/dist/banks/compact-$sound.bank"
    for model in modal dwg; do
        case "$sound" in
            steinway) src="internal/physicalfit/$model.json.gz" ;;
            salamander|rhodes) src="internal/physicalfit/$model-$sound.json.gz" ;;
            *) src="scripts/steinway-physical/full-range/banks/$model-$sound.json.gz" ;;
        esac
        if [ "$model-$sound" = modal-rhodes ]; then
            src=scripts/struck-study/rhodes.json.gz
        fi
        cp "$src" "web/dist/banks/$model-$sound.bank"
    done
done

for sound in steinway yamaha-c3 salamander kawai-grand meta-upright rhodes-mk2; do
    cp "internal/hybrid/$sound.bank" "web/dist/banks/dwg-hybrid-$sound.bank"
done
cp internal/measured/rhodes-mk2.json.gz web/dist/banks/modal-rhodes-mk2.bank
cp internal/measured/wurlitzer.json.gz web/dist/banks/modal-wurlitzer.bank
cp internal/compact/wurlitzer.bin.gz web/dist/banks/compact-wurlitzer.bank

# Copy assets
echo "Copying assets..."
if [ -d "assets/ir" ]; then
	cp -r assets/ir/* web/dist/assets/ir/ 2>/dev/null || true
fi

echo "Build complete! Files in web/dist/"
echo "Run: python3 -m http.server -d web 8080"
