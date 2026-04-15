## Задача

Типы задач по периодичности:

- ежедневные (каждый n-й день),
- ежемесячные - задачи на каждое определенное число месяца (от 1 до 30),
- на конкретные даты — задачи создаются только на указанные даты,
- четные/нечетные дни месяца - задачи создаются либо только на четные числа, либо только на нечетные.

## TODO/Ход работы

- добавил доменные типы `RecurrenceType` и `RecurrenceSettings` в `domain/task`
- сделал новые поля в бд (в миграциях только?)
- в repository - сделал запрос к бд с новыми полями
- обновил usecase - добавил `RecurrenceSettings` в struct `CreateInput` и `UpdateInput`
- обновил DTO и хендлеры чтоб они могли принимать опциональное поле `Recurrence`

## Запуск

```
docker-compose up --build -d
```

Swagger UI: http://localhost:8080/swagger

## Примеры задач всех типов

```json
[
  {
    "id": 5,
    "title": "Уборка 1 этажа",
    "description": "Уборка 1 этажа больницы каждый нечетный день",
    "status": "new",
    "created_at": "2026-04-15T16:34:46.406702Z",
    "updated_at": "2026-04-15T16:34:46.406702Z",
    "is_recurring_task": true,
    "recurrence": {
      "type": "odd_days"
    }
  },
  {
    "id": 4,
    "title": "Уборка 2 этажа",
    "description": "Уборка 2 этажа больницы каждый четный день",
    "status": "new",
    "created_at": "2026-04-15T16:34:28.851405Z",
    "updated_at": "2026-04-15T16:34:28.851405Z",
    "is_recurring_task": true,
    "recurrence": {
      "type": "even_days"
    }
  },
  {
    "id": 3,
    "title": "Медосмотр персонала",
    "description": "Медосмотр персонала больницы два раза в год",
    "status": "new",
    "created_at": "2026-04-15T16:33:25.119114Z",
    "updated_at": "2026-04-15T16:33:25.119114Z",
    "is_recurring_task": true,
    "recurrence": {
      "type": "specific_dates",
      "specific_dates": ["2026-05-01", "2026-11-01"]
    }
  },
  {
    "id": 2,
    "title": "Инвентаризация",
    "description": "Инвентаризация каждый месяц 15 числа",
    "status": "new",
    "created_at": "2026-04-15T16:31:31.648186Z",
    "updated_at": "2026-04-15T16:31:31.648186Z",
    "is_recurring_task": true,
    "recurrence": {
      "type": "monthly",
      "day_of_month": 15
    }
  },
  {
    "id": 1,
    "title": "Обход пациентов",
    "description": "Ежедневный обход палат доктором",
    "status": "new",
    "created_at": "2026-04-15T16:26:15.621504Z",
    "updated_at": "2026-04-15T16:29:29.323673Z",
    "is_recurring_task": true,
    "recurrence": {
      "type": "daily",
      "interval": 1
    }
  }
]
```

Формат дат в `specific_dates`: `YYYY-MM-DD`.
