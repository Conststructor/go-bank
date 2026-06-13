# go-bank

Веб-сервис банковского обслуживания на Go с поддержкой авторизации, счетов, карт и кредитов.

## Технологии

- **Язык**: Go 1.26.1
- **Web-фреймворк**: Gorilla Mux
- **База данных**: PostgreSQL 15
- **Миграции**: golang-migrate
- **Аутентификация**: JWT токены
- **Шифрование**: PGP, bcrypt для паролей

## Структура проекта

```
go-bank/
├── src/
│   ├── db/          # Инициализация,подключение к БД и миграции
│   ├── handler/     # HTTP обработчики
│   ├── middleware/  # Middleware (логирование, аутентификация)
│   ├── models/      # Модели данных
│   ├── repository/  # Репоzitories для доступа к БД
│   ├── router/      # Настройка маршрутов
│   ├── security/    # JWT, PGP, хеширование паролей
│   └── service/     # Business логика
├── migrations/      # SQL миграции
├── go.mod           # Зависимости
└── compose.yaml     # Docker Compose для PostgreSQL
```

## Установка и запуск

### Требования

- Go 1.26.1+
- Docker (опционально, для PostgreSQL)

### Запуск с Docker

```bash
docker-compose up -d
```

PostgreSQL будет доступен на порту 5432.

### Локальный запуск

1. Установите PostgreSQL и создайте базу данных `bank` с пользователем `bank`. (если запускаете с Docker то данный пункт пропускаем)

2. Создайте свой файл `.env`, например:
```env
DATABASE_URL=postgres://bank:bank@localhost:5432/bank?sslmode=disable
JWT_SECRET=your-secret-key-here
PORT=8080
```

3. Запуск сервера:
```bash
go run main.go
```

## API Endpoints

### Публичные endpoints

| Method | Endpoint | Описание |
|--------|----------|----------|
| POST | `/register` | Регистрация нового пользователя |
| POST | `/login` | Авторизация и получение JWT токена |

### Защищенные endpoints (требуют JWT токен)

| Method | Endpoint | Описание |
|--------|----------|----------|
| POST | `/accounts` | Создание счета |
| POST | `/accounts/topup` | Пополнение счета |
| POST | `/transfer` | Перевод средств |
| GET | `/accounts` | Получение всех счетов пользователя |
| POST | `/cards` | Создание карты |
| GET | `/cards` | Получение всех карт пользователя |
| POST | `/credits` | Оформление кредита |
| GET | `/credits/:id/schedule` | Получение графика платежей |

```bash
curl -X POST http://localhost:8080/register \
  -H "Content-Type: application/json" \
  -d '{"username":"user1","email":"user@example.com","password":"secret123"}'
```

### Авторизация

```bash
curl -X POST http://localhost:8080/login \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com","password":"secret123"}'
```

Ответ: `{"token":"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."}`

### Создание счета

```bash
curl -X POST http://localhost:8080/accounts \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  -d '{"currency":"RUB"}'
```

### Пополнение счета

```bash
curl -X POST http://localhost:8080/accounts/topup \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  -d '{"amount":10000}'
```

### Перевод средств

```bash
curl -X POST http://localhost:8080/transfer \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  -d '{"to_account_id":2,"amount":5000}'
```

### Получение списка счетов

```bash
curl -X GET http://localhost:8080/accounts \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
```

### Создание карты

```bash
curl -X POST http://localhost:8080/cards \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  -d '{"account_id":1}'
```

### Получение списка карт

```bash
curl -X GET http://localhost:8080/cards \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
```

### Оформление кредита

```bash
curl -X POST http://localhost:8080/credits \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  -d '{"account_id":1,"principal":500000,"months":24}'
```

### Получение графика платежей

```bash
curl -X GET http://localhost:8080/credits/1/schedule \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
```


## Модели данных

### User
- `id` - первичный ключ
- `username` - уникальный логин
- `email` - уникальная почта
- `password_hash` - хеш пароля
- `created_at` - время создания

### Account
- `id` - первичный ключ
- `user_id` - ссылка на пользователя
- `balance` - баланс счета
- `currency` - валюта (по умолчанию RUB)

### Credit
- `id` - первичный ключ
- `user_id` - владелец кредита
- `account_id` - счет для списания
- `principal` - сумма кредита
- `annual_rate` - годовая ставка
- `term_months` - срок в месяцах
- `monthly_payment` - ежемесячный платеж
- `remaining_debt` - остаток долга
- `status` - статус (ACTIVE)

### Payment Schedule
- `id` - первичный ключ
- `credit_id` - ссылка на кредит
- `due_date` - дата платежа
- `amount` - сумма платежа
- `status` - статус (PENDING, PAID, OVERDUE)
- `penalty` - штраф при просрочке

## Безопасность

- Пароли хешируются с использованием bcrypt
- JWT токены для авторизации (действуют 24 часа)
- PGP шифрование для данных карт
- HMAC для валидации PAN карты
- Защита от SQL инъекций через параметризованные запросы

## Калькулятор аннуитетного платежа

Сервис автоматически рассчитывает ежемесячный платеж по формуле аннуитетного кредита:

```
P = S * (r * (1+r)^n) / ((1+r)^n - 1)
```

Где:
- P - ежемесячный платеж
- S - сумма кредита
- r - месячная процентная ставка
- n - срок в месяцах

Ставка берется из Центрального банка РФ через middleware.
