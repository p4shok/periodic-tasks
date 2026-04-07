# Task Service

Сервис для управления задачами с HTTP API на Go.

## Требования

- Go `1.23+`
- Docker и Docker Compose

## Быстрый запуск через Docker Compose

```bash
docker compose up --build
```

После запуска сервис будет доступен по адресу `http://localhost:8080`.

Если `postgres` уже запускался ранее со старой схемой, пересоздай volume:

```bash
docker compose down -v
docker compose up --build
```

Причина в том, что SQL-файл из `migrations/0001_create_tasks.up.sql` монтируется в `docker-entrypoint-initdb.d` и применяется только при инициализации пустого data volume.

## Swagger

Swagger UI:

```text
http://localhost:8080/swagger/
```

OpenAPI JSON:

```text
http://localhost:8080/swagger/openapi.json
```

## API

Базовый префикс API:

```text
/api/v1
```

Основные маршруты:

- `POST /api/v1/tasks`
- `GET /api/v1/tasks`
- `POST /api/v1/tasks/generate?from=YYYY-MM-DD&to=YYYY-MM-DD`
- `GET /api/v1/tasks/{id}`
- `PUT /api/v1/tasks/{id}`
- `DELETE /api/v1/tasks/{id}`

## Recurrence

Для задачи можно передать объект `recurrence` в `POST /api/v1/tasks` и `PUT /api/v1/tasks/{id}`.

Поддерживаемые типы:

- `daily` c полем `every_n_days`
- `monthly` c полем `day_of_month` от `1` до `30`
- `specific_dates` c массивом `specific_dates`
- `day_parity` c полем `parity`: `even` или `odd`

Для правил `daily`, `monthly` и `day_parity` можно дополнительно передать `starts_on`. Если его не передать, сервис использует дату создания задачи как стартовую точку.

Пример recurring task:

```json
{
  "title": "Patient rounds",
  "description": "Morning rounds in ward A",
  "status": "new",
  "recurrence": {
    "type": "daily",
    "every_n_days": 2,
    "starts_on": "2026-04-01"
  }
}
```

Recurring tasks сохраняются как шаблоны. Чтобы создать конкретные экземпляры задач в трекере за период, вызови:

```text
POST /api/v1/tasks/generate?from=2026-04-01&to=2026-04-30
```

Сервис создаёт задачи типа `generated` и не дублирует одну и ту же дату для одного и того же шаблона.
