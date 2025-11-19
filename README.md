# Order Service L0

Сервис для обработки заказов с использованием PostgreSQL, NATS Streaming и in-memory кэширования.

Тестовое задание для Wildberries (L0).

---

## Описание

Сервис принимает данные о заказах через NATS Streaming, сохраняет их в PostgreSQL и кэширует в оперативной памяти. Предоставляет HTTP API и веб-интерфейс для просмотра заказов.

### Ключевые возможности

- Получение заказов через NATS Streaming (pub/sub паттерн)
- Хранение данных в PostgreSQL (формат JSONB)
- In-memory кэш с thread-safe доступом
- Автоматическое восстановление кэша из БД при перезапуске
- REST API для работы с данными
- Веб-интерфейс для просмотра заказов
- Graceful shutdown
- Валидация входящих данных
- Durable subscriptions для надежной доставки сообщений

---

## Технологический стек

- **Язык:** Go 1.21
- **База данных:** PostgreSQL 15 (хранение в JSONB)
- **Брокер сообщений:** NATS Streaming
- **HTTP роутер:** Gorilla Mux
- **Контейнеризация:** Docker Compose

---

## Архитектура

```
+------------------+
|  NATS Streaming  |  - Получение заказов через pub/sub
+--------+---------+
         |
         v
+------------------+
|  Order Service   |
|  +------------+  |
|  |   Cache    |  |  - In-memory хранилище
|  +------------+  |
|  |  Handlers  |  |  - HTTP API
|  +------------+  |
+--------+---------+
         |
         v
+------------------+      +------------------+
|   PostgreSQL     |      |   Web Browser    |
|   (JSONB)        |      |   (UI)           |
+------------------+      +------------------+
```

### Основные компоненты

**internal/models** - Модели данных (Order, Delivery, Payment, Item)
**internal/cache** - Thread-safe in-memory кэш с sync.RWMutex
**internal/database** - Клиент для работы с PostgreSQL
**internal/nats** - Подписчик NATS Streaming с durable subscription
**internal/handlers** - HTTP обработчики для API
**cmd/service** - Основная программа сервиса
**cmd/publisher** - Утилита для отправки тестовых заказов

---

## Установка и запуск

### Требования

- Go 1.21 или выше
- Docker Desktop
- Git

### Быстрый старт

Клонирование репозитория:

```bash
git clone https://github.com/YOUR_USERNAME/order-service.git
cd order-service
```

Установка зависимостей:

```bash
go mod download
```

Запуск инфраструктуры (PostgreSQL + NATS):

```bash
docker-compose up -d
```

Ожидание готовности контейнеров (10-15 секунд):

```bash
# Проверка статуса
docker-compose ps
```

Запуск сервиса:

```bash
go run cmd/service/main.go
```

Отправка тестовых данных (в отдельном терминале):

```bash
go run cmd/publisher/main.go -count=10
```

Открыть веб-интерфейс:

```
http://localhost:8080
```

---

## API Endpoints

### GET /health

Проверка состояния сервиса и размера кэша.

Пример запроса:

```bash
curl http://localhost:8080/health
```

Ответ:

```json
{
  "status": "ok",
  "cache_size": 10
}
```

### GET /api/orders

Получение всех заказов из кэша.

Пример запроса:

```bash
curl http://localhost:8080/api/orders
```

Ответ:

```json
{
  "b563feb7b2b84b6test0": {
    "order_uid": "b563feb7b2b84b6test0",
    "track_number": "WBILMTESTTRACK0",
    ...
  },
  ...
}
```

### GET /api/orders/{id}

Получение конкретного заказа по ID.

Пример запроса:

```bash
curl http://localhost:8080/api/orders/b563feb7b2b84b6test0
```

Ответ:

```json
{
  "order_uid": "b563feb7b2b84b6test0",
  "track_number": "WBILMTESTTRACK0",
  "entry": "WBIL",
  "delivery": {
    "name": "Test Testov",
    "phone": "+9720000000",
    ...
  },
  "payment": {
    "transaction": "b563feb7b2b84b6test0",
    "amount": 1817,
    "currency": "USD",
    ...
  },
  "items": [...]
}
```

### GET /

Веб-интерфейс для работы с заказами.

---

## Конфигурация

Сервис настраивается через переменные окружения.

### Переменные окружения

```bash
# HTTP сервер
PORT=8080
READ_TIMEOUT=15
WRITE_TIMEOUT=15
IDLE_TIMEOUT=60

# PostgreSQL
DB_HOST=localhost
DB_PORT=5432
DB_USER=orders_user
DB_PASSWORD=orders_pass
DB_NAME=orders_db
DB_SSLMODE=disable

# NATS Streaming
NATS_CLUSTER_ID=test-cluster
NATS_CLIENT_ID=order-service
NATS_URL=nats://localhost:4222
NATS_CHANNEL=orders
```

Пример файла `.env.example` включен в репозиторий.

### Запуск с кастомной конфигурацией

Windows PowerShell:

```powershell
$env:PORT="9000"
$env:DB_HOST="192.168.1.100"
go run cmd/service/main.go
```

Linux/macOS:

```bash
PORT=9000 DB_HOST=192.168.1.100 go run cmd/service/main.go
```

---

## Структура проекта

```
order-service/
├── cmd/
│   ├── service/          # Основной сервис
│   │   └── main.go
│   └── publisher/        # Утилита для публикации тестовых заказов
│       └── main.go
├── internal/
│   ├── cache/           # In-memory кэш
│   │   └── cache.go
│   ├── database/        # Клиент PostgreSQL
│   │   └── postgres.go
│   ├── handlers/        # HTTP обработчики
│   │   └── handlers.go
│   ├── models/          # Модели данных
│   │   └── order.go
│   └── nats/            # NATS Streaming клиент
│       └── subscriber.go
├── config/              # Конфигурация
│   └── config.go
├── tests/               # Unit тесты
│   └── service_test.go
├── migrations/          # SQL миграции
│   └── 001_create_orders_table.sql
├── static/             # Статические файлы
│   └── index.html
├── scripts/            # Вспомогательные скрипты
│   ├── setup.ps1
│   ├── run_tests.ps1
│   ├── stress_test.ps1
│   └── generate_data.ps1
├── docker-compose.yml  # Конфигурация Docker
├── Dockerfile          # Docker образ сервиса
├── Makefile           # Команды сборки и запуска
├── model.json         # Пример структуры заказа
├── go.mod             # Go зависимости
├── go.sum
├── .gitignore
├── .dockerignore
├── .env.example
└── README.md
```

---

## Использование Publisher

Publisher - утилита для отправки тестовых заказов в NATS Streaming.

### Базовое использование

Отправка 10 заказов (по умолчанию):

```bash
go run cmd/publisher/main.go
```

### Параметры командной строки

```bash
go run cmd/publisher/main.go [опции]

Опции:
  -count int
        Количество заказов для отправки (default: 1)
  -channel string
        Канал NATS для публикации (default: "orders")
  -cluster string
        NATS Streaming cluster ID (default: "test-cluster")
  -client string
        NATS Streaming client ID (default: "order-publisher")
  -url string
        URL NATS сервера (default: "nats://localhost:4222")
```

### Примеры

Отправка 100 заказов:

```bash
go run cmd/publisher/main.go -count=100
```

Отправка в кастомный канал:

```bash
go run cmd/publisher/main.go -channel=custom-orders -count=50
```

Подключение к удаленному NATS:

```bash
go run cmd/publisher/main.go -url=nats://192.168.1.100:4222 -count=20
```

---

## Тестирование

### Unit тесты

Запуск всех тестов:

```bash
go test ./tests/...
```

Подробный вывод:

```bash
go test -v ./tests/...
```

Покрытие кода:

```bash
go test -coverprofile=coverage.out ./tests/...
go tool cover -html=coverage.out
```

### Benchmarks

Запуск бенчмарков:

```bash
go test -bench=. -benchmem ./tests/...
```

Расширенные бенчмарки:

```bash
go test -bench=. -benchmem -benchtime=5s ./tests/...
```

### Стресс-тестирование

Windows:

```powershell
.\scripts\stress_test.ps1
```

Скрипт выполнит серию запросов к API и выведет статистику производительности.

---

## Docker

### Команды Docker Compose

Запуск контейнеров:

```bash
docker-compose up -d
```

Остановка контейнеров:

```bash
docker-compose down
```

Просмотр логов:

```bash
docker-compose logs -f
```

Логи конкретного сервиса:

```bash
docker logs order_postgres
docker logs order_nats
```

Проверка статуса:

```bash
docker-compose ps
```

Полная очистка (включая volumes):

```bash
docker-compose down -v
```

### Подключение к PostgreSQL

```bash
docker exec -it order_postgres psql -U orders_user -d orders_db
```

Полезные SQL команды:

```sql
-- Количество заказов
SELECT COUNT(*) FROM orders;

-- Последние 5 заказов
SELECT order_uid, created_at FROM orders ORDER BY created_at DESC LIMIT 5;

-- Просмотр структуры таблицы
\d orders

-- Выход
\q
```

---

## Особенности реализации

### 1. Denormalized Storage

Заказы хранятся в PostgreSQL в формате JSONB (денормализованное хранение).

Причины выбора:

- Данные заказа статичны (не изменяются после создания)
- Не требуются JOIN операции
- Упрощенное восстановление кэша из БД
- Гибкость схемы данных

SQL схема:

```sql
CREATE TABLE orders (
    order_uid VARCHAR(255) PRIMARY KEY,
    data JSONB NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_orders_data_gin ON orders USING GIN (data);
```

### 2. Thread-Safe Cache

Кэш реализован с использованием sync.RWMutex для потокобезопасного доступа.

```go
type Cache struct {
    mu     sync.RWMutex
    orders map[string]*models.Order
}

func (c *Cache) Get(orderUID string) (*models.Order, bool) {
    c.mu.RLock()
    defer c.mu.RUnlock()
    return c.orders[orderUID], exists
}
```

Преимущества:

- Множественные горутины могут читать одновременно (RLock)
- Запись блокирует весь кэш (Lock)
- Предотвращение race conditions

### 3. Durable Subscriptions

NATS Streaming настроен с durable subscriptions для надежной доставки сообщений.

```go
stan.Subscribe(channel, handler, stan.DurableName("orders-durable"))
```

Гарантии:

- NATS запоминает позицию обработки
- При перезапуске сервиса обработка продолжается с последнего сообщения
- Сообщения не теряются при падении сервиса

### 4. Graceful Shutdown

Сервис корректно завершает работу при получении сигнала SIGINT/SIGTERM.

```go
quit := make(chan os.Signal, 1)
signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
<-quit

ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
defer cancel()
srv.Shutdown(ctx)
```

Процесс завершения:

1. Прекращает прием новых HTTP запросов
2. Завершает обработку текущих запросов (таймаут 30 сек)
3. Закрывает соединения с БД и NATS
4. Корректно завершает программу

### 5. Валидация данных

Все входящие заказы проходят валидацию перед сохранением.

```go
func (o *Order) Validate() error {
    if o.OrderUID == "" {
        return ErrInvalidOrderUID
    }
    if o.TrackNumber == "" {
        return ErrInvalidTrackNumber
    }
    if len(o.Items) == 0 {
        return ErrNoItems
    }
    return nil
}
```

Обработка невалидных данных:

- Логирование ошибки
- Пропуск невалидного сообщения
- Продолжение работы сервиса (не падает)

### 6. Восстановление кэша

При запуске сервиса кэш автоматически восстанавливается из PostgreSQL.

Процесс:

1. Подключение к БД
2. Загрузка всех заказов: `SELECT order_uid, data FROM orders`
3. Десериализация JSON в структуры Go
4. Загрузка в in-memory кэш

Логи при восстановлении:

```
Cache restored: 50 orders loaded
```

---

## Производительность

### Результаты тестирования

Результаты benchmarks:

| Операция | Производительность |
|----------|-------------------|
| Cache Get | ~50 ns/op |
| Cache Set | ~150 ns/op |
| HTTP /health | 1-2 ms |
| HTTP /api/orders/{id} | 2-5 ms |
| NATS message processing | 3-8 ms |

Стресс-тест (200 запросов):

- Success rate: 100%
- Average latency: 2-5 ms
- Throughput: ~100-200 req/sec

---

## Troubleshooting

### Проблема: "Cannot connect to Docker daemon"

Решение:

1. Запустите Docker Desktop
2. Подождите 1-2 минуты
3. Проверьте: `docker ps`

### Проблема: "port 5432 already allocated"

Решение:

```bash
# Найдите процесс использующий порт
netstat -ano | findstr :5432

# Или измените порт в docker-compose.yml
ports:
  - "5433:5432"
```

### Проблема: Заказ не найден

Решение:

1. Убедитесь что сервис запущен
2. Отправьте тестовые данные: `go run cmd/publisher/main.go -count=5`
3. Проверьте кэш: `curl http://localhost:8080/health`

### Проблема: NATS не подключается

Решение:

```bash
# Проверьте логи NATS
docker logs order_nats

# Проверьте что контейнер работает
docker ps | grep nats

# Перезапустите контейнер
docker-compose restart nats-streaming
