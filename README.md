# Сервис управления подписками
REST-сервис для агрегации данных об онлайн подписках пользователей.

## API
| Метод | Путь | Описание |
|-------|------|----------|
| POST | `/subscriptions` | Создание новой подписки |
| GET | `/subscriptions` | Получение всех подписок |
| GET | `/subscriptions/{id}` | Получение подписки по ID |
| PUT | `/subscriptions/{id}` | Обновление подписки по ID |
| DELETE | `/subscriptions/{id}` | Удаление подписки по ID |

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