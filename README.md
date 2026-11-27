# 🎬 GoTix – Cinema Ticket Booking API

[![CI](https://github.com/hackim18/gotix/actions/workflows/ci.yml/badge.svg)](https://github.com/hackim18/gotix/actions/workflows/ci.yml)

A REST API for booking cinema tickets, written in Go with Clean Architecture: movies, showtimes, seats, ticket
booking, Midtrans payments, and sales reports.

## 🚀 Features

- **Users (JWT):** register, log in, refresh token, profile, change password
- **Movies and schedules:** public listing; create, update, and delete for admins
- **Seats:** an admin generates the seat map for a schedule (rows × columns, e.g. A01–B03)
- **Tickets:** reserve a seat, list and view my tickets, cancel a reserved ticket (the seat becomes free again)
- **Payments:** Midtrans Snap; payment notifications are accepted only with a valid `signature_key`
- **Reports (admin):** summary (tickets sold, revenue), per movie, per schedule
- **Safety:** a seat is claimed with one conditional `UPDATE`, so concurrent bookings of the same seat produce exactly
  one ticket

## 📂 Project Structure

```
gotix
├── cmd/web              entry point: HTTP server and command-line flags
├── docs                 Swagger (OpenAPI) document
└── internal
    ├── command          migrate / seed / drop commands
    ├── config           env, database, Gin, logger, validator
    ├── constants        messages and error codes
    ├── delivery/http    controllers, middleware (auth, admin, logging, rate limit), routes
    ├── entity           database models
    ├── migrations       schema migration and seed data (json)
    ├── model            request/response DTOs and converters
    ├── repository       database access
    ├── usecase          business logic
    └── utils            JWT, responses, validation helpers
```

## 🗄️ Database Schema

- **users:** customers and admins
- **movies:** films
- **schedules:** showtimes per movie, with studio, price, and capacity
- **seats:** seats per schedule
- **tickets:** a user's booking for one seat (status: reserved, paid, cancelled)
- **payments:** Midtrans transactions for a ticket (pending, success, failed)

## ⚡ API Endpoints

Base path `/api/v1`. 🔒 needs `Authorization: Bearer <access_token>`; 👑 needs the Admin role.
Swagger UI: `/docs/`.

### Users

- `POST /users/register`
- `POST /users/login`
- `POST /users/refresh-token`
- `GET /users/profile` 🔒
- `PATCH /users/password` 🔒

### Movies

- `GET /movies/`
- `GET /movies/:id`
- `POST /movies/` 🔒👑
- `PUT /movies/:id` 🔒👑
- `DELETE /movies/:id` 🔒👑

### Schedules

- `GET /schedules/`
- `GET /schedules/:id`
- `POST /schedules/` 🔒👑
- `PUT /schedules/:id` 🔒👑
- `DELETE /schedules/:id` 🔒👑

### Seats

- `GET /schedules/:id/seats`
- `POST /schedules/:id/seats` 🔒👑 (body: `rows`, `columns`)
- `DELETE /schedules/:id/seats` 🔒👑
- `DELETE /seats/:id` 🔒👑

### Tickets

- `POST /tickets/` 🔒 reserve a seat (body: `schedule_id`, `seat_id`)
- `GET /tickets/` 🔒 my tickets
- `GET /tickets/:id` 🔒
- `PATCH /tickets/:id/cancel` 🔒 (not allowed while a payment is pending or after it is paid)

### Payments

- `POST /tickets/:id/pay` 🔒 creates a Midtrans Snap transaction and returns the payment URL
- `GET /payments` 🔒
- `GET /payments/:id` 🔒
- `POST /payments/callback` Midtrans notification (see below)

### Reports

- `GET /reports/summary` 🔒👑
- `GET /reports/movie/:id` 🔒👑
- `GET /reports/schedule/:id` 🔒👑

## 🔐 Payment Callback

`POST /api/v1/payments/callback` processes a Midtrans notification only if its `signature_key` matches: SHA-512 of
`order_id + status_code + gross_amount + MIDTRANS_SERVER_KEY`, compared in constant time. Notifications without a valid
signature are rejected (`403`), and all callbacks are refused (`500`) while `MIDTRANS_SERVER_KEY` is empty.
A settlement marks the ticket paid only while it is still reserved.

## 🛠️ Setup & Run

```bash
git clone https://github.com/hackim18/gotix.git
cd gotix
cp .env.example .env   # fill in the database, JWT secret, and Midtrans sandbox key
```

The flags can be used alone or combined:

```bash
go run ./cmd/web --migrate --seed --run              # first run
go run ./cmd/web --run                               # afterwards
go run ./cmd/web --drop-table --migrate --seed --run # full reset
```

The seed data includes sample users (one admin), movies, schedules, and seats. With Docker, `docker compose up -d --build`
starts the API only; point `.env` at your MySQL server.

## 🧪 Testing

JWT unit tests need no database:

```bash
go test ./...
```

Integration tests need MySQL. They cover registration and login, seat generation, booking, **10 users booking the same
seat at once** (exactly one ticket), cancellation and rebooking, Midtrans payments against a fake server,
settlement/expire callbacks, and **rejection of callbacks with a wrong `signature_key`**:

```bash
docker run -d --name gotix-test-mysql -e MYSQL_ROOT_PASSWORD=root -e MYSQL_DATABASE=gotix_test -p 53306:3306 mysql:8.4
GOTIX_TEST_DATABASE_DSN="root:root@tcp(localhost:53306)/gotix_test?charset=utf8mb4&parseTime=True&loc=Local" go test -race ./...
```

Without `GOTIX_TEST_DATABASE_DSN` the integration tests are skipped. GitHub Actions runs all of them against a MySQL
service (`.github/workflows/ci.yml`).

## 📊 Tech Stack

- Go (Gin, GORM)
- MySQL
- Midtrans Snap
- JWT
- Swagger (OpenAPI)
- Docker, GitHub Actions
