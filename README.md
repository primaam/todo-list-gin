# Todo List API (Gin + GORM + PostgreSQL)

Project backend API untuk manajemen to-do list dengan autentikasi JWT, kategori, dan profil pengguna. Dibuat dengan Go, framework Gin, ORM GORM, dan database PostgreSQL. Cocok untuk belajar pembuatan backend Go dari nol.

## 🚀 Fitur Utama (3 MVP)

### MVP 1: Auth & Keamanan
- **Sign up** — pendaftaran user baru dengan email dan password
- **Login** — access token berlaku **15 menit**, refresh token berlaku **24 jam**
- **Remember me** — refresh token berlaku **7 hari** (168 jam)
- **Change password** — ganti password dengan verifikasi password lama
- Semua route terlindungi oleh middleware JWT

### MVP 2: CRUD To-Do List
- **Create** — buat to-do baru (judul, deskripsi, opsional kategori)
- **Read detail** — lihat satu to-do berdasarkan ID
- **Update** — ubah judul, deskripsi, status selesai, dan kategori
- **Delete** — hapus to-do
- Tanpa kategori → otomatis masuk ke "Uncategorized"

### MVP 3: CRUD Kategori & Profil
- **Kategori** — create, read, update, delete kategori (terpisah dari to-do)
- **Profil** — data publik (nama panggilan, foto profil) dan data sensitif (tanggal lahir, alamat)

## 📁 Struktur Project

```
todo-list-gin/
├── cmd/server/main.go          # Entry point aplikasi
├── internal/
│   ├── config/                 # Konfigurasi environment
│   ├── handler/                # Controller Gin (routes & request handler)
│   ├── middleware/             # Middleware auth (JWT verification)
│   ├── model/                  # Struct model database (GORM)
│   ├── repository/             # Akses database (GORM queries)
│   └── service/                # Bisnis logika aplikasi
├── pkg/
│   ├── jwt/                    # Utilitas pembuatan & verifikasi JWT
│   └── password/               # Utilitas hash password (bcrypt)
├── migrations/                 # File migration SQL
├── docs/
│   └── mvp-stories/            # Cerita & penjelasan masing-masing MVP
├── docker-compose.yml          # Menjalankan Postgres + App via Docker
├── Dockerfile                  # Build image Go app
├── .env.example                # Contoh variabel environment
├── .gitignore                  # File yang tidak di-push ke git
└── go.mod                      # Dependensi Go
```

## 🛠️ Instalasi & Menjalankan

### Prasyarat
- [Go](https://go.dev/) 1.22 atau lebih baru
- [Docker](https://www.docker.com/) + [OrbStack](https://orbstack.dev/) (Mac)
- [Postman](https://www.postman.com/) atau browser untuk Swagger

### Opsi 1: Menggunakan Docker (Disarankan)

1. Clone atau buat project ini
2. Salin `.env.example` menjadi `.env`:
   ```bash
   cp .env.example .env
   ```
3. Jalankan dengan Docker Compose:
   ```bash
   docker-compose up --build
   ```
4. Server akan berjalan di `http://localhost:8080`
5. PostgreSQL berjalan di `localhost:5432`

### Opsi 2: Tanpa Docker (Manual)

1. Pastikan PostgreSQL sudah terinstall dan berjalan
2. Buat database `todo_list`
3. Salin `.env.example` menjadi `.env` dan sesuaikan konfigurasi database
4. Install dependensi:
   ```bash
   go mod tidy
   ```
5. Jalankan migrasi SQL (opsional, GORM akan auto-migrate saat pertama kali dijalankan):
   ```bash
   psql -U postgres -d todo_list -f migrations/001_init_schema.sql
   ```
6. Jalankan aplikasi:
   ```bash
   go run ./cmd/server
   ```

## 🧪 Testing API

Gunakan Postman atau curl untuk menguji endpoint:

### Contoh Signup
```bash
curl -X POST http://localhost:8080/auth/signup \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com","password":"password123","full_name":"Prima Maharyono"}'
```

### Contoh Login
```bash
curl -X POST http://localhost:8080/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com","password":"password123","remember_me":false}'
```

### Contoh Create To-Do (butuh access token)
```bash
curl -X POST http://localhost:8080/todos \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <ACCESS_TOKEN>" \
  -d '{"title":"Belajar Go","description":"Belajar framework Gin","category_id":null}'
```

## 📖 Dokumentasi MVP

Lihat folder `docs/mvp-stories/` untuk cerita dan penjelasan detail masing-masing fitur:
- [mvp-1-auth.md](docs/mvp-stories/mvp-1-auth.md) — Autentikasi & Keamanan
- [mvp-2-todo.md](docs/mvp-stories/mvp-2-todo.md) — CRUD To-Do List
- [mvp-3-category-profile.md](docs/mvp-stories/mvp-3-category-profile.md) — Kategori & Profil

## ⚠️ .gitignore & Keamanan

File `.gitignore` telah disertakan untuk mencegah file sensitif di-push ke git:

| File/Folder | Alasan tidak di-push |
|-------------|---------------------|
| `.env` | Berisi kunci rahasia (JWT_SECRET, DB_PASSWORD, dll) yang tidak boleh diketahui orang lain |
| `.env.local` | Konfigurasi lokal yang spesifik untuk development |
| `bin/`, `dist/` | Hasil build binary yang bisa dihasilkan ulang |
| `.DS_Store`, `Thumbs.db` | File sistem OS, tidak relevan dengan code |
| `.vscode/`, `.idea/` | Konfigurasi IDE pribadi |
| `go.work` | Workspace Go yang bisa berbeda antar developer |
| `coverage.out` | Hasil coverage test |

**Jangan pernah commit file `.env` ke git** karena berisi kunci rahasia dan kredensial database. Gunakan `.env.example` sebagai template yang aman untuk dibagikan.

## 📦 Tech Stack

| Komponen | Teknologi |
|----------|-----------|
| Language | Go 1.22 |
| Web Framework | Gin |
| ORM | GORM |
| Database | PostgreSQL |
| JWT | golang-jwt/jwt/v5 |
| Password Hash | bcrypt (golang.org/x/crypto) |
| Env Loader | godotenv |
| Container | Docker + OrbStack |

## 🎓 Untuk Pemula Go

Project ini dirancang untuk belajar:
1. Struktur project Go yang rapi (cmd/, internal/, pkg/)
2. Pemisahan tanggung jawab: Handler → Service → Repository
3. Penggunaan GORM untuk operasi database
4. Autentikasi JWT (access token + refresh token)
5. Keamanan password dengan bcrypt
6. Dockerisasi aplikasi Go
