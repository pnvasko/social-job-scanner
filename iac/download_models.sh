#!/bin/bash

set -euo pipefail

hf download unsloth/Qwen3.5-2B-GGUF Qwen3.5-2B-Q4_K_M.gguf --local-dir ./data/models
