# URL Shortener

HTTP-сервис для сокращения URL-адресов с хранением данных в памяти.

## Возможности

- `POST /shorten` — сокращение URL.
  - Принимает JSON: `{"url": "https://example.com/long/path"}`
  - Возвращает JSON: `{"short_url": "abc123", "original_url": "https://example.com/long/path"}` (HTTP 201)
- `GET /{short_url}` — переход по короткому идентификатору.
  - Возвращает HTTP 302 (редирект) на оригинальный URL.
  - Возвращает HTTP 404, если идентификатор не найден.

## Структура проекта

```
urlshortener/
├── main.go            // HTTP-сервер, маршруты и обработчики
├── shortener.go       // Бизнес-логика сокращения URL
├── shortener_test.go  // Unit-тесты бизнес-логики (table-driven)
└── handlers_test.go   // Тесты HTTP-обработчиков (httptest)
```

## Запуск

```bash
go run .
# сервер слушает :8080
```

Примеры запросов:

```bash
# Сократить URL
curl -X POST http://localhost:8080/shorten \
  -H "Content-Type: application/json" \
  -d '{"url":"https://example.com/long/path"}'

# Перейти по короткому URL (-L следует за редиректом)
curl -iL http://localhost:8080/<short_url>
```

## Тесты и покрытие

```bash
go test -v -cover ./...

# HTML-отчёт покрытия
go test -coverprofile=coverage.out ./... && go tool cover -html=coverage.out
```

Текущее покрытие: **87.1%** от общего числа операторов (`go test -cover`).

## Технические детали

- Хранение в памяти (`map`), безопасное для конкурентного доступа (`sync.RWMutex`).
- Короткий идентификатор — 8 символов (`crypto/rand` + base64 URL-safe), проверка уникальности с повтором при коллизии.
- Валидация URL: допускаются только корректные `http`/`https` адреса с хостом.
- Обработка ошибок: некорректный JSON, невалидный URL, отсутствующий `short_url` — с понятными JSON-ответами.
