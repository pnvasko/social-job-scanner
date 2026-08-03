#!/bin/bash

set -euo pipefail

LLAMA_TAG="${LLAMA_TAG:-master}"          # pin a release tag here, e.g. b4589
PREFIX="${PREFIX:-$HOME/.local}"          # llama-server etc. land in $PREFIX/bin
CUDA="${CUDA:-auto}"                       # on | off | auto (auto = CUDA if nvcc is found)
BUILD_JOBS="${BUILD_JOBS:-6}"          # Keep low to avoid system freezes
CUDA_ARCH="${CUDA_ARCH:-86}"           # RTX 3060 = compute capability 8.6

WORK_DIR="$(mktemp -d)"
SRC_DIR="$WORK_DIR/llama.cpp"
BUILD_DIR="$SRC_DIR/build"

cleanup() {
  rm -rf "$WORK_DIR"
}

trap cleanup EXIT

case "$CUDA" in
  on)
    if ! command -v nvcc >/dev/null 2>&1; then
      echo "error: CUDA=on, but nvcc was not found" >&2
      echo "Install the CUDA toolkit or use CUDA=off." >&2
      exit 1
    fi
    ENABLE_CUDA=1
    ;;

  off)
    ENABLE_CUDA=0
    ;;

  auto)
    if command -v nvcc >/dev/null 2>&1; then
      ENABLE_CUDA=1
      echo "nvcc found: enabling the CUDA backend"
    else
      ENABLE_CUDA=0
      echo "nvcc not found: building CPU-only"
    fi
    ;;

  *)
    echo "error: CUDA must be one of: on | off | auto" >&2
    exit 1
    ;;
esac

if ! [[ "$BUILD_JOBS" =~ ^[1-9][0-9]*$ ]]; then
  echo "error: BUILD_JOBS must be a positive integer" >&2
  exit 1
fi

echo "install llama.cpp ($LLAMA_TAG) -> $PREFIX"

git clone --depth 1 -b "$LLAMA_TAG" https://github.com/ggml-org/llama.cpp "$SRC_DIR"

cmake_args=(
  -S "$SRC_DIR"
  -B "$BUILD_DIR"
  -DCMAKE_BUILD_TYPE=Release
  -DCMAKE_INSTALL_PREFIX="$PREFIX"
  -DGGML_NATIVE=ON
  -DBUILD_SHARED_LIBS=OFF
  -DLLAMA_BUILD_TESTS=OFF
  -DLLAMA_BUILD_EXAMPLES=OFF
  -DLLAMA_BUILD_SERVER=ON
)

if (( ENABLE_CUDA )); then
  echo "  CUDA:     enabled"
  echo "  CUDA arch: $CUDA_ARCH"

  cmake_args+=(
    -DGGML_CUDA=ON
    "-DCMAKE_CUDA_ARCHITECTURES=${CUDA_ARCH}"
  )
else
  echo "  CUDA:     disabled"
  cmake_args+=(
    -DGGML_CUDA=OFF
  )
fi

cmake "${cmake_args[@]}"

# Build only llama-server and limit parallel compiler processes.
cmake --build "$BUILD_DIR" \
  --config Release \
  --target llama-server \
  --parallel "$BUILD_JOBS"

SERVER="$PREFIX/bin/llama-server"

# Install only the server binary. A full `cmake --install` fails here because it
# also installs other tools (e.g. batched-bench) that we deliberately did not
# build, so their artifacts are missing. The binary is statically linked
# (BUILD_SHARED_LIBS=OFF), so copying it alone is sufficient.
mkdir -p "$PREFIX/bin"
install -m 0755 "$BUILD_DIR/bin/llama-server" "$SERVER"

if [[ ! -x "$SERVER" ]]; then
  echo "error: llama-server was not installed at $SERVER" >&2
  exit 1
fi

rm -rf "$(dirname "$SRC_DIR")"

echo
echo "Installed successfully:"
"$SERVER" --version 2>&1 | head -n 1 || true

echo
echo "GPU devices visible to llama-server:"
"$SERVER" --list-devices 2>&1 | sed 's/^/  /'
