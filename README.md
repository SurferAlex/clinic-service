# Task Service

Сервис для управления задачами с HTTP API на Go + Postgres.

Поддерживает:
- обычные задачи (CRUD)
- шаблоны периодических задач (CRUD) и генерацию задач по расписанию на диапазон дат

## Требования

- Go `1.23+`
- Docker и Docker Compose

## Быстрый запуск через Docker Compose

```bash
docker compose up -d postgres
docker compose run --rm migrate
docker compose up -d --build app
```

После запуска сервис будет доступен по адресу `http://localhost:8080`.

Если нужно поднять всё “с нуля” (пересоздать базу данных):

```bash
docker compose down -v
docker compose up -d postgres
docker compose run --rm migrate
docker compose up -d --build app
```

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

Пациенты:

- `POST /api/v1/patients`
- `GET /api/v1/patients/{id}`

Задачи (в теле `patient_id`, `scheduled_at` в формате RFC3339):

- `POST /api/v1/tasks`
- `GET /api/v1/tasks`
- `GET /api/v1/tasks/{id}`
- `PUT /api/v1/tasks/{id}`
- `DELETE /api/v1/tasks/{id}`

Шаблоны в контексте пациента (рекомендуемый сценарий):

- `POST /api/v1/patients/{id}/templates`
- `POST /api/v1/patients/{id}/templates/generate?from=YYYY-MM-DD&to=YYYY-MM-DD`

Шаблоны (общие маршруты; при создании/обновлении нужен `patient_id` в JSON):

- `POST /api/v1/templates`
- `GET /api/v1/templates`
- `GET /api/v1/templates/{id}`
- `PUT /api/v1/templates/{id}`
- `DELETE /api/v1/templates/{id}`

Генерация по всем активным шаблонам (глобально, без привязки к одному пациенту в URL):

- `POST /api/v1/templates/generate?from=YYYY-MM-DD&to=YYYY-MM-DD`


## «Что реализовано» / «Проверка работоспособности»

Пациенты и привязка данных
- Сущность пациент (patients): создание и получение по id.
- Шаблоны и задачи привязаны к пациенту через patient_id.

Расписание и задачи
- У задачи есть scheduled_at (дата и время в UTC, RFC3339); для удобства/ограничений сохраняется и день (scheduled_for).
- Ручное создание задачи: `POST /api/v1/tasks` с обязательным `scheduled_at`.
- Ограничение: нельзя создать две задачи одному пациенту на одно и то же scheduled_at (ответ 409 Conflict).

Генерация по пациенту
- Создание шаблона в контексте пациента: `POST /api/v1/patients/{id}/templates`
- Генерация задач только для этого пациента: `POST /api/v1/patients/{id}/templates/generate?from=YYYY-MM-DD&to=YYYY-MM-DD`
- В конфиге шаблона для daily (и др.) можно задать time (HH:MM) — время в сгенерированных задачах.
Повторный generate на тот же диапазон не дублирует задачи (идемпотентная вставка).

Как быстро проверить
`POST /patients` → взять id.
`POST /patients/{id}/templates` с шаблоном (например daily + time).
`POST /patients/{id}/templates/generate?from=...&to=...` → в ответе {"created": N}.
`GET /tasks` — увидеть задачи с patient_id, scheduled_at, template_id.