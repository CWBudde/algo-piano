#!/bin/bash
set -eu
clang -fuse-ld="$(command -v wasm-ld)" --target=wasm32 -msimd128 -O3 -ffp-contract=off -nostdlib \
 -Wl,--no-entry,--export=advance,--import-memory,--strip-all,-z,stack-size=0 \
 scripts/web-modal/modal.c -o web/modal.wasm
