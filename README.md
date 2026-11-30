# ShuttleKas — Aplikasi Kehadiran & Iuran Bola Badminton

Aplikasi web **mobile-first** untuk mencatat kehadiran pemain badminton dan patungan/iuran bola (shuttlecock) setiap sesi latihan.

## Tech Stack

- **Backend**: Go 1.22 (`net/http` MVC + Clean Layering: Controller → Service → Repository → Model), SQLite (`modernc.org/sqlite`), embedded SQL Migrations & Seeder.
- **Frontend**: Vue CLI 5 (Vue 3 + Vue Router), Tailwind CSS via CDN, desain khusus Mobile-First (`max-w-md`).
- **Database**: SQLite (`backend/data/badminton.db`).

## Struktur Direktori

```text
Badminton/
├── Makefile
├── backend/
│   ├── cmd/
│   │   ├── api/main.go          # HTTP API Server
│   │   ├── migrate/main.go      # Migration CLI (up / down / status)
│   │   └── seed/main.go         # Database Seeder CLI
│   ├── config/                  # Konfigurasi environment (.env)
│   ├── database/
│   │   ├── sqlite.go            # Koneksi SQLite (WAL + foreign keys)
│   │   ├── migrator.go          # Runner migration ter-embed
│   │   ├── migrations/          # File SQL .up.sql & .down.sql
│   │   └── seeders/             # Data contoh anggota, sesi, & iuran
│   ├── internal/
│   │   ├── models/              # Struct entitas & DTO
│   │   ├── repositories/        # Query SQLite
│   │   ├── services/            # Logika bisnis & perhitungan patungan kok
│   │   ├── controllers/         # HTTP handler MVC
│   │   ├── middlewares/         # CORS & request logger
│   │   └── routes/              # Registrasi endpoint REST API
│   └── pkg/response/            # Helper JSON response terstandar
└── frontend/
    ├── public/index.html        # Tailwind CSS CDN + viewport-fit=cover
    ├── vue.config.js            # Dev proxy /api -> http://localhost:8080
    └── src/
        ├── services/api.js      # HTTP client
        ├── utils/format.js      # Format Rupiah, tanggal ID, link WA
        ├── components/          # BottomNav, Toast, Modal & ConfirmDialog
        └── views/               # Dashboard, Sessions, SessionDetail, Members
```

## Cara Menjalankan

### 1. Jalankan Migration & Seeder
```bash
make migrate-up
make seed
```

### 2. Jalankan Backend (port `8080`)
```bash
make backend
```

### 3. Jalankan Frontend Vue CLI (port `8081`)
Di terminal baru:
```bash
make frontend
```
Buka `http://localhost:8081` (tampilan langsung mobile-first).

## Endpoint API Utama

| Method | Endpoint | Fungsi |
| :--- | :--- | :--- |
| `GET` | `/api/v1/dashboard` | Ringkasan kas, tunggakan, & sesi terbaru |
| `GET/POST` | `/api/v1/members` | Daftar / tambah anggota |
| `PUT/DELETE` | `/api/v1/members/{id}` | Edit / hapus anggota |
| `POST` | `/api/v1/members/{id}/settle` | Lunasi semua tunggakan anggota |
| `GET/POST` | `/api/v1/sessions` | Daftar / buat sesi latihan |
| `GET/PUT/DELETE` | `/api/v1/sessions/{id}` | Detail / edit / hapus sesi |
| `POST` | `/api/v1/sessions/{id}/attendances/toggle` | Toggle hadir/absen pemain (default 1 bola) |
| `PATCH` | `/api/v1/attendances/{id}` | Ubah jumlah bola dipakai (`balls_used`), nominal manual, atau status `paid`/`unpaid` |
