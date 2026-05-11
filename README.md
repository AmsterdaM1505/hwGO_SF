# Bank API

REST API банковского приложения на Go. Поддерживает управление счетами, картами, переводами, кредитами и аналитикой.

## Стек технологий

| Компонент | Технология |
|-----------|-----------|
| Язык | Go 1.23 |
| База данных | PostgreSQL |
| Роутер | gorilla/mux |
| Авторизация | JWT (golang-jwt/jwt v5) |
| Хеширование паролей | bcrypt (golang.org/x/crypto) |
| Шифрование карт | AES-256 |
| Логирование | logrus |

---

## Структура проекта

```
hwGO_SF/
├── cmd/
│   └── main.go                        # точка входа, инициализация зависимостей и роутера
├── internal/
│   ├── config/
│   │   └── config.go                  # загрузка конфигурации из env-переменных
│   ├── handler/
│   │   ├── auth_handler.go            # POST /register, POST /login
│   │   ├── account_handler.go         # CRUD счетов, пополнение
│   │   ├── card_handler.go            # выпуск и список карт
│   │   ├── transfer_handler.go        # переводы между счетами
│   │   ├── credit_handler.go          # создание кредита, график платежей
│   │   └── analytics_handler.go       # месячная статистика, прогноз баланса
│   ├── service/
│   │   ├── auth_service.go            # регистрация, логин, генерация JWT
│   │   ├── account_service.go         # бизнес-логика счетов
│   │   ├── card_service.go            # шифрование/дешифрование номеров карт
│   │   ├── transfer_service.go        # атомарные переводы через транзакции БД
│   │   ├── credit_service.go          # расчёт аннуитета, создание графика
│   │   ├── analytics_service.go       # агрегация транзакций, прогноз по линейной регрессии
│   │   ├── tx_manager.go              # менеджер транзакций (Begin/Commit/Rollback)
│   │   └── smtp_service.go            # отправка email-уведомлений
│   ├── repository/
│   │   ├── db.go                      # интерфейс DBTX (работает с *sql.DB и *sql.Tx)
│   │   ├── user_repo.go               # CRUD пользователей
│   │   ├── account_repo.go            # CRUD счетов
│   │   ├── card_repo.go               # хранение зашифрованных карт
│   │   ├── transaction_repo.go        # запись и выборка транзакций
│   │   ├── credit_repo.go             # CRUD кредитов
│   │   └── payment_schedule_repo.go   # график платежей
│   ├── middleware/
│   │   ├── auth.go                    # проверка JWT, запись userID в контекст
│   │   └── logging.go                 # логирование каждого запроса
│   ├── models/
│   │   ├── user.go
│   │   ├── account.go
│   │   ├── card.go
│   │   ├── transaction.go
│   │   ├── credit.go
│   │   └── payment_schedule.go
│   ├── scheduler/
│   │   └── scheduler.go               # фоновый планировщик: списание платежей каждые 12 ч
│   └── integration/
│       └── cbr.go                     # получение курсов валют с сайта ЦБ РФ
├── migrations/
│   └── migr.sql                       # DDL схемы БД
├── go.mod
└── go.sum
```

---

## Запуск

### 1. Требования

- Go 1.23+
- PostgreSQL (запущен локально)

### 2. Создать базу данных

```sql
-- в psql
CREATE DATABASE bank;
```

### 3. Применить миграции

```bash
psql -U postgres -d bank -f migrations/migr.sql
```

### 4. Установить пароль пользователя postgres (если не задан)

```sql
ALTER USER postgres PASSWORD 'postgres';
```

### 5. Переменные окружения (опционально)

По умолчанию используются значения ниже. Переопределить можно через env:

| Переменная | По умолчанию | Описание |
|------------|-------------|----------|
| `DB_DSN` | `postgres://postgres:postgres@localhost/bank?sslmode=disable` | Строка подключения к БД |
| `JWT_SECRET` | `supersecret` | Секрет для подписи JWT |
| `AES_KEY` | `0123456789abcdef0123456789abcdef` | 32-байтный ключ шифрования карт |
| `HMAC_SECRET` | `hmacsecret` | Ключ для HMAC-подписи данных карты |
| `SMTP_HOST` | `localhost` | SMTP-хост |
| `SMTP_PORT` | `25` | SMTP-порт (25 — без TLS/auth; 587 — STARTTLS) |
| `SMTP_USER` | `test@test.com` | Адрес отправителя |
| `SMTP_PASS` | `test@test.com` | Пароль (игнорируется на порту 25) |
| `LOG_LEVEL` | `info` | Уровень логирования (debug/info/warn/error) |

Для использования SMTP можно скачать: https://github.com/Nilhcem/FakeSMTP

### 6. Установить зависимости и запустить

```bash
go mod tidy
go run cmd/main.go
```

Сервер стартует на `http://localhost:8080`.

---

## Тестирование через curl

Защищённые эндпоинты требуют заголовок `Authorization: Bearer <token>`.
Токен получается при логине. В примерах ниже он сохранён в переменную `TOKEN`.

---

### Авторизация

#### Регистрация

```bash
curl -v -X POST http://localhost:8080/register \
  -H "Content-Type: application/json" \
  -d '{"username":"testuser","email":"test@example.com","password":"123456"}'
```

**Ответ `200 OK`:**
```json
{"id":1,"username":"testuser","email":"test@example.com"}
```

---

#### Логин

```bash
curl -v -X POST http://localhost:8080/login \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com","password":"123456"}'
```

**Ответ `200 OK`:**
```json
{"token":"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."}
```

Сохранить токен для последующих запросов:

```bash
TOKEN="eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
```

---

### Счета

#### Создать счёт

```bash
curl -v -X POST http://localhost:8080/accounts \
  -H "Authorization: Bearer $TOKEN"
```

**Ответ `201 Created`:**
```json
{"id":1,"user_id":1,"balance":0,"created_at":"2026-05-11T21:33:08Z"}
```

---

#### Список счетов

```bash
curl -v http://localhost:8080/accounts \
  -H "Authorization: Bearer $TOKEN"
```

**Ответ `200 OK`:**
```json
[{"id":1,"user_id":1,"balance":0,"created_at":"2026-05-11T21:33:08Z"}]
```

---

#### Пополнить счёт

```bash
curl -v -X POST http://localhost:8080/accounts/1/deposit \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"amount":5000}'
```

**Ответ `200 OK`:**
```json
{"status":"ok"}
```

---

### Карты

#### Выпустить карту

```bash
curl -v -X POST http://localhost:8080/cards \
  -H "Authorization: Bearer $TOKEN"
```

**Ответ `201 Created`:**
```json
{"id":1,"user_id":1,"number":"4111111111111111","expiry":"12/28","cvv":"737"}
```

Номер карты хранится в БД в зашифрованном виде (AES-256), в ответе возвращается расшифрованным.

---

#### Список карт

```bash
curl -v http://localhost:8080/cards \
  -H "Authorization: Bearer $TOKEN"
```

**Ответ `200 OK`:**
```json
[{"id":1,"user_id":1,"number":"4111111111111111","expiry":"12/28","cvv":""}]
```

---

### Переводы

Для перевода нужны два счёта. Создайте второго пользователя и его счёт (или второй счёт у текущего пользователя).

#### Перевод между счетами

```bash
curl -v -X POST http://localhost:8080/transfer \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"from_account_id":1,"to_account_id":2,"amount":1000,"description":"оплата услуг"}'
```

**Ответ `200 OK`:**
```json
{"status":"transfer completed"}
```

---

### Кредиты

#### Оформить кредит

```bash
curl -v -X POST http://localhost:8080/credits \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"account_id":1,"amount":100000,"interest_rate":12.5,"term_months":12}'
```

Поля запроса:

| Поле | Тип | Описание |
|------|-----|----------|
| `account_id` | int | Счёт, на который поступят деньги |
| `amount` | float | Сумма кредита |
| `interest_rate` | float | Годовая ставка в процентах |
| `term_months` | int | Срок в месяцах |

**Ответ `201 Created`:**
```json
{
  "id": 1,
  "user_id": 1,
  "account_id": 1,
  "amount": 100000,
  "interest_rate": 12.5,
  "term_months": 12,
  "monthly_payment": 8884.88,
  "start_date": "2026-05-11T00:00:00Z",
  "status": "active"
}
```

---

#### График платежей по кредиту

```bash
curl -v http://localhost:8080/credits/1/schedule \
  -H "Authorization: Bearer $TOKEN"
```

**Ответ `200 OK`:**
```json
[
  {"id":1,"credit_id":1,"due_date":"2026-06-11","amount":8884.88,"paid":false,"paid_date":null,"penalty":0},
  {"id":2,"credit_id":1,"due_date":"2026-07-11","amount":8884.88,"paid":false,"paid_date":null,"penalty":0}
]
```

---

### Ключевая ставка ЦБ РФ

#### Получить актуальную ключевую ставку

Публичный эндпоинт, авторизация не требуется.

```bash
curl -v http://localhost:8080/cbr/rate
```

**Ответ `200 OK`:**
```json
{"key_rate":21,"rate_with_margin":26}
```

- `key_rate` — ключевая ставка ЦБ РФ на текущую дату (SOAP-запрос к cbr.ru)
- `rate_with_margin` — ставка + 5% банковская маржа

---

### Аналитика

#### Месячная статистика по счёту

```bash
curl -v http://localhost:8080/analytics/accounts/1/monthly \
  -H "Authorization: Bearer $TOKEN"
```

**Ответ `200 OK`:**
```json
{"expense":1000,"income":105000}
```

---

#### Кредитная нагрузка

```bash
curl -v http://localhost:8080/analytics/credit-load \
  -H "Authorization: Bearer $TOKEN"
```

**Ответ `200 OK`:**
```json
{"monthly_credit_load":8884.88}
```

Возвращает суммарный ежемесячный платёж по всем активным кредитам текущего пользователя.

---

#### Прогноз баланса

```bash
curl -v "http://localhost:8080/analytics/accounts/1/predict?days=30" \
  -H "Authorization: Bearer $TOKEN"
```

Параметр `days` — горизонт прогноза (1–365, по умолчанию 30).

**Ответ `200 OK`:**
```json
{"predicted_balance":98234.56}
```

---

## Полный сценарий тестирования (bash)

```bash
# 1. Регистрация
curl -s -X POST http://localhost:8080/register \
  -H "Content-Type: application/json" \
  -d '{"username":"testuser","email":"test@example.com","password":"123456"}'

# 2. Логин — сохранить токен
TOKEN=$(curl -s -X POST http://localhost:8080/login \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com","password":"123456"}' \
  | sed 's/.*"token":"\([^"]*\)".*/\1/')

echo "Token: $TOKEN"

# 3. Создать счёт
curl -s -X POST http://localhost:8080/accounts \
  -H "Authorization: Bearer $TOKEN"

# 4. Пополнить счёт (id=1)
curl -s -X POST http://localhost:8080/accounts/1/deposit \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"amount":50000}'

# 5. Список счетов
curl -s http://localhost:8080/accounts \
  -H "Authorization: Bearer $TOKEN"

# 6. Выпустить карту
curl -s -X POST http://localhost:8080/cards \
  -H "Authorization: Bearer $TOKEN"

# 7. Список карт
curl -s http://localhost:8080/cards \
  -H "Authorization: Bearer $TOKEN"

# 8. Оформить кредит
curl -s -X POST http://localhost:8080/credits \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"account_id":1,"amount":100000,"interest_rate":12.5,"term_months":12}'

# 9. График платежей (credit id=1)
curl -s http://localhost:8080/credits/1/schedule \
  -H "Authorization: Bearer $TOKEN"

# 10. Месячная статистика
curl -s http://localhost:8080/analytics/accounts/1/monthly \
  -H "Authorization: Bearer $TOKEN"

# 11. Прогноз баланса на 30 дней
curl -s "http://localhost:8080/analytics/accounts/1/predict?days=30" \
  -H "Authorization: Bearer $TOKEN"

# 12. Кредитная нагрузка
curl -s http://localhost:8080/analytics/credit-load \
  -H "Authorization: Bearer $TOKEN"

# 13. Ключевая ставка ЦБ РФ (публичный эндпоинт)
curl -s http://localhost:8080/cbr/rate
```
