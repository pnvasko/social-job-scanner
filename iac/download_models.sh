#!/bin/bash

set -euo pipefail

# CPU
hf download unsloth/Qwen3.5-2B-GGUF Qwen3.5-2B-Q4_K_M.gguf --local-dir ./data/models

# GPU
# hf download unsloth/Qwen3.5-9B-GGUF Qwen3.5-9B-Q5_K_M.gguf  --local-dir ./data/models/qwen_3_5_9b
hf download unsloth/Qwen3.5-9B-GGUF --include "Qwen3.5-9B-UD-Q5_K_XL.gguf" "mmproj-F16.gguf" --local-dir ./data/models/qwen_3_5_9b