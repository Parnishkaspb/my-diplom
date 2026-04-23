# my-diplom

## Что реализовано
- REST API: `POST /register`, `POST /login`, `POST /logout`, `GET /about`, `GET /health`
- ACL API (только для авторизованных): `GET /acl-names`, `POST /acl-names`, `DELETE /acl-names/{id}` (soft delete через `is_deleted`)
- Nursery API (только для авторизованных): `POST /nurseries`, `POST /nurseries/{id}/percents`, `POST /nurseries/{id}/confirm`, `POST /nurseries/{id}/start-invest`, `POST /nurseries/{id}/stop-invest`
- Investment API (только для авторизованных): `POST /nurseries/{id}/insestitions/start`, `POST /nurseries/{id}/insestitions/{insestition_id}/confirm`, `POST /nurseries/{id}/insestitions/{insestition_id}/early-finish`, `GET /insestitions/me`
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
- `nursery`: `id, name, description, user_id, is_confirmed, start_invest, created_at, updated_at, deleted_at, confirmed_at`
- `invest_nursery`: `id, nursery_id, user_id, money, is_confirmed, created_at, confirmed_at`
- `nursery_percent`: `id, nursery_id, percent(1..100), months, deleted`
- `nursery_insestition`: `id, nursery_id, user_id, percent_id, money_start, money_end, start_investition, end_investition, is_confirmed`

`users.password` хранится в виде SHA256 (hex, 64 символа).

Подтверждение питомника (`POST /nurseries/{id}/confirm`) доступно только пользователю:
- с `is_admin = true`
- и с правом ACL: `Подтверждение питомника`

Начать/завершить инвестирование (`POST /nurseries/{id}/start-invest`, `POST /nurseries/{id}/stop-invest`) может:
- владелец питомника
- или админ с ACL: `Может начать инвестирование`

Дополнительно для старта инвестирования:
- питомник должен быть подтвержден (`is_confirmed = true`)
- повторный старт, если уже начато инвестирование, возвращает ошибку

Создать процент (`POST /nurseries/{id}/percents`) может:
- владелец питомника
- или админ с ACL: `Создать процент`

Начать инвестицию (`POST /nurseries/{id}/insestitions/start`):
- доступно для авторизованного пользователя
- питомник должен быть `is_confirmed = true` и с включенным `start_invest = true`
- `end_investition` и `money_end` рассчитываются автоматически по `percent_id`

Подтвердить инвестицию (`POST /nurseries/{id}/insestitions/{insestition_id}/confirm`) может:
- владелец питомника
- или пользователь с ACL: `Подтвердить инвестирование`

Досрочно завершить инвестицию (`POST /nurseries/{id}/insestitions/{insestition_id}/early-finish`) может:
- только пользователь, который создал эту инвестицию
- при этом `end_investition` ставится на текущую дату, а `money_end` = `money_start`

Просмотреть мои инвестиции (`GET /insestitions/me`) поддерживает фильтры:
- `status=all|confirmed|rejected`
- `date_from=YYYY-MM-DD` и/или `date_to=YYYY-MM-DD` (оба могут отсутствовать)
- `sort=money_start_asc|money_start_desc|money_end_asc|money_end_desc`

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
