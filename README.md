# Event Booker

Сервис бронирования мероприятий с дедлайном подтверждения, JWT-авторизацией, PostgreSQL, cron-like автоистечением броней и простым веб-интерфейсом.

```text
localhost:5173 - frontend
localhost:8080 - api
```

## Что реализовано

- `POST /users` для регистрации пользователя
- `POST /auth/login` для получения JWT
- `POST /events` для создания мероприятия
- `GET /events` для списка мероприятий
- `GET /events/{id}` для получения мероприятия
- `POST /events/{id}/book` для бронирования места
- `POST /bookings/{id}/confirm` для подтверждения брони
- `GET /bookings/me` для просмотра своих броней
- базовая валидация входных данных
- хранение пользователей, мероприятий и броней в PostgreSQL
- транзакционное бронирование и подтверждение
- cron-like worker для автоистечения неподтвержденных броней
- освобождение места после истечения брони
- базовый email-notifier через логирование
- JWT-авторизация для защищённых методов
- docker compose для полного локального запуска
- отдельный migrator-service для автоматического применения миграций
- фронтенд на Vue с пользовательской и административной страницами

## Текущие статусы брони

- `pending`
- `confirmed`
- `expired`

## Валидация

- `email` при регистрации должен быть корректным email
- `password` при регистрации должен содержать минимум 8 символов
- `name` обязателен
- `title` мероприятия обязателен
- `date` мероприятия должна быть в будущем
- `total_seats` должен быть больше `0`
- `booking_ttl` должен быть больше `0`

## HTTP API

### Регистрация

`POST /users`

Пример запроса:

```json
{
  "email": "user@example.com",
  "password": "password123",
  "name": "Usti"
}
```

Пример ответа:

```json
{
  "id": "0d313f76-34f0-4681-9c45-f6d54b8d5a78",
  "email": "user@example.com",
  "name": "Usti",
  "created_at": "2026-04-14T12:00:00Z"
}
```

### Логин

`POST /auth/login`

Пример запроса:

```json
{
  "email": "user@example.com",
  "password": "password123"
}
```

Пример ответа:

```json
{
  "access_token": "jwt-token",
  "token_type": "Bearer"
}
```

### Создать мероприятие

`POST /events`

Требует `Authorization: Bearer <token>`

Пример запроса:

```json
{
  "title": "Go Meetup",
  "date": "2026-04-20T18:00:00Z",
  "total_seats": 30,
  "booking_ttl": "1m"
}
```

### Получить список мероприятий

`GET /events`

Пример ответа:

```json
{
  "events": [
    {
      "id": "0d313f76-34f0-4681-9c45-f6d54b8d5a78",
      "title": "Go Meetup",
      "date": "2026-04-20T18:00:00Z",
      "total_seats": 30,
      "available_seats": 29,
      "booking_ttl": "1m0s",
      "created_at": "2026-04-14T12:00:00Z",
      "updated_at": "2026-04-14T12:01:00Z"
    }
  ]
}
```

### Забронировать место

`POST /events/{id}/book`

Требует `Authorization: Bearer <token>`

Тело запроса:

```json
{}
```

Пример ответа:

```json
{
  "id": "1d313f76-34f0-4681-9c45-f6d54b8d5a11",
  "event_id": "0d313f76-34f0-4681-9c45-f6d54b8d5a78",
  "user_id": "2d313f76-34f0-4681-9c45-f6d54b8d5a22",
  "status": "pending",
  "expires_at": "2026-04-14T12:02:00Z",
  "created_at": "2026-04-14T12:01:00Z",
  "updated_at": "2026-04-14T12:01:00Z"
}
```

### Подтвердить бронь

`POST /bookings/{id}/confirm`

Требует `Authorization: Bearer <token>`

Тело запроса:

```json
{}
```

### Получить свои брони

`GET /bookings/me`

Требует `Authorization: Bearer <token>`

## Как это работает

1. Пользователь регистрируется и получает JWT через логин.
2. Администратор создаёт мероприятие с количеством мест и `booking_ttl`.
3. Пользователь бронирует место, бронь получает статус `pending`.
4. При бронировании количество свободных мест уменьшается в транзакции.
5. Если пользователь подтверждает бронь вовремя, статус меняется на `confirmed`.
6. Если время истекло, cron-like worker переводит бронь в `expired`.
7. После истечения брони место возвращается обратно в `available_seats`.
8. После автоистечения вызывается notifier, который сейчас логирует отправку email.

Сейчас фактическая email-отправка реализована как базовый notifier через логирование. Реальную SMTP-интеграцию можно добавить следующим шагом.

## Веб-интерфейс

Во фронтенде есть две страницы:

- `/user` — регистрация, логин, список мероприятий, бронирование, подтверждение своих броней
- `/admin` — регистрация, логин, создание мероприятий, просмотр статуса мероприятий

Интерфейс специально сделан простым, чтобы быстро проверять логику сервиса руками, включая автоистечение `pending`-броней.

## Запуск через Docker Compose

Запуск всего стека:

```bash
docker compose up --build
```

Поднимаются сервисы:

- `postgres`
- `migrate`
- `app`
- `frontend`

`migrate` автоматически применяет SQL-миграции перед запуском `app`.

## Конфигурация

Чувствительные данные берутся из `.env`:

- `POSTGRES_DSN`
- `JWT_SECRET`
- `POSTGRES_DB`
- `POSTGRES_USER`
- `POSTGRES_PASSWORD`

Остальные настройки лежат в YAML:

- [local.yaml](/home/usti/projects/go/event-booker/config/local.yaml)
- [prod.yaml](/home/usti/projects/go/event-booker/config/prod.yaml)
