# 🎬 Gotix – Ticketing Bioskop API

[![CI](https://github.com/hackim18/gotix/actions/workflows/ci.yml/badge.svg)](https://github.com/hackim18/gotix/actions/workflows/ci.yml)

Sistem Ticketing Bioskop berbasis REST API menggunakan Golang dengan arsitektur Clean Architecture. Mendukung manajemen film, jadwal tayang, kursi, pemesanan tiket, pembayaran, dan laporan penjualan.

Repo: [https://github.com/hackim18/gotix](https://github.com/hackim18/gotix)

## 🚀 Features

- **Authentication (JWT)**
  - Register, Login
- **Movies (Admin Only)**
  - CRUD daftar film
- **Schedules (Admin Only)**
  - CRUD jadwal tayang
- **Seats**
  - Generate kursi per jadwal
  - Pilih kursi saat pesan tiket
- **Tickets**
  - Reserve, Pay, Cancel, Expire
- **Payments**
  - Integrasi dengan Payment Gateway (Midtrans/Xendit)
- **Reports (Admin Only)**
  - Summary (total tiket & revenue)
  - Per movie
  - Per schedule

## 📂 Project Structure

```
└── 📁gotix
    ├── 📁cmd                       <!-- Entry point aplikasi -->
    │   └── 📁web                   <!-- Main program untuk menjalankan service HTTP (web server) -->
    ├── 📁docs                      <!-- Dokumentasi proyek (misalnya Swagger, panduan API, dll) -->
    ├── 📁internal                  <!-- Core business logic (Clean Architecture) -->
    ├── 📁command               <!-- Perintah/handler (misal untuk CLI atau use case tertentu) -->
    ├── 📁config                <!-- Konfigurasi aplikasi (env, database, redis, dll) -->
    ├── 📁constants             <!-- Kumpulan konstanta global (status, enum, error code, dsb) -->
    ├── 📁delivery              <!-- Layer delivery (interface ke dunia luar) -->
    │   └── 📁http              <!-- Delivery layer untuk HTTP -->
    │       ├── 📁middleware    <!-- Middleware (auth, logging, CORS, dll) -->
    │       └── 📁route         <!-- Definisi routing API (mapping endpoint ke handler) -->
    ├── 📁entity                <!-- Definisi entity/domain model (struktur tabel DB, core business object) -->
    ├── 📁migrations            <!-- File migrasi database -->
    │   └── 📁json              <!-- Data dummy (seed) untuk inisialisasi -->
    ├── 📁model                 <!-- Model untuk request/response DTO -->
    │   └── 📁converter         <!-- Konversi entity → model response, dan sebaliknya -->
    ├── 📁repository            <!-- Akses data ke DB (CRUD logic) -->
    ├── 📁usecase               <!-- Business logic (application service / interactor) -->
    └── 📁utils                 <!-- Helper/utility (formatter, validator, error handler, dsb) -->
```

## 🗄️ Database Schema

- **users** → data pengguna (admin & user)
- **movies** → daftar film
- **schedules** → jadwal tayang per film
- **seats** → kursi per jadwal
- **tickets** → tiket user (status: reserved, paid, cancelled, expired)
- **payments** → transaksi pembayaran tiket

## ⚡ API Endpoints

### 1. Auth

- `POST /api/v1/auth/register`
- `POST /api/v1/auth/login`

### 2. Movies (Admin)

- `GET    /api/v1/movies`
- `POST   /api/v1/movies`
- `PUT    /api/v1/movies/:id`
- `DELETE /api/v1/movies/:id`

### 3. Schedules (Admin)

- `GET    /api/v1/schedules`
- `POST   /api/v1/schedules`
- `PUT    /api/v1/schedules/:id`
- `DELETE /api/v1/schedules/:id`

### 4. Seats

- `POST   /api/v1/schedules/:id/seats/generate`
- `GET    /api/v1/schedules/:id/seats`

### 5. Tickets

- `POST   /api/v1/tickets` # Reserve tiket
- `GET    /api/v1/tickets` # List tiket user
- `GET    /api/v1/tickets/:id` # Detail tiket
- `PATCH  /api/v1/tickets/:id/cancel` # Cancel tiket

### 6. Reports (Admin)

- `GET    /api/v1/reports/summary`
- `GET    /api/v1/reports/movie/:id`
- `GET    /api/v1/reports/schedule/:id`

## 🛠️ Setup & Run

1. **Clone repo**
   `bash
git clone https://github.com/hackim18/gotix.git
cd gotix
`

2. **Sesuaikan .env**

   Atur konfigurasi database & service di `.env`.

3. **Jalankan dengan argumen**

   Program ini mendukung beberapa argumen yang bisa dijalankan sendiri-sendiri atau digabung:

   - Drop Table
     ```bash
     go run main.go --drop-table
     ```
   - Migrate Database
     ```bash
     go run main.go --migrate
     ```
   - Seed Database
     ```bash
     go run main.go --seed
     ```
   - Run API
     ```bash
     go run main.go --run
     ```

4. **Kombinasi Argumen**

   Argumen bisa digabung sekaligus, misalnya:

   - Migrate + Run
     ```bash
     go run main.go --migrate --run
     ```
   - Migrate + Seed + Run
     ```bash
     go run main.go --migrate --seed --run
     ```
   - Drop + Migrate + Seed + Run
     ```bash
     go run main.go --drop-table --migrate --seed --run
     ```

5. **Akses API**
   - [https://gotix.hackimdev.com](https://gotix.hackimdev.com)

## 🧪 Testing

Unit test JWT berjalan tanpa database:

```bash
go test ./...
```

Integration test membutuhkan MySQL. Yang diuji: register & login, generate kursi, pemesanan tiket, **10 user memesan
kursi yang sama secara bersamaan** → hanya 1 tiket, pembatalan (kursi bisa dipesan lagi), pembayaran Midtrans dengan
server tiruan, callback settlement/expire, dan **penolakan callback dengan `signature_key` yang salah**:

```bash
docker run -d --name gotix-test-mysql -e MYSQL_ROOT_PASSWORD=root -e MYSQL_DATABASE=gotix_test -p 53306:3306 mysql:8.4
GOTIX_TEST_DATABASE_DSN="root:root@tcp(localhost:53306)/gotix_test?charset=utf8mb4&parseTime=True&loc=Local" go test -race ./...
```

Tanpa `GOTIX_TEST_DATABASE_DSN`, integration test dilewati (skip). Di GitHub Actions semua test dijalankan dengan
service MySQL (lihat `.github/workflows/ci.yml`).

## 🔐 Callback Pembayaran

`POST /api/v1/payments/callback` hanya memproses notifikasi Midtrans yang `signature_key`-nya cocok:
SHA-512 dari `order_id + status_code + gross_amount + MIDTRANS_SERVER_KEY`. Notifikasi tanpa signature yang valid
ditolak (`403`), dan callback ditolak (`500`) bila `MIDTRANS_SERVER_KEY` belum diisi.

## 📊 Tech Stack

- Golang (Gin, GORM, gRPC)
- MySQL
- Docker, VPS
