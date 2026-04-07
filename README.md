# Task Service

Сервис управления задачами.

## Запуск

```bash
docker compose up --build
```

Сервис: `http://localhost:8080`

Swagger UI: `http://localhost:8080/swagger/`

OpenAPI: `http://localhost:8080/swagger/openapi.json`

Если PostgreSQL уже запускался со старой схемой:

```bash
docker compose down -v
docker compose up --build
```

## API

Базовый префикс: `/api/v1`

Основные маршруты:

- `POST /tasks`
- `GET /tasks`
- `GET /tasks/{id}`
- `PUT /tasks/{id}`
- `DELETE /tasks/{id}`
- `POST /tasks/generate?date=YYYY-MM-DD`

## Периодичность задач

Для `POST /tasks` и `PUT /tasks/{id}` добавлено поле `recurrence`:

```json
{
  "type": "none | daily | monthly | specific_dates | even_days | odd_days",
  "every_n_days": 2,
  "day_of_month": 15,
  "dates": ["2026-04-10", "2026-04-25"]
}
```

Правила:

- `none` (или пусто): обычная задача.
- `daily`: обязателен `every_n_days > 0`.
- `monthly`: обязателен `day_of_month` в диапазоне `1..30`.
- `specific_dates`: обязателен непустой массив `dates` в формате `YYYY-MM-DD`.
- `even_days` / `odd_days`: дополнительные поля не нужны.

## Как работает генерация

Если задача создана с периодичностью (`type != none`), она хранится как шаблон (`is_template=true`).

`POST /tasks/generate?date=YYYY-MM-DD`:

- берёт шаблоны,
- проверяет, подходит ли шаблон под дату,
- создаёт обычные задачи на эту дату,
- не создаёт дубликаты при повторном вызове на ту же дату.

## Принятые допущения

- Генерация выполняется явным вызовом endpoint (например, из cron), а не фоновым воркером внутри сервиса.
- Сгенерированные задачи создаются со статусом `new`.
- Для `daily` опорной датой считается дата создания шаблона (`created_at`).
- Для `monthly` поддерживаются числа `1..30` по условию задания.
