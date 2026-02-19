# 🐾 POS Petshop — Sistem Point of Sale Multi-Tenant

Aplikasi kasir (Point of Sale) berbasis web untuk bisnis petshop dengan dukungan multi-cabang, multi-tenant, mode offline, dan PWA (Progressive Web App) yang dapat diinstall di perangkat apapun.

---

## 📋 Daftar Isi

- [Fitur Utama](#-fitur-utama)
- [Teknologi](#-teknologi)
- [Struktur Proyek](#-struktur-proyek)
- [Akun Default](#-akun-default-seed-data)
- [API Endpoints](#-api-endpoints)
- [Development Lokal (Docker)](#-development-lokal-dengan-docker)
- [Deploy ke Production](#-deploy-ke-production)
  - [Backend & Database → Railway.app](#1-backend--database--railwayapp-gratis)
  - [Frontend → cPanel idwebhost](#2-frontend--cpanel-idwebhost)
- [Environment Variables](#-environment-variables)
- [Troubleshooting](#-troubleshooting)

---

## ✨ Fitur Utama

| Fitur | Keterangan |
|---|---|
| 🏪 **Multi-Tenant** | Setiap bisnis punya data terisolasi masing-masing |
| 🏢 **Multi-Cabang** | Kelola beberapa cabang dalam satu akun |
| 🛒 **POS / Kasir** | Antarmuka kasir cepat dengan pencarian produk & keranjang |
| 📦 **Manajemen Produk** | CRUD produk dengan kategori dan SKU |
| 📊 **Inventori** | Stok per cabang dengan notifikasi stok minimum |
| 🔄 **Transfer Stok** | Permintaan & persetujuan transfer antar cabang |
| 📈 **Laporan** | Penjualan harian, produk terlaris, rekap pendapatan |
| 👥 **Manajemen Pengguna** | Role-based access control (RBAC) dengan izin granular |
| 📱 **PWA** | Bisa diinstall di HP/laptop, support mode offline |
| 🔌 **Sinkronisasi Offline** | Transaksi dibuat offline lalu disinkronkan saat online |

---

## 🛠 Teknologi

### Backend
- **Bahasa:** Go 1.22
- **Framework:** Gin (HTTP router)
- **Database:** PostgreSQL 16
- **Auth:** JWT (access token 24 jam + refresh token 7 hari)
- **Password:** bcrypt
- **Hot reload (dev):** Air

### Frontend
- **Framework:** Svelte 5 (dengan runes API)
- **Build tool:** Vite 5
- **Style:** CSS custom (dark monochrome theme)
- **PWA:** Service Worker + Web App Manifest
- **HTTP Client:** Fetch API native

### Infrastruktur
- **Container:** Docker + Docker Compose
- **Production Backend:** Railway.app
- **Production Frontend:** cPanel (static hosting)

---

## 📁 Struktur Proyek

```
pos-petshop/
├── docker-compose.yml          # Orkestrasi semua service
│
├── backend/
│   ├── cmd/server/main.go      # Entry point, router setup
│   ├── internal/
│   │   ├── config/             # Konfigurasi dari environment
│   │   ├── database/
│   │   │   ├── postgres.go     # Koneksi & migrasi otomatis
│   │   │   └── migrations/
│   │   │       ├── 001_initial.up.sql   # Skema tabel
│   │   │       └── 002_seed.up.sql      # Data awal & akun demo
│   │   ├── handlers/           # HTTP handler per resource
│   │   ├── middleware/         # Auth, CORS, Permission
│   │   ├── models/             # Struct data & request body
│   │   └── repositories/      # Query database per resource
│   ├── Dockerfile
│   ├── entrypoint.sh           # Tunggu DB siap sebelum start
│   └── go.mod
│
└── frontend/
    ├── public/
    │   ├── manifest.json       # PWA manifest
    │   ├── sw.js               # Service Worker
    │   └── icons/              # Ikon PWA (192, 512, apple)
    ├── src/
    │   ├── App.svelte          # Root: routing & layout
    │   ├── app.css             # Global styles & CSS variables
    │   ├── main.js             # Entry point
    │   ├── lib/
    │   │   ├── api/client.js   # HTTP client + auto refresh token
    │   │   ├── stores/         # State management (auth, toast)
    │   │   ├── utils/format.js # Format mata uang, tanggal
    │   │   └── PWAInstallPrompt.svelte  # Banner install PWA
    │   └── pages/
    │       ├── Welcome.svelte  # Landing page sebelum login
    │       ├── Login.svelte
    │       ├── Register.svelte
    │       ├── Dashboard.svelte
    │       ├── POS.svelte
    │       ├── Products.svelte
    │       ├── Inventory.svelte
    │       ├── Transfers.svelte
    │       ├── Transactions.svelte
    │       ├── Reports.svelte
    │       ├── Branches.svelte
    │       ├── Users.svelte
    │       └── Roles.svelte
    ├── index.html
    ├── vite.config.js
    └── package.json
```

---

## 👤 Akun Default (Seed Data)

Setelah pertama kali jalan, database otomatis terisi data demo untuk **Happy Paws Pet Shop**.

| Username | Password | Role | Cabang | Akses |
|---|---|---|---|---|
| `owner` | `owner123` | Owner | Cabang Utama - Bandung | Semua fitur |
| `manager` | `manager123` | Manager | Cabang Cimahi | Semua kecuali hapus user/role |
| `kasir` | `kasir123` | Kasir | Cabang Utama - Bandung | POS, produk, inventori, laporan |

> **⚠️ Penting:** Ganti password semua akun di atas setelah deploy ke production!

---

## 🔌 API Endpoints

Base URL development: `http://localhost:8080`  
Base URL production: `https://your-app.up.railway.app`

### Auth (Public)
```
POST   /api/auth/register      # Daftar akun baru (otomatis buat tenant)
POST   /api/auth/login         # Login, dapat access_token + refresh_token
POST   /api/auth/refresh       # Perbarui access_token dengan refresh_token
GET    /api/auth/me            # Info user yang sedang login  [🔒]
```

### Cabang `[🔒 branch.*]`
```
GET    /api/branches           # List semua cabang
GET    /api/branches/:id       # Detail cabang
POST   /api/branches           # Buat cabang baru
PUT    /api/branches/:id       # Edit cabang
DELETE /api/branches/:id       # Hapus cabang
```

### Pengguna `[🔒 user.*]`
```
GET    /api/users              # List pengguna
GET    /api/users/:id
POST   /api/users
PUT    /api/users/:id
DELETE /api/users/:id
```

### Role & Izin `[🔒 role.*]`
```
GET    /api/roles
GET    /api/roles/:id
POST   /api/roles
PUT    /api/roles/:id
DELETE /api/roles/:id
GET    /api/roles/:id/permissions
PUT    /api/roles/:id/permissions
GET    /api/permissions        # List semua permission yang tersedia
```

### Produk `[🔒 product.*]`
```
GET    /api/products
GET    /api/products/categories
GET    /api/products/:id
POST   /api/products
PUT    /api/products/:id
DELETE /api/products/:id
```

### Inventori `[🔒 inventory.*]`
```
GET    /api/inventory/branch/:branchId
GET    /api/inventory/product/:productId
PUT    /api/inventory/:productId/:branchId
POST   /api/inventory/transfers
GET    /api/inventory/transfers
PUT    /api/inventory/transfers/:id     # Approve/reject transfer
```

### Transaksi `[🔒 transaction.*]`
```
POST   /api/transactions       # Buat transaksi (POS)
GET    /api/transactions
GET    /api/transactions/:id
PUT    /api/transactions/:id/void
POST   /api/sync/transactions  # Sinkronisasi transaksi offline
```

### Laporan `[🔒 report.*]`
```
GET    /api/reports/daily-sales
GET    /api/reports/top-products
GET    /api/reports/revenue
GET    /api/reports/transactions
GET    /api/reports/transfers
GET    /api/reports/inventory
```

### Health Check
```
GET    /health                 # {"status":"ok"}
```

> 🔒 = Butuh `Authorization: Bearer <access_token>` di header

---

## 💻 Development Lokal dengan Docker

### Prasyarat
- [Docker Desktop](https://www.docker.com/products/docker-desktop/) terinstall
- Port `5432`, `8080`, `5173` tidak dipakai

### Langkah

```bash
# 1. Clone / ekstrak project
cd pos-petshop

# 2. Jalankan semua service
docker compose up

# 3. Tunggu hingga muncul:
#    "Starting Air hot-reload..."
#    "Database is ready!"

# 4. Buka browser
#    Frontend : http://localhost:5173
#    Backend  : http://localhost:8080
#    Health   : http://localhost:8080/health
```

### Perintah Docker berguna

```bash
# Jalankan di background
docker compose up -d --build

# Lihat log backend
docker compose logs -f backend

# Masuk ke container database
docker compose exec db psql -U postgres -d pos_petshop

# Reset database (hapus semua data, mulai ulang)
docker compose down -v
docker compose up

# Stop semua
docker compose down
```

---

## 🚀 Deploy ke Production

Arsitektur production yang digunakan:

```
User (Browser/HP)
       │
       ├── Frontend (HTML/JS/CSS) ──→ cPanel idwebhost (public_html/)
       │
       └── API Request /api/* ──────→ Railway.app (Go backend + PostgreSQL)
```

---

### 1. Backend & Database → Railway.app (Gratis)

#### 1.1 Buat Akun Railway

1. Buka [railway.app](https://railway.app) → klik **Start a New Project**
2. Login dengan akun **GitHub** (wajib untuk deploy dari repo)
3. Verifikasi nomor HP jika diminta (gratis $5 kredit/bulan)

#### 1.2 Upload Backend ke GitHub

Jika belum punya repository GitHub:

```bash
# Di folder project
cd backend
git init
git add .
git commit -m "Initial backend"

# Buat repo baru di github.com, lalu:
git remote add origin https://github.com/USERNAME/pos-petshop-backend.git
git push -u origin main
```

#### 1.3 Tambah Service PostgreSQL

1. Di dashboard Railway → klik **+ New** → pilih **Database** → **Add PostgreSQL**
2. Railway otomatis buat database PostgreSQL
3. Klik database tersebut → tab **Connect** → salin **`DATABASE_URL`** (format: `postgresql://user:pass@host:port/dbname`)

#### 1.4 Deploy Backend Go

1. Klik **+ New** → **GitHub Repo** → pilih repo backend Anda
2. Railway otomatis deteksi Go dan build menggunakan `Dockerfile`

   > Jika tidak pakai Dockerfile, Railway bisa build langsung dari `go.mod`. Namun menggunakan Dockerfile lebih disarankan.

3. Setelah deploy, klik service backend → tab **Settings** → **Networking** → **Generate Domain**
   - Catat URL yang diberikan, contoh: `https://pos-backend-production.up.railway.app`

#### 1.5 Set Environment Variables Backend

Di Railway → klik service backend → tab **Variables** → tambahkan satu per satu:

| Variable | Nilai |
|---|---|
| `DB_HOST` | host dari DATABASE_URL (lihat tab Connect di service PostgreSQL) |
| `DB_PORT` | `5432` |
| `DB_USER` | user dari DATABASE_URL |
| `DB_PASSWORD` | password dari DATABASE_URL |
| `DB_NAME` | nama DB dari DATABASE_URL |
| `DB_SSLMODE` | `require` |
| `JWT_SECRET` | **Ganti dengan string acak panjang**, misal: `X7kP2mQs9vRnLwYtZhFjDb` |
| `JWT_EXPIRY` | `24h` |
| `REFRESH_EXPIRY` | `168h` |
| `PORT` | `8080` |
| `GIN_MODE` | `release` |

> 💡 **Tips:** Di Railway, ada fitur **"Add from DATABASE_URL"** yang bisa parse otomatis nilai-nilai DB dari connection string.

#### 1.6 Perbaiki Dockerfile untuk Production

Dockerfile saat ini menggunakan `Air` (hot-reload untuk development). Untuk production, buat file `Dockerfile.prod` di folder `backend/`:

```dockerfile
# backend/Dockerfile.prod
FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o server ./cmd/server

FROM alpine:latest
RUN apk --no-cache add ca-certificates tzdata
WORKDIR /root/
COPY --from=builder /app/server .
EXPOSE 8080
CMD ["./server"]
```

Lalu di Railway → Settings → **Build** → ubah **Dockerfile Path** ke `Dockerfile.prod`.

#### 1.7 Verifikasi Backend Berjalan

```bash
curl https://pos-backend-production.up.railway.app/health
# Harusnya: {"status":"ok"}

curl https://pos-petshop-backend-production.up.railway.app/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{"username":"owner","password":"owner123"}'
# Harusnya: {"success":true,"data":{"access_token":"..."}}
```

---

### 2. Frontend → cPanel idwebhost

#### 2.1 Build Frontend untuk Production

Di komputer lokal, buka terminal di folder `frontend/`:

```bash
# Install dependencies (jika belum)
npm install

# Build dengan URL backend Railway yang sudah didapat
VITE_API_URL=https://pos-petshop-backend-production.up.railway.app/api npm run build

# Windows (Command Prompt):
set VITE_API_URL=https://pos-petshop-backend-production.up.railway.app/api && npm run build

# Windows (PowerShell):
$env:VITE_API_URL="https://pos-petshop-backend-production.up.railway.app/api"; npm run build
```

Hasil build ada di folder `frontend/dist/`. Isinya:
```
dist/
├── index.html
├── manifest.json
├── sw.js
├── favicon.png
├── icons/
│   ├── icon-192.png
│   ├── icon-512.png
│   └── apple-touch-icon.png
└── assets/
    ├── index-[hash].js
    └── index-[hash].css
```

#### 2.2 Upload ke cPanel

**Cara A — File Manager (mudah):**

1. Login ke cPanel idwebhost → klik **File Manager**
2. Masuk ke folder `public_html/`
3. Jika ingin di root domain (`namadomain.com`):
   - Hapus/pindahkan file lama jika ada
   - Upload semua **isi** folder `dist/` (bukan foldernya, tapi isinya)
4. Jika ingin di subdomain/subfolder (`app.namadomain.com` atau `namadomain.com/pos`):
   - Buat folder baru, misalnya `public_html/pos/`
   - Upload isi `dist/` ke folder tersebut

**Cara B — FTP (untuk file banyak):**

1. Di cPanel → **FTP Accounts** → buat akun FTP
2. Gunakan software **FileZilla** ([download gratis](https://filezilla-project.org/))
3. Koneksi:
   - Host: `ftp.namadomain.com`
   - Username & Password: dari akun FTP yang dibuat
   - Port: `21`
4. Upload isi folder `dist/` ke `public_html/`

#### 2.3 Buat File `.htaccess`

Karena ini adalah SPA (Single Page Application) dengan hash routing (`#/`), routing sudah ditangani di sisi client sehingga **tidak perlu konfigurasi `.htaccess` khusus**.

Namun jika ingin memastikan semua request diarahkan ke `index.html`, buat file `.htaccess` di `public_html/`:

```apache
Options -MultiViews
RewriteEngine On
RewriteCond %{REQUEST_FILENAME} !-f
RewriteCond %{REQUEST_FILENAME} !-d
RewriteRule ^ index.html [QSA,L]
```

#### 2.4 Aktifkan HTTPS di cPanel

1. cPanel → **SSL/TLS** → **Let's Encrypt SSL**
2. Pilih domain → klik **Install Certificate** (gratis)
3. Tunggu 1–5 menit hingga aktif

#### 2.5 Verifikasi

Buka `https://namadomain.com` di browser. Anda harusnya melihat:
- ✅ Halaman Welcome POS Petshop muncul
- ✅ Di browser Chrome: muncul prompt "Install App" atau ikon install di address bar
- ✅ Login dengan `owner` / `owner123` berhasil masuk ke dashboard

---

## ⚙️ Environment Variables

### Backend

| Variable | Default | Keterangan |
|---|---|---|
| `DB_HOST` | `localhost` | Host PostgreSQL |
| `DB_PORT` | `5432` | Port PostgreSQL |
| `DB_USER` | `postgres` | Username database |
| `DB_PASSWORD` | `postgres123` | Password database |
| `DB_NAME` | `pos_petshop` | Nama database |
| `DB_SSLMODE` | `disable` | `disable` (dev) / `require` (prod) |
| `JWT_SECRET` | `pos-petshop-jwt-secret` | **Wajib diganti di production!** |
| `JWT_EXPIRY` | `24h` | Masa berlaku access token |
| `REFRESH_EXPIRY` | `168h` | Masa berlaku refresh token (7 hari) |
| `PORT` | `8080` | Port server |
| `GIN_MODE` | `debug` | `debug` (dev) / `release` (prod) |

### Frontend (saat build)

| Variable | Default | Keterangan |
|---|---|---|
| `VITE_API_URL` | `/api` | URL backend lengkap untuk production |

---

## ❓ Troubleshooting

### ❌ "CORS error" di browser setelah deploy

Backend perlu mengizinkan domain frontend Anda. Edit `internal/middleware/middleware.go`:

```go
// Ganti AllowOrigins dengan domain Anda
AllowOrigins: []string{
    "https://namadomain.com",
    "https://www.namadomain.com",
},
```

Lalu push ulang ke GitHub → Railway akan auto-redeploy.

---

### ❌ Login gagal / API tidak terhubung

1. Buka DevTools browser → tab **Network**
2. Cek apakah request ke `/api/auth/login` mengarah ke URL Railway yang benar
3. Pastikan `VITE_API_URL` sudah di-set dengan benar saat `npm run build`
4. Cek Railway logs: dashboard Railway → service backend → tab **Logs**

---

### ❌ Database error di Railway

1. Pastikan `DB_SSLMODE=require` di Railway (PostgreSQL Railway wajib SSL)
2. Pastikan semua variable `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, `DB_NAME` sudah diisi dengan benar
3. Cek apakah service PostgreSQL Railway sudah running (status hijau)

---

### ❌ PWA tidak muncul tombol "Install"

Browser hanya menampilkan install prompt jika:
- Website diakses via **HTTPS** (bukan HTTP)
- Ada file `manifest.json` yang valid
- Service Worker sudah terdaftar
- Belum pernah diinstall sebelumnya di perangkat tersebut

Cek di Chrome: DevTools → tab **Application** → **Manifest** & **Service Workers**

---

### ❌ Halaman kosong setelah upload ke cPanel

Kemungkinan penyebab:
1. File diupload ke folder yang salah — pastikan `index.html` ada langsung di `public_html/`
2. Cache browser — tekan `Ctrl+Shift+R` untuk hard refresh
3. Konflik dengan file lama — hapus semua isi `public_html/` sebelum upload ulang

---

### ❌ Railway deploy gagal (build error)

Cek apakah Dockerfile yang digunakan sudah benar. Railway mungkin mencoba build dengan Dockerfile development yang membutuhkan `Air`. Gunakan `Dockerfile.prod` seperti di langkah 1.6.

---

## 📄 Lisensi

MIT License — bebas digunakan dan dimodifikasi untuk keperluan personal maupun komersial.

---

*Dibuat dengan ❤️ untuk UMKM Petshop Indonesia*
