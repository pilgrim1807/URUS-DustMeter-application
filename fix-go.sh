#!/usr/bin/env bash
set -e

cd ~/My_projects/urus.city

echo "🧹 Удаляем старый go.work..."
rm -f go.work go.work.sum

echo "🧭 Ищем все модули..."
mods=$(find . -type f -name go.mod -exec dirname {} \;)

if [ -z "$mods" ]; then
  echo "❌ Не найдено ни одного go.mod"
  exit 1
fi

echo "🧱 Создаём go.work с этими модулями:"
echo "$mods"
go work init $(echo $mods)

echo "🔄 Синхронизация workspace..."
go work sync

echo "🧩 Проверяем и создаём отсутствующие go.mod..."
for dir in $(find . -type d); do
  if [ -f "$dir/go.mod" ]; then continue; fi
  if ls "$dir"/*.go &>/dev/null; then
    module="urus.city/${dir#./}"
    echo "📦 Добавляем модуль: $module"
    (cd "$dir" && go mod init "$module" && go mod tidy || true)
  fi
done

echo "✅ Все модули обработаны."
