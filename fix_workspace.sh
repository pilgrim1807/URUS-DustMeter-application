#!/usr/bin/env bash
set -e

echo "🧹 Удаляем старый go.work..."
rm -f go.work go.work.sum

echo "🔍 Собираем список всех go.mod..."
MODULES=$(find . -name go.mod -exec dirname {} \; | sort | uniq)

echo "🛠️  Создаём чистый go.work (только верхнеуровневые)..."
echo "go 1.24.3" > go.work
echo "" >> go.work
echo "use (" >> go.work
echo "$MODULES" | grep -vE '^.$' | sed 's/^/\t/' >> go.work
echo ")" >> go.work

echo "🔄 Синхронизируем workspace..."
go work sync || true

echo "🧩 Исправляем конфликт Docker (если есть)..."
go work edit -replace github.com/docker/docker=github.com/moby/moby@v27.3.1+incompatible || true

echo "✅ Проверяем workspace..."
go work sync
echo "✅ Workspace успешно обновлён!"
