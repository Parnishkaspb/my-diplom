# my-diplom

## Что реализовано
- REST API: `POST /register`, `POST /login`, `POST /logout`, `GET /about`, `GET /health`
- Swagger документация: `GET /swagger` и `GET /swagger.yaml`
- Middleware для авторизованных пользователей на `/about`
- JSON-логи через `zerolog`
- Слои: `transport`, `service`, `repo`
- PostgreSQL в `docker-compose`
- Миграции через `goose`
- Конфигурация через `.env`

## Таблицы
- `users`: `id, name, surname, patronymic, login, password, is_admin, phone`
- `acl_name`: `id, name`
- `users_permissions`: `id, user_id, acl_name_id`

`users.password` хранится в виде SHA256 (hex, 64 символа).

## Запуск
1. Скопировать env:
   ```bash
   cp .env.example .env
   ```
   `.env` обязателен: без него ни `docker compose`, ни приложение не запустятся.
2. Поднять PostgreSQL:
   ```bash
   docker compose up -d
   ```
   Миграции `goose up` выполняются автоматически сервисом `migrate`.
3. Запустить приложение:
   ```bash
   make run
   ```
4. Открыть Swagger UI:
   ```text
   http://localhost:8080/swagger
   ```

## Примеры запросов
### Регистрация
```bash
curl -X POST http://localhost:8080/register \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Ivan",
    "surname": "Ivanov",
    "patronymic": "Ivanovich",
    "login": "ivan",
    "password": "qwerty123",
    "phone": "+79990001122"
  }'
```

### Логин
```bash
curl -i -X POST http://localhost:8080/login \
  -H "Content-Type: application/json" \
  -d '{"login":"ivan","password":"qwerty123"}'
```

### About (требуется cookie после логина)
```bash
curl -X GET http://localhost:8080/about \
  -H "Cookie: session_token=<YOUR_TOKEN>"
```

### Logout
```bash
curl -X POST http://localhost:8080/logout \
  -H "Cookie: session_token=<YOUR_TOKEN>"
```
