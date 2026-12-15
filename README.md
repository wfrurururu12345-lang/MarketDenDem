# MarketDenDem

Учебный маркетплейс: каталог, поиск с опечатками, регистрация, управление товарами и фотографиями.

**Технологии:** Go, PostgreSQL, MinIO, React, TypeScript, Docker Compose.

## Запуск

Необходимы Docker и Docker Compose.

```bash
cp .env.example .env
```

В файле `.env` задайте `POSTGRES_PASSWORD`, `MINIO_ROOT_PASSWORD` (не менее 8 символов) и `JWT_SECRET` (не менее 32 символов). Затем выполните:

```bash
docker compose up -d --build
```

Откройте [http://127.0.0.1:3000](http://127.0.0.1:3000). Первая сборка может занять время.

## Проверка

Для создания демонстрационных товаров нужен Python 3:

```bash
python3 demo/seed.py
```

Скрипт предложит задать пароли для двух аккаунтов. Модульные тесты запускаются командой `go test ./...` (требуется Go 1.25 или новее).

[Документация API](docs/API.md)

Для остановки выполните `docker compose down`. Данные сохранятся.
