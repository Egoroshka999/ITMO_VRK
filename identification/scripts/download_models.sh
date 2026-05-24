#!/usr/bin/env bash
set -euo pipefail

MODEL_DIR="${MODEL_DIR:-./models}"
TARGET_DIR="${MODEL_DIR}/models"
ARCHIVE="${TARGET_DIR}/buffalo_l.zip"

mkdir -p "${TARGET_DIR}"

curl -fL \
  "https://github.com/deepinsight/insightface/releases/download/v0.7/buffalo_l.zip" \
  -o "${ARCHIVE}"

if command -v unzip >/dev/null 2>&1; then
  unzip -o "${ARCHIVE}" -d "${TARGET_DIR}"
else
  echo "unzip command not found. Please extract ${ARCHIVE} to ${TARGET_DIR} manually."
fi

echo "InsightFace buffalo_l model is ready in ${TARGET_DIR}"
