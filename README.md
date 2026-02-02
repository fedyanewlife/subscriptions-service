# Сервис управления подписками
REST-сервис для управления онлайн подписками пользователей.
Реализует CRUDL-операции и базовую аналитику по подпискам.

## Стек
- **Go**: gorilla mux, pxg, slog
- **PostgreSQL**
- **Swagger**
- **Docker** & **Docker Compose**

## Запуск
Предварительно необходимо создать и заполнить файл `config.yaml` (см. раздел [Конфигурация](#конфигурация))
```bash
docker-compose up --build
```
Сервис будет доступен на `http://localhost:8080`.

## Документация
Полная документация доступна в Swagger UI: http://localhost:8080/swagger/.

### API
| Метод | Путь | Описание |
|-------|------|----------|
| POST | `/subscriptions` | Создание новой подписки |
| GET | `/subscriptions` | Получение всех подписок |
| GET | `/subscriptions/{id}` | Получение подписки по ID |
| PUT | `/subscriptions/{id}` | Обновление подписки по ID |
| DELETE | `/subscriptions/{id}` | Удаление подписки по ID |
| GET | `/subscriptions/summary` | Суммарная стоимость подписок за период |

### Примеры запросов
- Создание подписки:
```bash
curl -X POST http://localhost:8080/subscriptions \
  -H "Content-Type: application/json" \
  -d '{
    "service_name": "Yandex Plus",
    "price": 400,
    "user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
    "start_date": "02-2026"
  }'
```
- Получение суммарной стоимости:
```bash
curl "http://localhost:8080/subscriptions/summary?start_date=01-2026&end_date=12-2026&user_id=60601fee-2bf1-4721-ae6f-7636e79a0cba"
```

## Конфигурация
Конфигурационные данные указываются в файле `/config/config.yaml`.

Пример заполнения:
```config.yaml
server:
  host: "0.0.0.0"
  port: "8080"

database:
  host: "postgres"
  port: 5432
  user: "postgres"
  password: "postgres"
  name: "subscriptions"
  sslmode: "disable"

logging:
  level: "info"
```

## Архитектура
```bash
internal/
├── middleware/   # Логирование
├── server/
│   ├── database/ # Взаимодействие с БД
│   ├── handlers/ # HTTP-хендлеры
│   └── utils/    # Вспомогательные функции
└── migrations/   # Миграции БД
docs/             # Swagger документация
main.go           # Точка входа
```