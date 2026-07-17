# WebAuth_KOHI (Prototype)

Prototype sistem autentikasi (register, login, session, logout) berbasis **Go** dan **SQLite**, dibangun sebagai fondasi backend untuk portal mitra bisnis ekspor-impor kopi. Proyek ini fokus mempelajari alur autentikasi dari nol — mulai dari HTTP server manual, session management, hingga praktik keamanan dasar — tanpa framework, murni pakai standard library Go.

## Fitur

- Register & Login dengan penyimpanan data ke SQLite
- Session management berbasis cookie (`HttpOnly`) tanpa library eksternal
- Logout yang menghapus session dari server dan cookie di client
- Proteksi halaman (route guard) — halaman tertentu tidak bisa diakses tanpa sesi aktif
- CORS dikonfigurasi eksplisit untuk mendukung cookie cross-origin
- Query database menggunakan parameterized query (aman dari SQL Injection)
- Output ke frontend menggunakan `textContent` (aman dari XSS)

## Tech Stack

| Layer | Teknologi |
|---|---|
| Backend | Go (`net/http`, `database/sql`) |
| Database | SQLite (`modernc.org/sqlite`) |
| Frontend | HTML, CSS, Vanilla JavaScript (`fetch API`) |

## Struktur Proyek
├── main.go           # Server utama: routing, handler, session logic
├── style.css         # Design system frontend
├── Login.html
├── Register.html
├── Dashboard.html
└── script.js         # Logic form & proteksi halaman

## Cara Menjalankan

```bash
cd ./Controller/
go mod tidy
go run main.go
```

Lalu buka `Login.html` melalui http://localhost:8080/Login.html

## Status

🚧 **Prototype / Work in Progress** — dibangun untuk keperluan belajar. Belum menggunakan password hashing dan belum production-ready.

## Roadmap

- [ ] Password hashing (bcrypt)
- [ ] Validasi input (panjang username/password)
- [ ] Security headers (CSP, X-Content-Type-Options)
- [ ] Migrasi session ke database (persistent)
- [ ] Integrasi ke sistem portal mitra ekspor kopi

## Lisensi

Proyek ini dibuat untuk keperluan pembelajaran pribadi.