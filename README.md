# URL Shortener Service

Веб-сервис для сокращения URL-адресов с полным покрытием тестами.

## Структура проекта

```
urlshortener/
├── main.go              # HTTP-сервер и маршруты
├── shortener.go         # Бизнес-логика сокращения URL
├── shortener_test.go    # Unit-тесты бизнес-логики
├── handlers_test.go     # Тесты HTTP-обработчиков
└── go.mod              # Модуль Go
```

## Функциональность

### POST /shorten
Создает короткий идентификатор для URL.

**Запрос:**
```json
{
  "url": "https://example.com/very/long/path"
}
```

**Ответ (201 Created):**
```json
{
  "short_url": "abc123XY",
  "original_url": "https://example.com/very/long/path"
}
```

### GET /{short_url}
Перенаправляет на оригинальный URL (HTTP 302).

**Пример:**
```
GET /abc123XY → 302 Redirect → https://example.com/very/long/path
```

## Запуск

```bash
cd urlshortener
go run .
```

Сервер запустится на `http://localhost:8080`

## Тестирование

### Запуск всех тестов
```bash
go test -v
```

### Проверка покрытия
```bash
go test -cover
```

### Детальный отчет о покрытии
```bash
go test -coverprofile=coverage.out
go tool cover -html=coverage.out
```

## Примеры использования

### Создание короткого URL
```bash
curl -X POST http://localhost:8080/shorten \
  -H "Content-Type: application/json" \
  -d '{"url":"https://google.com/search?q=golang"}'
```

### Переход по короткому URL
```bash
curl -L http://localhost:8080/abc123XY
```

## Результаты тестирования

- Все тесты проходят успешно
- Покрытие кода: **93.0%**
- Используются table-driven tests
- Используется httptest для тестирования HTTP-обработчиков
- Все тесты организованы с помощью t.Run

## Технические детали

- Хранение данных в памяти (map)
- Валидация URL (только HTTP/HTTPS)
- Генерация уникальных коротких идентификаторов (6-8 символов)
- Потокобезопасность (sync.RWMutex)
- Обработка ошибок для всех случаев
