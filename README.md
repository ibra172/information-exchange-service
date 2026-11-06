# Information Exchange Service

REST API для обмена информацией об угрозах: Go, `net/http`, PostgreSQL, pgx.
Контракт: [`internal/api/openapi.yaml`](internal/api/openapi.yaml).
HTTP-модели сгенерированы oapi-codegen и сохранены в репозитории.

## Запуск через Docker Compose

Нужны Docker Engine / Docker Desktop и Docker Compose v2+.
Все команды выполняются из корня `information-exchange-service`.

```bash
cp .env.example .env
docker compose up -d --build
docker compose ps
docker compose logs --tail=30 app
```

API: `http://localhost:8080`. PostgreSQL: `localhost:5432`.
Compose создаёт отдельную БД `threats`, дожидается её готовности и запускает
`postgres-migrate` (`migrate/migrate:v4.20.1`). Приложение стартует после успешных миграций.
Миграции версионируются в `schema_migrations`; данные сохраняются в именованном томе.
Успешно завершённый контейнер `postgres-migrate` имеет статус `Exited (0)` — это нормально.
Тестовые реквизиты БД: пользователь `threats`, пароль `threats`.
Настройки и тестовые реквизиты вынесены в `.env` (образец — `.env.example`).
Если порты заняты, измените `APP_PORT` и `POSTGRES_PORT` в `.env`.
В контейнере приложение подключается к `db:5432`; локально — к `POSTGRES_HOST:POSTGRES_PORT`.
Первый запуск загружает образы и Go-модули, поэтому может занять несколько минут.

Остановка с сохранением данных:

```bash
docker compose down
```

## Миграции

```bash
make migrate-up                         # применить все новые миграции
make migrate-create seq=add_threat_field # создать пару up/down SQL-файлов
make migrate-action action=version      # посмотреть текущую версию
```

Миграции выполняются контейнером в сети Compose через `db:5432`.
`make migrate-down` откатывает все миграции с подтверждением инструмента;
текущая down-миграция удаляет таблицу и её данные.
Перед изменением схемы остановите приложение; после применения запустите его заново.
Чтобы откатить ровно одну версию: `docker compose run --rm postgres-migrate down 1`.

## Проверка API

Следующий пример предполагает, что MD5 ещё не создан; повторный POST вернёт 409.

```bash
curl -i -X POST http://localhost:8080/info \
  -H 'Content-Type: application/json' \
  -d '{"md5":"D41D8CD98F00B204E9800998ECF8427E","name":"  Trojan.Win32.Generic  ","description":"Example"}'

curl -i http://localhost:8080/info/d41d8cd98f00b204e9800998ecf8427e

curl -i -X PUT http://localhost:8080/info/d41d8cd98f00b204e9800998ecf8427e \
  -H 'Content-Type: application/json' -d '{"name":"Updated threat"}'
```

Успехи: POST — 201, GET/PUT — 200. PUT без `description` очищает описание.
`created_at` сохраняется; `updated_at` задаётся заново.
Ошибки: 400 — некорректные данные, 404 — запись отсутствует, 409 — MD5 уже существует,
500 — внутренняя ошибка. Тело ошибки: `{"message":"..."}` без деталей БД.

## Локальная разработка и тесты

Нужен Go 1.27.3 (версия зафиксирована в `go.mod`).

```bash
go test ./...
go vet ./...
go build -o bin/server ./cmd/server
```

Для запуска приложения без контейнера, с БД из Compose:

```bash
make migrate-up
set -a
. ./.env
set +a
HTTP_PORT=:8081 go run ./cmd/server
```

`POSTGRES_PASSWORD` и `POSTGRES_DB` обязательны; `HTTP_PORT` по умолчанию `:8080`.
`config.New()` читает окружение, а не файл: при локальном запуске `.env` загружается
командами выше. Compose загружает его автоматически. Таймауты задаются строками `3s`, `10s` и т.д.
Для собственной PostgreSQL сначала создайте БД, затем примените схему:

```bash
PGPASSWORD="$POSTGRES_PASSWORD" psql -h "$POSTGRES_HOST" -p "$POSTGRES_PORT" \
  -U "$POSTGRES_USER" -d "$POSTGRES_DB" -v ON_ERROR_STOP=1 -f migrations/000001_create_threats.up.sql
```

Интеграционный тест с настоящей PostgreSQL (пользователь должен иметь право создавать схемы):

```bash
TEST_DATABASE_URL='postgres://threats:threats@localhost:5432/threats?sslmode=disable' \
  go test ./internal/threat -run TestPostgresIntegration -v -count=1
```

Тест создаёт отдельную временную схему, применяет SQL и удаляет эту схему после проверки.
Проверяет HTTP-контракт через handler, сохранение данных, конкурентный конфликт и сокрытие SQL-ошибки.
Без `TEST_DATABASE_URL` этот тест пропускается; остальные тесты работают без БД.

Перегенерация моделей после изменения OpenAPI:

```bash
make generate
```

## Правила данных и устройство

- MD5 — 32 hex-символа; любой регистр на входе, нижний при хранении и в ответе.
- `name` — после удаления пробелов по краям 1–255 Unicode-символов.
- `description` — необязательная строка до 2000 Unicode-символов; отсутствие означает пустую строку.
- `null` для строк не принимается. Тело — один JSON-объект, максимум 1 MiB.
- Даты задаёт сервер в UTC. При создании даты равны.
- PUT заменяет `name` и `description`, не создаёт отсутствующую запись.

`handler → service → repository`: HTTP/JSON, затем нормализация и валидация,
затем параметризованный SQL. Уникальность обеспечивает первичный ключ PostgreSQL.
Общие ошибки находятся в `apperr`, запись HTTP-ответов — в `httpresp`.
Логи структурированные: `request_id`, метод, путь, статус и длительность.
Middleware возвращает `X-Request-ID` и перехватывает паники до отправки ответа
с JSON 500; внутренние ошибки и stack trace остаются в логах.

Авторизация, TLS и rate limit не реализованы: основное внимание — контракту API,
хранению и воспроизводимому запуску.
