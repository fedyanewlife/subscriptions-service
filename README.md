# Сервис управления подписками
REST-сервис для агрегации данных об онлайн подписках пользователей.

## Запуск
```bash
go run .
```
Сервис будет доступен на `http://localhost:8080`.

## API
| Метод | Путь | Описание |
|-------|------|----------|
| POST | `/subscriptions` | Создание новой подписки |
| GET | `/subscriptions` | Получение всех подписок |
| GET | `/subscriptions/{id}` | Получение подписки по ID |
| PUT | `/subscriptions/{id}` | Обновление подписки по ID |
| DELETE | `/subscriptions/{id}` | Удаление подписки по ID |
| GET | `/subscriptions/summary` | Суммарная стоимость подписок за период* |

*Ручка поддерживает фильтры в параметрах запроса:
- `start_date` (обязательный) - начало периода в формате MM-YYYY
- `end_date` (обязательный) - конец периода в формате MM-YYYY  
- `user_id` (опционально) - фильтр по ID пользователя
- `service_name` (опционально) - фильтр по названию сервиса

### Формат подписки
```json
{
  "id": "uuid",
  "service_name": "string",
  "price": "integer (рубли)",
  "user_id": "uuid",
  "start_date": "string (MM-YYYY)",
  "end_date": "string (MM-YYYY, опционально)",
  "created_at": "timestamp"
}
```