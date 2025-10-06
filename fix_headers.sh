#!/bin/bash
set -euo pipefail

ROOT=~/My_projects/urus.city

echo "🔧 Fixing Go headers in $ROOT ..."

# 1. Убираем ";" после package
find "$ROOT" -type f -name "*.go" -exec sed -i -E 's/^(package [a-zA-Z0-9_]+);$/\1/' {} +

# 2. Убираем лишние пробелы после package (например "package m ")
find "$ROOT" -type f -name "*.go" -exec sed -i -E 's/^(package [a-zA-Z0-9_]+)[[:space:]]+$/\1/' {} +

# 3. Разделяем "package XXXimport" → "package XXX\n\nimport"
find "$ROOT" -type f -name "*.go" -exec sed -i -E 's/^(package [a-zA-Z0-9_]+)import/\1\n\nimport/' {} +

# 4. Разделяем "package XXXfunc" → "package XXX\n\nfunc"
find "$ROOT" -type f -name "*.go" -exec sed -i -E 's/^(package [a-zA-Z0-9_]+)func/\1\n\nfunc/' {} +

# 5. Чиним комментарий + package на одной строке
find "$ROOT" -type f -name "*.go" -exec sed -i -E 's#(//[^\n]*)package #\1\npackage #' {} +

# 6. Запускаем goimports и go fmt
cd "$ROOT"
if command -v goimports >/dev/null 2>&1; then
    echo "➡️ Running goimports ..."
    goimports -w .
else
    echo "⚠️ goimports not found. Install via: go install golang.org/x/tools/cmd/goimports@latest"
fi

echo "➡️ Running go fmt ..."
go fmt ./... || true

echo "✅ Done fixing Go headers!"