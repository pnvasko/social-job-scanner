#!/bin/bash

set -euo pipefail

LLAMA_TAG="${LLAMA_TAG:-master}"          # pin a release tag here, e.g. b4589
PREFIX="${PREFIX:-$HOME/.local}"          # llama-server etc. land in $PREFIX/bin
SRC_DIR="$(mktemp -d)/llama.cpp"


echo "install llama.cpp ($LLAMA_TAG) -> $PREFIX"

git clone --depth 1 -b "$LLAMA_TAG" https://github.com/ggml-org/llama.cpp "$SRC_DIR"

cmake -S "$SRC_DIR" -B "$SRC_DIR/build" \
  -DCMAKE_BUILD_TYPE=Release \
  -DGGML_NATIVE=ON \
  -DBUILD_SHARED_LIBS=OFF
cmake --build "$SRC_DIR/build" --config Release -j
cmake --install "$SRC_DIR/build" --prefix "$PREFIX"

rm -rf "$(dirname "$SRC_DIR")"

echo "complete: $("$PREFIX/bin/llama-server" --version 2>&1 | head -1)"
