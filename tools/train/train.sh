#!/usr/bin/env bash
set -euo pipefail

HERE="$(cd "$(dirname "$0")" && pwd)"
DATA="${HOME}/Library/Application Support/task-app/training"
ADAPTERS="${HOME}/Library/Application Support/task-app/adapters"
MODEL="${TASK_APP_MODEL:-mlx-community/gemma-3-4b-it-4bit}"
VENV="${HERE}/.venv"

if [[ "$(uname -s)" != "Darwin" || "$(uname -m)" != "arm64" ]]; then
  echo "training is set up for Apple Silicon macOS" >&2
  exit 1
fi
if [[ ! -s "${DATA}/train.jsonl" ]]; then
  echo "missing ${DATA}/train.jsonl" >&2
  exit 1
fi

python3 -m venv "${VENV}"
"${VENV}/bin/pip" install -q -r "${HERE}/requirements.txt"
mkdir -p "${ADAPTERS}"
"${VENV}/bin/mlx_lm.lora" \
  --model "${MODEL}" \
  --train \
  --data "${DATA}" \
  --batch-size 1 \
  --iters 200 \
  --learning-rate 1e-4 \
  --adapter-path "${ADAPTERS}/current"
echo "adapter written to ${ADAPTERS}/current"
