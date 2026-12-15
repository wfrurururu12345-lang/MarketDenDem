#!/bin/sh

set -eu

script=$(mktemp)
trap 'rm -f "$script"' EXIT

cat > "$script" <<'SQL'
SELECT pg_advisory_xact_lock(631047);

CREATE TABLE IF NOT EXISTS schema_migrations (
    version TEXT PRIMARY KEY,
    applied_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

COMMENT ON TABLE schema_migrations IS 'История миграций';
SQL

for file in /migrations/*.sql; do
    name=$(basename "$file")

    case "$name" in
        *[!a-zA-Z0-9_.-]*)
            echo "Некорректное имя миграции"
            exit 1
            ;;
    esac

    printf '%s\n' \
        "SELECT NOT EXISTS (SELECT 1 FROM schema_migrations WHERE version = '$name') AS pending \gset" \
        '\if :pending' \
        "\echo Применение: $name" >> "$script"

    sed '/^BEGIN;$/d; /^COMMIT;$/d' "$file" >> "$script"

    printf '\n%s\n' \
        "INSERT INTO schema_migrations (version) VALUES ('$name');" \
        '\else' \
        "\echo Уже выполнено: $name" \
        '\endif' >> "$script"
done

psql -X \
    -v ON_ERROR_STOP=1 \
    --single-transaction \
    -f "$script"

echo "Миграции завершены"
