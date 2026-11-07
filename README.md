# Platform Core Backend (Go + Gin)

Core Backend REST API yang ringan, modular, dan aman menggunakan **Go**, **Gin Framework**, dan **PostgreSQL (`pgxpool`)**. Dirancang untuk menangani autentikasi JWT stateless, business logic, manajemen database, serta komunikasi internal dengan layanan AI berbasis Python/FastAPI.

---

## Struktur Project

```text
.
├── cmd/
│   └── api/
│       └── main.go                 # Entrypoint aplikasi & graceful shutdown
├── internal/
│   ├── config/                     # Konfigurasi berbasis Environment Variables
│   ├── handler/                    # HTTP Handler (input parsing, validasi, HTTP response)
│   ├── middleware/                 # Auth, RBAC, RequestID, Recovery, CORS, Rate Limiting, Logger
│   ├── model/                      # Domain models & DTO request/response
│   ├── repository/                 # PostgreSQL data access layer (pgxpool parameterized queries)
│   ├── service/                    # Business logic & integrasi HTTP ke AI Service
│   └── router/                     # Registrasi route (/api/v1)
├── pkg/
│   ├── database/                   # PostgreSQL connection pool (pgxpool)
│   ├── logger/                     # Structured logging menggunakan Go slog
│   ├── response/                   # Standarisasi format JSON response
│   └── security/                   # Argon2id password hashing & JWT manager
├── migrations/                     # SQL schema migrations
├── docs/                           # Dokumentasi OpenAPI 3.0 (Swagger)
├── tests/                          # Unit, Handler, Auth, dan Validation tests
├── .env.example
├── .gitignore
├── Dockerfile
├── docker-compose.yml
├── Makefile
├── sqlc.yaml
├── go.mod
└── README.md
```

---

## Persiapan & Cara Menjalankan

### 1. Konfigurasi Environment

Salin file [`.env.example`](file:///home/nibras/koffi-kawan/.env.example) menjadi `.env`:

```bash
cp .env.example .env
```

### 2. Unduh Dependency & Jalankan Lokal

Pastikan Go (`>= 1.23`) dan PostgreSQL sudah berjalan:

```bash
# Unduh dependency & buat go.sum
make tidy

# Jalankan migrasi ke PostgreSQL (contoh via psql)
psql "postgres://user:password@localhost:5432/platform_db?sslmode=disable" -f migrations/000001_init_schema.up.sql

# Jalankan server
make run
```

Atau jalankan langsung beserta PostgreSQL menggunakan Docker Compose:

```bash
make docker-up
```

---

## Daftar Endpoint (`/api/v1`)

| Method | Endpoint | Auth | Deskripsi |
|---|---|---|---|
| `GET` | `/api/v1/health` | Public | Health check & status koneksi database |
| `POST` | `/api/v1/auth/register` | Public | Registrasi user baru (Argon2id + JWT) |
| `POST` | `/api/v1/auth/login` | Public | Login user & dapatkan Bearer JWT |
| `GET` | `/api/v1/users` | Bearer JWT | Ambil daftar user (mendukung `?page=1&limit=20`) |
| `GET` | `/api/v1/users/:id` | Bearer JWT | Ambil detail user berdasarkan UUID |
| `PUT` | `/api/v1/users/:id` | Bearer JWT | Perbarui data user |
| `DELETE` | `/api/v1/users/:id` | Bearer JWT | Hapus user |
| `POST` | `/api/v1/ai/inference` | Bearer JWT | Kirim task ke internal Python/FastAPI AI Service |

---

## Pengujian (Testing)

Jalankan pengujian otomatis sesuai standar:

```bash
go test ./...
go test -race ./...
go vet ./...
```

